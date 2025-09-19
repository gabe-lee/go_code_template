package main

import (
	"io"
	"os"
	"slices"
)

type FileWriter struct {
	buf      []byte
	file     *os.File
	nBuf     int
	nFile    int
	canFlush bool
}

func NewFileWriter() *FileWriter {
	fw := FileWriter{
		buf:      make([]byte, 1024),
		nBuf:     0,
		nFile:    0,
		file:     nil,
		canFlush: true,
	}
	return &fw
}

func (fw *FileWriter) StartNewFile(f *os.File) {
	fw.nFile = 0
	fw.nBuf = 0
	fw.file = f
	fw.canFlush = true
}

func (fw *FileWriter) BufferedBytes() []byte {
	return fw.buf[0:fw.nBuf]
}
func (fw *FileWriter) BufferedLen() int {
	return fw.nBuf
}

func (fw *FileWriter) Flush() error {
	if !fw.canFlush {
		return nil
	}
	if fw.nBuf == 0 {
		return nil
	}
	n, err := fw.file.Write(fw.buf[0:fw.nBuf])
	if n < fw.nBuf && err == nil {
		err = io.ErrShortWrite
	}
	if err != nil {
		if n > 0 && n < fw.nBuf {
			copy(fw.buf[0:fw.nBuf-n], fw.buf[n:fw.nBuf])
		}
		fw.nBuf -= n
		fw.nFile += n
		return err
	}
	fw.nBuf = 0
	fw.nFile += n
	return nil
}

func (fw *FileWriter) WriteByte(b byte) error {
	if fw.nBuf == len(fw.buf) {
		if fw.canFlush {
			err := fw.Flush()
			if err != nil {
				return err
			}
		} else {
			fw.buf = slices.Grow(fw.buf, 8)
			fw.buf = fw.buf[:fw.nBuf+8]
		}
	}
	fw.buf[fw.nBuf] = b
	fw.nBuf += 1
	return nil
}

func (fw *FileWriter) SetCanFlush(state bool) {
	fw.canFlush = state
}

func (fw *FileWriter) TruncateBuffer() {
	fw.nBuf = 0
}
