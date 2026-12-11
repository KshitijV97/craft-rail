package featuredir

import (
	"bytes"
	"io/fs"
	"time"
)

// InMemory is a feature folder whose files are held in memory, such as those
// read from a git commit. files maps a file name in the folder to its
// content; name is how messages name the folder, and its files are named
// name/file.
func InMemory(id, name string, files map[string][]byte) Folder {
	return Folder{
		FS:   memFS(files),
		ID:   id,
		Name: name,
		File: func(file string) string { return name + "/" + file },
	}
}

// memFS is a read-only, flat file system: only the files it holds can be
// opened, and it has no directories.
type memFS map[string][]byte

func (m memFS) Open(name string) (fs.File, error) {
	data, ok := m[name]
	if !ok || !fs.ValidPath(name) {
		return nil, &fs.PathError{Op: "open", Path: name, Err: fs.ErrNotExist}
	}
	return &memFile{name: name, Reader: bytes.NewReader(data), size: int64(len(data))}, nil
}

type memFile struct {
	*bytes.Reader
	name string
	size int64
}

func (f *memFile) Stat() (fs.FileInfo, error) { return memInfo{f.name, f.size}, nil }
func (f *memFile) Close() error               { return nil }

type memInfo struct {
	name string
	size int64
}

func (i memInfo) Name() string       { return i.name }
func (i memInfo) Size() int64        { return i.size }
func (i memInfo) Mode() fs.FileMode  { return 0o444 }
func (i memInfo) ModTime() time.Time { return time.Time{} }
func (i memInfo) IsDir() bool        { return false }
func (i memInfo) Sys() any           { return nil }
