package api

import (
	"bytes"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	pb "github.com/pomerium/cli/proto"
)

func TestLoadConfigRecoversFromCorruptFile(t *testing.T) {
	cases := []struct {
		name string
		data []byte
	}{
		{name: "256 NUL bytes", data: bytes.Repeat([]byte{0x00}, 256)},
		{name: "invalid JSON", data: []byte("{corrupted")},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			dir := t.TempDir()
			cfgPath := filepath.Join(dir, "config.json")
			require.NoError(t, os.WriteFile(cfgPath, tc.data, 0o600))

			provider := FileConfigProvider(cfgPath)
			cfg, err := loadConfig(provider)
			require.NoError(t, err)
			assert.Empty(t, cfg.listAll())

			// Original corrupted file should have been moved aside to a .corrupt-* backup.
			_, statErr := os.Stat(cfgPath)
			assert.ErrorIs(t, statErr, os.ErrNotExist)

			entries, err := os.ReadDir(dir)
			require.NoError(t, err)
			var backups []string
			for _, e := range entries {
				if strings.HasPrefix(e.Name(), "config.json.corrupt-") {
					backups = append(backups, e.Name())
				}
			}
			require.Len(t, backups, 1)
			backedUp, err := os.ReadFile(filepath.Join(dir, backups[0]))
			require.NoError(t, err)
			assert.Equal(t, tc.data, backedUp)

			// Saving a new record after recovery should succeed and reload cleanly.
			cfg.upsert(&pb.Record{Id: new("rec-1"), Tags: []string{"test"}})
			require.NoError(t, cfg.save(provider))

			reloaded, err := loadConfig(provider)
			require.NoError(t, err)
			assert.Len(t, reloaded.listAll(), 1)
		})
	}
}

func TestLoadConfigReturnsIOErrors(t *testing.T) {
	dir := t.TempDir()
	// Passing a directory path causes ReadAll/Open to fail with an I/O error.
	_, err := loadConfig(FileConfigProvider(dir))
	require.Error(t, err)
	assert.Contains(t, err.Error(), "load:")
}

func TestFileConfigProviderSaveAtomic(t *testing.T) {
	dir := t.TempDir()
	cfgPath := filepath.Join(dir, "config.json")
	provider := FileConfigProvider(cfgPath)

	require.NoError(t, provider.Save([]byte("first")))
	got, err := provider.Load()
	require.NoError(t, err)
	assert.Equal(t, []byte("first"), got)

	require.NoError(t, provider.Save([]byte("second-version")))
	got, err = provider.Load()
	require.NoError(t, err)
	assert.Equal(t, []byte("second-version"), got)

	info, err := os.Stat(cfgPath)
	require.NoError(t, err)
	assert.Equal(t, os.FileMode(0o600), info.Mode().Perm())

	entries, err := os.ReadDir(dir)
	require.NoError(t, err)
	assert.Len(t, entries, 1, "no temporary files should remain after Save")
}
