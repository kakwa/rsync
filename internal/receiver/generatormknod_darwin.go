package receiver

import (
	"io/fs"
	"os"
	"path/filepath"
	"syscall"

	"github.com/gokrazy/rsync"
	"golang.org/x/sys/unix"
)

func (rt *Transfer) createDevice(f *File, st fs.FileInfo, perm fs.FileMode) (bool, error) {
	local := filepath.Join(rt.Dest, f.Name)
	mode := f.Mode & rsync.S_IFMT
	switch mode {
	case rsync.S_IFCHR:
		if st != nil && st.Mode().Type()&os.ModeCharDevice != 0 {
			return false, nil // file of correct type exists
		}
		if err := unix.Mknod(local, uint32(perm)|syscall.S_IFCHR, int(f.Rdev)); err != nil {
			return false, err
		}
		return true, nil

	case rsync.S_IFBLK:
		if st != nil && (st.Mode().Type()&os.ModeDevice != 0 ||
			st.Mode().Type()&os.ModeCharDevice != 0) {
			return false, nil // file of correct type exists
		}

		if err := unix.Mknod(local, uint32(perm)|syscall.S_IFBLK, int(f.Rdev)); err != nil {
			return false, err
		}
		return true, nil

	case rsync.S_IFSOCK:
		if st != nil && st.Mode().Type()&os.ModeSocket != 0 {
			return false, nil // file of correct type exists
		}

		fd, err := unix.Socket(unix.AF_UNIX, unix.SOCK_DGRAM, 0)
		if err != nil {
			return false, err
		}

		if err := unix.Bind(fd, &unix.SockaddrUnix{Name: local}); err != nil {
			return false, err
		}

		if err := unix.Close(fd); err != nil {
			return false, err
		}
		return true, nil

	case rsync.S_IFIFO:
		if st != nil && st.Mode().Type()&os.ModeNamedPipe != 0 {
			return false, nil // file of correct type exists
		}

		if err := unix.Mkfifo(local, uint32(perm)); err != nil {
			return false, err
		}
		return true, nil
	}
	return false, nil
}
