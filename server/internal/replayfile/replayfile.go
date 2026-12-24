// Package replayfile is how a replay log is kept on disk and read back.
//
// A table that can still commit writes <id>.jsonl, one whole unfiltered
// view per line. Once it is quiet the file is replaced by <id>.jsonl.zst
// (#7511): each line nearly repeats the one before, so a window longer than
// a line takes a 287 MB game to 0.2 MB, where gzip gets 49 MB.
//
// Callers name a replay by its plain path and never look for the
// compressed one themselves. If both exist, a process died between
// publishing one and removing the other: they hold the same lines, and the
// plain file is the one later lines go to, so it wins.
package replayfile

import (
	"bufio"
	"bytes"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"os"
	"path/filepath"
	"time"

	"github.com/klauspost/compress/zstd"
)

// Ext is what a compressed replay adds to the plain name.
const Ext = ".zst"

// windowSize is many lines long: a late four-player view is a few hundred
// kilobytes. It is also what a reader must hold in memory.
const windowSize = 8 << 20

// ErrChanged is Compress or Rewrite refusing to publish because the file
// changed while it was being read.
var ErrChanged = errors.New("replayfile: the file changed while it was being read")

// Compressed is the compressed file's path for a plain path.
func Compressed(plain string) string { return plain + Ext }

// File is an open replay, read as plain JSONL whichever way it is stored.
type File struct {
	io.Reader
	// Size is the length of the plain JSONL.
	Size int64
	// ModTime is when the last line was written.
	ModTime time.Time

	f   *os.File
	dec *zstd.Decoder
}

// Plain is the underlying file when the replay is stored uncompressed, for
// a caller that can seek it, and nil otherwise.
func (r *File) Plain() *os.File {
	if r.dec != nil {
		return nil
	}
	return r.f
}

// Close releases the file.
func (r *File) Close() error {
	if r.dec != nil {
		r.dec.Close()
	}
	return r.f.Close()
}

// Open opens the replay at plain in whichever form it is stored. The error
// satisfies errors.Is(err, fs.ErrNotExist) when there is neither.
func Open(plain string) (*File, error) {
	// Twice, because the replay may change form between the two looks.
	for range 2 {
		f, err := openPlain(plain)
		if !errors.Is(err, fs.ErrNotExist) {
			return f, err
		}
		f, err = openCompressed(Compressed(plain))
		if !errors.Is(err, fs.ErrNotExist) {
			return f, err
		}
	}
	return nil, fmt.Errorf("replayfile: %s: %w", filepath.Base(plain), fs.ErrNotExist)
}

func openPlain(path string) (*File, error) {
	f, err := os.Open(path) //nolint:gosec // built from a uuid and a fixed layout
	if err != nil {
		return nil, err
	}
	info, err := f.Stat()
	if err != nil {
		_ = f.Close()
		return nil, err
	}
	return &File{Reader: f, Size: info.Size(), ModTime: info.ModTime(), f: f}, nil
}

func openCompressed(path string) (*File, error) {
	f, err := os.Open(path) //nolint:gosec // built from a uuid and a fixed layout
	if err != nil {
		return nil, err
	}
	fail := func(err error) (*File, error) {
		_ = f.Close()
		return nil, fmt.Errorf("replayfile: %s: %w", filepath.Base(path), err)
	}
	info, err := f.Stat()
	if err != nil {
		return fail(err)
	}
	head := make([]byte, zstd.HeaderMaxSize)
	n, err := f.ReadAt(head, 0)
	if err != nil && !errors.Is(err, io.EOF) {
		return fail(err)
	}
	var h zstd.Header
	if err := h.Decode(head[:n]); err != nil {
		return fail(err)
	}
	dec, err := zstd.NewReader(f, zstd.WithDecoderConcurrency(1), zstd.WithDecoderMaxWindow(windowSize))
	if err != nil {
		return fail(err)
	}
	size := int64(h.FrameContentSize) //nolint:gosec // a file length
	if !h.HasFCS {
		// zstd leaves the size out of the header of a file this small
		// (under 256 bytes), so count it.
		if size, err = io.Copy(io.Discard, dec); err == nil {
			if _, err = f.Seek(0, io.SeekStart); err == nil {
				err = dec.Reset(f)
			}
		}
		if err != nil {
			dec.Close()
			return fail(err)
		}
	}
	return &File{Reader: dec, Size: size, ModTime: info.ModTime(), f: f, dec: dec}, nil
}

