package archivefs

import (
	"io"
	"io/fs"
	"sync"
)

// readAtCloser is an open archive file that reads at an offset.
type readAtCloser interface {
	io.ReaderAt
	io.Closer
}

// reopener is an archive file read without holding it open (agni issue 1972). A kept archive holds
// its member index and opens its file only while something reads it: while it is indexed, while a
// member is open, or while a tar or a 7z decodes. The file closes when the last of them is done.
// Holding it open the whole time the archive is kept stopped Windows from deleting or replacing the
// file, and kept one descriptor per kept archive.
type reopener struct {
	open func() (readAtCloser, error)
	mu   sync.RWMutex
	f    readAtCloser
	refs int
}

// acquire opens the file, or counts one more reader of the file already open.
func (r *reopener) acquire() error {
	r.mu.Lock()
	defer r.mu.Unlock()
	if r.f == nil {
		f, err := r.open()
		if err != nil {
			return err
		}
		r.f = f
	}
	r.refs++
	return nil
}

// release counts one reader done, and closes the file after the last.
func (r *reopener) release() {
	r.mu.Lock()
	defer r.mu.Unlock()
	if r.refs--; r.refs == 0 && r.f != nil {
		_ = r.f.Close()
		r.f = nil
	}
}

// ReadAt reads through the open file. With none open, it opens the file for this read alone.
func (r *reopener) ReadAt(p []byte, off int64) (int, error) {
	r.mu.RLock()
	if r.f != nil {
		defer r.mu.RUnlock()
		return r.f.ReadAt(p, off)
	}
	r.mu.RUnlock()
	f, err := r.open()
	if err != nil {
		return 0, err
	}
	defer f.Close()
	return f.ReadAt(p, off)
}

// held wraps every member of t so that reading it holds r's file open until the member closes.
func (r *reopener) held(t *tree) {
	for name, l := range t.files {
		open := l.open
		l.open = func() (io.ReadCloser, error) {
			if err := r.acquire(); err != nil {
				return nil, err
			}
			rc, err := open()
			if err != nil {
				r.release()
				return nil, err
			}
			return &releasing{ReadCloser: rc, release: r.release}, nil
		}
		t.files[name] = l
	}
}

// releasing is a member that lets go of its archive's file when it closes, once.
type releasing struct {
	io.ReadCloser
	release func()
	once    sync.Once
}

func (r *releasing) Close() error {
	err := r.ReadCloser.Close()
	r.once.Do(r.release)
	return err
}

// openReopened opens the archive that open names, without holding its file open past the call. size
// is the file's size.
func openReopened(open func() (readAtCloser, error), size int64) (fs.FS, int64, error) {
	r := &reopener{open: open}
	if err := r.acquire(); err != nil {
		return nil, 0, err
	}
	defer r.release()
	fsys, held, err := openAt(r, size, false)
	if err != nil {
		return nil, 0, err
	}
	if t, ok := fsys.(*tree); ok {
		r.held(t)
	}
	return fsys, held, nil
}
