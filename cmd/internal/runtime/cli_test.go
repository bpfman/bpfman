package runtime

import (
	"testing"

	"github.com/alecthomas/kong"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/bpfman/bpfman/fs"
)

func parseCLI(t *testing.T, args ...string) *CLI {
	t.Helper()

	var c CLI
	parser, err := kong.New(&c, kong.Vars{
		"default_runtime_dir":     fs.DefaultRoot,
		"default_image_cache_dir": "/var/cache/bpfman",
		"default_bpffs_root":      fs.DefaultBPFFSRoot,
	})
	require.NoError(t, err)
	_, err = parser.Parse(args)
	require.NoError(t, err)
	return &c
}

func TestCLILayout_BPFFSRootDefaultsToHostBPFFS(t *testing.T) {
	t.Parallel()

	c := parseCLI(t)

	layout, err := c.Layout()
	require.NoError(t, err)
	assert.Equal(t, fs.DefaultBPFFSRoot, layout.BPFFSMountPoint())
}

func TestCLILayout_BPFFSRootFromFlag(t *testing.T) {
	t.Parallel()

	c := parseCLI(t, "--runtime-dir", "/run/elsewhere", "--bpffs-root", "/sys/fs/bpf/elsewhere")

	layout, err := c.Layout()
	require.NoError(t, err)
	assert.Equal(t, "/sys/fs/bpf/elsewhere", layout.BPFFSMountPoint())
	assert.Equal(t, "/run/elsewhere", layout.Base())
}

func TestCLILayout_BPFFSRootFromEnv(t *testing.T) {
	t.Setenv("BPFMAN_BPFFS_ROOT", "/sys/fs/bpf/from-env")
	c := parseCLI(t)

	layout, err := c.Layout()
	require.NoError(t, err)
	assert.Equal(t, "/sys/fs/bpf/from-env", layout.BPFFSMountPoint())
}

func TestCLILayout_RejectsRelativeBPFFSRoot(t *testing.T) {
	t.Parallel()

	c := parseCLI(t, "--bpffs-root", "sys/fs/bpf/bpfman")

	_, err := c.Layout()
	require.Error(t, err)
}
