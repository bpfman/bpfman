package runtime

import (
	"fmt"
	"os"

	"golang.org/x/sys/unix"
)

// Mounter prepares the bpffs root during initialisation. The
// implementation decides whether bpfman mounts a bpffs there.
type Mounter interface {
	// EnsureMounted makes mountPoint ready to hold pins.
	EnsureMounted(mountPoint string) error
}

// HostMounter is for a bpffs root on a bpffs the host has already
// mounted. It never mounts.
type HostMounter struct{}

// EnsureMounted creates mountPoint as a directory and fails unless it
// is on a bpffs. Pins cannot be created anywhere else, and the error
// here names the directory instead of leaving the first load to fail.
func (HostMounter) EnsureMounted(mountPoint string) error {
	if err := os.MkdirAll(mountPoint, 0o755); err != nil {
		return fmt.Errorf("create pin directory %s: %w", mountPoint, err)
	}
	var st unix.Statfs_t
	if err := unix.Statfs(mountPoint, &st); err != nil {
		return fmt.Errorf("statfs %s: %w", mountPoint, err)
	}
	if st.Type != unix.BPF_FS_MAGIC {
		return fmt.Errorf("pin directory %s is not on a bpffs; mount one on the host or set --bpffs-root to a directory on one", mountPoint)
	}
	return nil
}

// RealMounter mounts a bpffs of bpfman's own at the bpffs root.
type RealMounter struct{}

// EnsureMounted mounts a bpffs at mountPoint unless one is already
// mounted there, checking the host's /proc/self/mountinfo.
func (RealMounter) EnsureMounted(mountPoint string) error {
	return EnsureMounted(DefaultMountInfoPath, mountPoint)
}

// NoOpMounter creates the mount point directory without mounting.
type NoOpMounter struct{}

// EnsureMounted creates mountPoint as a directory but performs no
// bpffs mount.
func (NoOpMounter) EnsureMounted(mountPoint string) error {
	return os.MkdirAll(mountPoint, 0o755)
}
