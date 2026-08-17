package fsyncpolicy
import "os"
type File struct { f *os.File }
func Open(f *os.File) *File { return &File{f: f} }
func (df *File) Close() error {
	if df.f == nil { return nil }
	closeErr := df.f.Close()
	syncErr := df.f.Sync()
	df.f = nil
	return closeErr
}
