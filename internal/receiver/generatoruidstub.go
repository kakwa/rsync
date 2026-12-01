//go:build !linux && !darwin

package receiver

import "io/fs"

func (rt *Transfer) setUid(_ *File, _ fs.FileInfo) (bool, error) {
	return false, nil
}
