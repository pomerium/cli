package version

import (
	"fmt"
	"runtime"
	"runtime/debug"
	"testing"

	"github.com/stretchr/testify/assert"
)

func resetVars(t *testing.T) {
	t.Helper()
	oldVersion, oldGitCommit, oldFeatures := Version, GitCommit, Features
	t.Cleanup(func() { Version, GitCommit, Features = oldVersion, oldGitCommit, oldFeatures })
	Version, GitCommit, Features = "v0.0.0", "", nil
}

func TestSetFromBuildInfo(t *testing.T) {
	settings := []debug.BuildSetting{
		{Key: "vcs", Value: "git"},
		{Key: "vcs.revision", Value: "f4e8e07a53e4dfb3c1559b0f732c721d9ee08bc1"},
		{Key: "vcs.time", Value: "2026-12-07T19:30:19Z"},
	}

	for _, tc := range []struct {
		name         string
		mainVersion  string
		settings     []debug.BuildSetting
		expect       string
		expectCommit string
	}{
		{"release", "v0.34.0", settings, "v0.34.0", "f4e8e07a53e4dfb3c1559b0f732c721d9ee08bc1"},
		{"pseudo-version", "v0.34.1-0.20261207193019-f4e8e07a53e4", settings, "v0.34.1-0.20261207193019-f4e8e07a53e4", "f4e8e07a53e4dfb3c1559b0f732c721d9ee08bc1"},
		{"pre-release pseudo-version", "v0.32.5-rc.1.0.20260401014808-46f024028a04", settings, "v0.32.5-rc.1.0.20260401014808-46f024028a04", "f4e8e07a53e4dfb3c1559b0f732c721d9ee08bc1"},
		{"dirty", "v0.34.0+dirty", settings, "v0.34.0+dirty", "f4e8e07a53e4dfb3c1559b0f732c721d9ee08bc1"},
		{"no vcs info", "(devel)", nil, "v0.0.0", ""},
	} {
		t.Run(tc.name, func(t *testing.T) {
			resetVars(t)
			setFromBuildInfo(&debug.BuildInfo{
				Main:     debug.Module{Path: "github.com/pomerium/cli", Version: tc.mainVersion},
				Settings: tc.settings,
			})
			assert.Equal(t, tc.expect, Version)
			assert.Equal(t, tc.expectCommit, GitCommit)
		})
	}
}

// When the cli is a dependency of another module, the main module and vcs
// settings describe that module, so the version must come from the dependency
// instead.
func TestSetFromBuildInfoDependency(t *testing.T) {
	settings := []debug.BuildSetting{
		{Key: "vcs", Value: "git"},
		{Key: "vcs.revision", Value: "0123456789abcdef0123456789abcdef01234567"},
	}
	main := debug.Module{Path: "github.com/example/app", Version: "v1.0.0"}

	for _, tc := range []struct {
		name         string
		deps         []*debug.Module
		expect       string
		expectCommit string
	}{
		{
			"release",
			[]*debug.Module{{Path: "github.com/pomerium/cli", Version: "v0.34.0"}},
			"v0.34.0", "",
		},
		{
			"pseudo-version",
			[]*debug.Module{{Path: "github.com/pomerium/cli", Version: "v0.34.1-0.20261207193019-f4e8e07a53e4"}},
			"v0.34.1-0.20261207193019-f4e8e07a53e4", "f4e8e07a53e4",
		},
		{
			"replaced with a version",
			[]*debug.Module{{
				Path: "github.com/pomerium/cli", Version: "v0.34.0",
				Replace: &debug.Module{Path: "github.com/example/cli", Version: "v0.34.1-0.20261207193019-f4e8e07a53e4"},
			}},
			"v0.34.1-0.20261207193019-f4e8e07a53e4", "f4e8e07a53e4",
		},
		{
			"replaced with a directory",
			[]*debug.Module{{
				Path: "github.com/pomerium/cli", Version: "v0.34.0",
				Replace: &debug.Module{Path: "../cli", Version: "(devel)"},
			}},
			"v0.34.0", "",
		},
		{
			"not a dependency",
			[]*debug.Module{{Path: "github.com/pomerium/pomerium", Version: "v0.34.0"}},
			"v0.0.0", "",
		},
	} {
		t.Run(tc.name, func(t *testing.T) {
			resetVars(t)
			setFromBuildInfo(&debug.BuildInfo{Main: main, Deps: tc.deps, Settings: settings})
			assert.Equal(t, tc.expect, Version)
			assert.Equal(t, tc.expectCommit, GitCommit)
		})
	}
}

func TestFullVersion(t *testing.T) {
	resetVars(t)
	Version = "v1.0.0"
	assert.Equal(t, "v1.0.0", FullVersion())

	Features = []string{"foo", "bar"}
	assert.Equal(t, "v1.0.0\nFeatures: foo bar", FullVersion())
}

func TestUserAgent(t *testing.T) {
	resetVars(t)
	Version, GitCommit = "v1.0.0", "f4e8e07a53e4dfb3c1559b0f732c721d9ee08bc1"
	assert.Equal(t,
		fmt.Sprintf("pomerium-cli/v1.0.0 (+https://www.pomerium.com; f4e8e07a53e4; %s)", runtime.Version()),
		UserAgent())
}
