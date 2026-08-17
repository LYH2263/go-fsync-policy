package fsyncpolicy
import "os"
type File struct { f *os.File }
func Open(f *os.File) *File { return &File{f: f} }
func (df *File) Close() error {
	if df.f == nil { return nil }
	syncErr := df.f.Sync()
	closeErr := df.f.Close()
	df.f = nil
	if syncErr != nil { return syncErr }
	return closeErr
}