// newWriter compresses a replay whose plain length is known, which goes in
// the header so a reader has it before reading.
func newWriter(w io.Writer, size int64) (*zstd.Encoder, error) {
	enc, err := zstd.NewWriter(nil, zstd.WithEncoderLevel(zstd.SpeedBetterCompression),
		zstd.WithWindowSize(windowSize), zstd.WithEncoderConcurrency(1))
	if err != nil {
		return nil, err
	}
	enc.ResetContentSize(w, size)
	return enc, nil
}

// Compress replaces the plain replay with its compressed form. The slow
// part, reading and compressing, runs without any lock; publish is then
// called around the swap, so the caller can hold the locks its writers use
// for just that moment, or refuse by returning an error. If the plain file
// changed since it was read, nothing is replaced and the error is
// ErrChanged. A missing plain file is not an error: there is nothing to do.
//
// It returns the plain and the compressed size, both 0 if nothing was done.
func Compress(plain string, publish func(swap func() error) error) (before, after int64, err error) {
	src, err := openPlain(plain)
	if errors.Is(err, fs.ErrNotExist) {
		return 0, 0, nil
	}
	if err != nil {
		return 0, 0, err
	}
	defer func() { _ = src.Close() }()
	was, err := src.f.Stat()
	if err != nil {
		return 0, 0, err
	}
	err = writeBeside(Compressed(plain), was, func(w io.Writer) error {
		enc, err := newWriter(w, was.Size())
		if err != nil {
			return err
		}
		if _, err := io.CopyN(enc, src, was.Size()); err != nil {
			_ = enc.Close()
			return err
		}
		return enc.Close()
	}, func(rename func() error) error {
		return publish(func() error {
			if !unchanged(plain, was) {
				return ErrChanged
			}
			if err := rename(); err != nil {
				return err
			}
			return os.Remove(plain)
		})
	})
	if err != nil {
		return 0, 0, err
	}
	if info, serr := os.Stat(Compressed(plain)); serr == nil {
		after = info.Size()
	}
	return was.Size(), after, nil
}

// unchanged reports whether the file at path is still the one was describes.
func unchanged(path string, was fs.FileInfo) bool {
	now, err := os.Stat(path)
	return err == nil && os.SameFile(was, now) && now.Size() == was.Size() && now.ModTime().Equal(was.ModTime())
}

// Expand puts a compressed replay back as a plain file, for a table that is
// about to write to it again. It does nothing if the plain file exists or
// there is no compressed one. The caller holds the lock its writers use.
func Expand(plain string) error {
	if _, err := os.Stat(plain); err == nil {
		return nil
	}
	src, err := openCompressed(Compressed(plain))
	if errors.Is(err, fs.ErrNotExist) {
		return nil
	}
	if err != nil {
		return err
	}
	defer func() { _ = src.Close() }()
	info, err := src.f.Stat()
	if err != nil {
		return err
	}
	err = writeBeside(plain, info, func(w io.Writer) error {
		_, err := io.Copy(w, src)
		return err
	}, func(rename func() error) error { return rename() })
	if err != nil {
		return err
	}
	return os.Remove(Compressed(plain))
}

// Append adds one line to the replay, putting a compressed one back as a
// plain file first. An earlier append cut short, by a full disk or a dying
// process, leaves a last line with no newline; it is cut off before
// writing, because a reader stops at the first line it cannot decode and
// would lose everything after it. The caller holds the lock its writers use.
func Append(plain string, line []byte) error {
	const flags = os.O_APPEND | os.O_RDWR
	f, err := os.OpenFile(plain, flags, 0o644) //nolint:gosec // built from a uuid and a fixed layout
	if errors.Is(err, fs.ErrNotExist) {
		if err := Expand(plain); err != nil {
			return fmt.Errorf("expand replay: %w", err)
		}
		f, err = os.OpenFile(plain, flags|os.O_CREATE, 0o644) //nolint:gosec // as above
	}
	if err != nil {
		return err
	}
	defer func() { _ = f.Close() }()
	end, err := cutTornLine(f)
	if err != nil {
		return fmt.Errorf("repair replay: %w", err)
	}
	if _, err := f.Write(append(line, '\n')); err != nil {
		// The next append would do this too, but there may not be one.
		_ = f.Truncate(end)
		return fmt.Errorf("append replay line: %w", err)
	}
	return nil
}

