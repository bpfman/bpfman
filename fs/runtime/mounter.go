package runtime

import (
	"fmt"
	"os"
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

// EnsureMounted creates mountPoint as a directory.
func (HostMounter) EnsureMounted(mountPoint string) error {
	if err := os.MkdirAll(mountPoint, 0o755); err != nil {
		return fmt.Errorf("create pin directory %s: %w", mountPoint, err)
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
