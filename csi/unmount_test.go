package driver

import (
	"errors"
	"io"
	"log/slog"
	"os"
	"testing"
	"time"

	"golang.org/x/sys/unix"
)

// An open descriptor on a mounted filesystem holds a reference to the
// mount, so umount returns EBUSY until it is closed. Closing it shortly
// after the first attempt reproduces the transient busy state a rollback
// meets: the reference is released a moment later and the unmount must
// then succeed rather than leave the mount behind.
func TestUnmountIfMounted_RetriesWhileBusy(t *testing.T) {
	t.Parallel()

	if os.Geteuid() != 0 {
		t.Skip("mounting tmpfs needs root")
	}

	mnt := t.TempDir()
	if err := unix.Mount("tmpfs", mnt, "tmpfs", 0, ""); err != nil {
		if errors.Is(err, unix.EPERM) {
			t.Skipf("mounting tmpfs needs CAP_SYS_ADMIN: %v", err)
		}
		t.Fatalf("mount tmpfs at %s: %v", mnt, err)
	}
	t.Cleanup(func() { _ = unix.Unmount(mnt, unix.MNT_DETACH) })

	held, err := os.Open(mnt)
	if err != nil {
		t.Fatalf("open %s: %v", mnt, err)
	}
	go func() {
		time.Sleep(20 * time.Millisecond)
		_ = held.Close()
	}()

	logger := slog.New(slog.NewTextHandler(io.Discard, nil))
	if err := unmountIfMounted(logger, mnt); err != nil {
		t.Fatalf("unmountIfMounted(%s) while busy: %v", mnt, err)
	}
}
