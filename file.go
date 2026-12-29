package shrinkee

import (
	"bytes"
	"io"
	"os"
	"path/filepath"
	"strconv"
)

// File is one image to send. Set one of Path, Bytes and Reader.
type File struct {
	// ID is your own ID for this file, repeated in FileResult.
	ID string
	// Name is the file name to send. The default is the name in Path.
	Name string
	// Path of a file on disk.
	Path string
	// Bytes of an image in memory.
	Bytes []byte
	// Reader is read to its end.
	Reader io.Reader
}

// loadedFile is the bytes and the name of one image, read before the first attempt.
type loadedFile struct {
	name string
	data []byte
}

// resultID is the caller's ID, else the path, else the position in the input.
func (f File) resultID(position int) string {
	switch {
	case f.ID != "":
		return f.ID
	case f.Path != "":
		return f.Path
	}
	return strconv.Itoa(position)
}

// load reads the image. A limit above 0 refuses a larger file before it is loaded into memory.
func (f File) load(limit int64) (loadedFile, error) {
	sources := 0
	for _, set := range []bool{f.Path != "", f.Bytes != nil, f.Reader != nil} {
		if set {
			sources++
		}
	}
	if sources > 1 {
		return loadedFile{}, invalid("set only one of Path, Bytes and Reader")
	}

	file := loadedFile{name: f.Name, data: f.Bytes}
	var err error
	switch {
	case f.Path != "":
		if file.name == "" {
			file.name = filepath.Base(f.Path)
		}
		file.data, err = readPath(f.Path, limit)
	case f.Reader != nil:
		file.data, err = readAll(f.Reader, limit)
	}
	if err != nil {
		return loadedFile{}, err
	}
	if limit > 0 && int64(len(file.data)) > limit {
		return loadedFile{}, tooLarge(int64(len(file.data)))
	}
	if len(file.data) == 0 {
		return loadedFile{}, invalid("the file is empty")
	}
	if file.name == "" {
		file.name = "image"
	}
	return file, nil
}

func readPath(path string, limit int64) ([]byte, error) {
	info, err := os.Stat(path)
	if err != nil {
		return nil, err
	}
	if limit > 0 && info.Size() > limit {
		return nil, tooLarge(info.Size())
	}
	return os.ReadFile(path)
}

func readAll(reader io.Reader, limit int64) ([]byte, error) {
	if limit <= 0 {
		return io.ReadAll(reader)
	}
	if size, ok := remaining(reader); ok && size > limit {
		return nil, tooLarge(size)
	}
	var buffer bytes.Buffer
	// One byte more than the limit shows that the file is too large.
	_, err := buffer.ReadFrom(io.LimitReader(reader, limit+1))
	return buffer.Bytes(), err
}

// remaining is the number of bytes left in a reader that can seek.
func remaining(reader io.Reader) (int64, bool) {
	seeker, ok := reader.(io.Seeker)
	if !ok {
		return 0, false
	}
	current, err := seeker.Seek(0, io.SeekCurrent)
	if err != nil {
		return 0, false
	}
	end, err := seeker.Seek(0, io.SeekEnd)
	if err != nil {
		return 0, false
	}
	if _, err := seeker.Seek(current, io.SeekStart); err != nil {
		return 0, false
	}
	return end - current, true
}
