// Package version reports the version of this build.
package version

import (
	"fmt"
	"runtime"
	"runtime/debug"
	"strings"

	"golang.org/x/mod/module"
)

var (
	// ProjectName is the canonical project name.
	ProjectName = "pomerium-cli"
	// ProjectURL is the canonical project url.
	ProjectURL = "https://www.pomerium.com"
	// Version is the module version of this build.
	Version = "v0.0.0"
	// GitCommit is the full git commit hash this binary was built from.
	GitCommit = ""

	// Features contains a list of supported features.
	Features []string

	runtimeVersion = runtime.Version()
)

func init() {
	if info, ok := debug.ReadBuildInfo(); ok {
		setFromBuildInfo(info)
	}
}

const modulePath = "github.com/pomerium/cli"

// setFromBuildInfo populates the version variables from the module and
// version control information the go command embeds in binaries it builds.
func setFromBuildInfo(info *debug.BuildInfo) {
	if info.Main.Path != modulePath {
		setFromDependency(info.Deps)
		return
	}

	if v := info.Main.Version; v != "" && v != "(devel)" {
		Version = v
	}
	for _, s := range info.Settings {
		if s.Key == "vcs.revision" {
			GitCommit = s.Value
		}
	}
}

// setFromDependency populates the version variables when the cli is built as
// a dependency of another module.
func setFromDependency(deps []*debug.Module) {
	for _, dep := range deps {
		if dep.Path != modulePath {
			continue
		}
		// a module replaced by a directory has no version of its own
		if dep.Replace != nil && dep.Replace.Version != "" && dep.Replace.Version != "(devel)" {
			dep = dep.Replace
		}
		if dep.Version == "" || dep.Version == "(devel)" {
			return
		}
		Version = dep.Version
		if !module.IsPseudoVersion(Version) {
			return
		}
		if rev, err := module.PseudoVersionRev(Version); err == nil {
			GitCommit = rev
		}
		return
	}
}

// FullVersion returns the version along with any supported features.
func FullVersion() string {
	var sb strings.Builder
	sb.WriteString(Version)
	if len(Features) > 0 {
		sb.WriteString("\nFeatures:")
		for _, f := range Features {
			sb.WriteRune(' ')
			sb.WriteString(f)
		}
	}
	return sb.String()
}

// UserAgent returns a user-agent string as specified in RFC 2616:14.43
// https://tools.ietf.org/html/rfc2616
func UserAgent() string {
	return fmt.Sprintf("%s/%s (+%s; %s; %s)", ProjectName, Version, ProjectURL, GitCommit[:min(len(GitCommit), 12)], runtimeVersion)
}