// cutTornLine truncates f after its last newline and returns its length. A
// file that ends in one, as nearly all do, costs a one-byte read.
func cutTornLine(f *os.File) (int64, error) {
	info, err := f.Stat()
	if err != nil {
		return 0, err
	}
	size := info.Size()
	buf := make([]byte, 1)
	for end := size; end > 0; {
		n := min(end, int64(len(buf)))
		if _, err := f.ReadAt(buf[:n], end-n); err != nil {
			return 0, err
		}
		if i := bytes.LastIndexByte(buf[:n], '\n'); i >= 0 {
			if keep := end - n + int64(i) + 1; keep < size {
				return keep, f.Truncate(keep)
			}
			return size, nil
		}
		end -= n
		if len(buf) == 1 {
			buf = make([]byte, 64<<10)
		}
	}
	return 0, f.Truncate(0)
}

// Rewrite passes the replay, as plain JSONL, through edit and publishes the
// result in the form it was stored in. edit reports whether it changed
// anything; if not, the file is left alone. A missing replay is not an
// error. Both forms are rewritten if a crash left both. The caller holds
// the lock its writers use; one that cannot, being another process, gets
// ErrChanged and an untouched file if it was written to meanwhile.
func Rewrite(plain string, edit func(w io.Writer, r io.Reader) (changed bool, err error)) error {
	var first error
	for _, open := range []func() (*File, error){
		func() (*File, error) { return openPlain(plain) },
		func() (*File, error) { return openCompressed(Compressed(plain)) },
	} {
		src, err := open()
		if errors.Is(err, fs.ErrNotExist) {
			continue
		}
		if err == nil {
			err = rewriteOne(src, edit)
			_ = src.Close()
		}
		if err != nil && first == nil {
			first = err
		}
	}
	return first
}

var errUnchanged = errors.New("unchanged")

func rewriteOne(src *File, edit func(w io.Writer, r io.Reader) (bool, error)) error {
	info, err := src.f.Stat()
	if err != nil {
		return err
	}
	path := src.f.Name()
	err = writeBeside(path, info, func(w io.Writer) error {
		if src.dec == nil {
			return editOnce(w, src, edit)
		}
		// The header states the plain length, which the edit changes, so
		// the plain text is staged first.
		stage, err := os.CreateTemp(filepath.Dir(path), filepath.Base(path)+".*.tmp")
		if err != nil {
			return err
		}
		defer func() {
			_ = stage.Close()
			_ = os.Remove(stage.Name())
		}()
		if err := editOnce(stage, src, edit); err != nil {
			return err
		}
		size, err := stage.Seek(0, io.SeekCurrent)
		if err != nil {
			return err
		}
		if _, err := stage.Seek(0, io.SeekStart); err != nil {
			return err
		}
		enc, err := newWriter(w, size)
		if err != nil {
			return err
		}
		if _, err := io.Copy(enc, stage); err != nil {
			_ = enc.Close()
			return err
		}
		return enc.Close()
	}, func(rename func() error) error {
		if !unchanged(path, info) {
			return ErrChanged
		}
		return rename()
	})
	if errors.Is(err, errUnchanged) {
		return nil
	}
	return err
}

func editOnce(w io.Writer, r io.Reader, edit func(w io.Writer, r io.Reader) (bool, error)) error {
	bw := bufio.NewWriter(w)
	changed, err := edit(bw, r)
	if err != nil {
		return err
	}
	if !changed {
		return errUnchanged
	}
	return bw.Flush()
}

// writeBeside writes a file next to path and hands publish the rename that
// puts it there. The file keeps like's mode and time, and is on disk before
// the rename, since what it replaces is about to go.
func writeBeside(path string, like fs.FileInfo, write func(io.Writer) error, publish func(rename func() error) error) error {
	tmp, err := os.CreateTemp(filepath.Dir(path), filepath.Base(path)+".*.tmp")
	if err != nil {
		return err
	}
	defer func() { _ = os.Remove(tmp.Name()) }() // gone already once renamed
	err = write(tmp)
	if err == nil {
		err = tmp.Sync()
	}
	if cerr := tmp.Close(); err == nil {
		err = cerr
	}
	if err != nil {
		return err
	}
	if err := os.Chmod(tmp.Name(), like.Mode().Perm()); err != nil {
		return err
	}
	if err := os.Chtimes(tmp.Name(), like.ModTime(), like.ModTime()); err != nil {
		return err
	}
	return publish(func() error { return os.Rename(tmp.Name(), path) })
}

// Remove deletes the replay in either form.
func Remove(plain string) error {
	var first error
	for _, p := range []string{plain, Compressed(plain)} {
		if err := os.Remove(p); err != nil && !errors.Is(err, fs.ErrNotExist) && first == nil {
			first = err
		}
	}
	return first
}
