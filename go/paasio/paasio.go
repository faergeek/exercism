package paasio

import (
	"io"
	"sync"
)

type readCounter struct {
	sync.RWMutex
	reader    io.Reader
	bytesRead int64
	nReads    int
}

type writeCounter struct {
	sync.RWMutex
	writer       io.Writer
	bytesWritten int64
	nWrites      int
}

type readWriteCounter struct {
	readCounter
	writeCounter
}

func NewWriteCounter(writer io.Writer) WriteCounter {
	return &writeCounter{writer: writer}
}

func NewReadCounter(reader io.Reader) ReadCounter {
	return &readCounter{reader: reader}
}

func NewReadWriteCounter(readwriter io.ReadWriter) ReadWriteCounter {
	return &readWriteCounter{reader: readwriter, writer: readwriter}
}

func (rc *readCounter) Read(p []byte) (int, error) {
	rc.Lock()
	defer rc.Unlock()

	n, err := rc.reader.Read(p)
	rc.bytesRead += int64(n)
	rc.nReads++
	return n, err
}

func (rc *readCounter) ReadCount() (int64, int) {
	rc.RLock()
	defer rc.RUnlock()

	return rc.bytesRead, rc.nReads
}

func (wc *writeCounter) Write(p []byte) (int, error) {
	wc.Lock()
	defer wc.Unlock()

	n, err := wc.writer.Write(p)
	wc.bytesWritten += int64(n)
	wc.nWrites++
	return n, err
}

func (wc *writeCounter) WriteCount() (int64, int) {
	wc.RLock()
	defer wc.RUnlock()

	return wc.bytesWritten, wc.nWrites
}
