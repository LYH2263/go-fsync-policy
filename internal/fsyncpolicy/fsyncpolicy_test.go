package fsyncpolicy_test
import ("os"; "testing"; "github.com/LYH2263/go-fsync-policy/internal/fsyncpolicy")
func TestCloseReturnsSyncError(t *testing.T) {
	dir := t.TempDir()
	f, err := os.Open(dir)
	if err != nil { t.Fatal(err) }
	df := fsyncpolicy.Open(f)
	if err := df.Close(); err == nil { t.Fatal("want sync error on directory fd") }
}
