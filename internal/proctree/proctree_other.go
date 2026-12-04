//go:build !linux

package proctree

// Supported reports whether Scan works on this OS.
const Supported = false

// Scan is not implemented on this OS yet.
func Scan() (*Snapshot, error) {
	return nil, ErrUnsupported
}
