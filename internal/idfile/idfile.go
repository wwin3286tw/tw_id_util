// Package idfile provides streaming text and ZIP I/O without extracting files.
package idfile

import (
	"archive/zip"
	"bufio"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"
)

func supported(path string) bool {
	ext := strings.ToLower(filepath.Ext(path))
	return ext == ".txt" || ext == ".zip"
}

// Write publishes a complete output file only after all writes and closes succeed.
// An existing destination is replaced on success.
func Write(path string, stdout io.Writer, produce func(io.Writer) error) error {
	return WriteWithSync(path, stdout, produce, false)
}

// WriteWithSync optionally syncs file contents before close and rename.
// It does not sync the directory or promise power-loss durability.
func WriteWithSync(path string, stdout io.Writer, produce func(io.Writer) error, syncFile bool) error {
	if syncFile && path == "" {
		return fmt.Errorf("同步寫入須指定檔案")
	}
	if path == "" {
		b := bufio.NewWriter(stdout)
		if err := produce(b); err != nil {
			return err
		}
		return b.Flush()
	}
	if !supported(path) {
		return fmt.Errorf("輸出副檔名須為 .txt 或 .zip")
	}
	f, err := os.CreateTemp(filepath.Dir(path), ".tw_id_util-*")
	if err != nil {
		return err
	}
	defer os.Remove(f.Name())
	defer f.Close()
	var target io.Writer = f
	var zw *zip.Writer
	if strings.EqualFold(filepath.Ext(path), ".zip") {
		zw = zip.NewWriter(f)
		target, err = zw.Create("ids.txt")
		if err != nil {
			return err
		}
	}
	b := bufio.NewWriterSize(target, 64*1024)
	if err = produce(b); err != nil {
		return err
	}
	if err = b.Flush(); err != nil {
		return err
	}
	if zw != nil {
		if err = zw.Close(); err != nil {
			return err
		}
	}
	if syncFile {
		if err = f.Sync(); err != nil {
			return err
		}
	}
	if err = f.Close(); err != nil {
		return err
	}
	return os.Rename(f.Name(), path)
}

func scan(r io.Reader, visit func(string) error) error {
	s := bufio.NewScanner(r)
	line := 0
	for s.Scan() {
		line++
		if err := visit(s.Text()); err != nil {
			return fmt.Errorf("第 %d 行：%w", line, err)
		}
	}
	return s.Err()
}

func Read(path string, visit func(string) error) error {
	if !supported(path) {
		return fmt.Errorf("輸入副檔名須為 .txt 或 .zip")
	}
	if strings.EqualFold(filepath.Ext(path), ".zip") {
		z, err := zip.OpenReader(path)
		if err != nil {
			return err
		}
		defer z.Close()
		var entry *zip.File
		for _, f := range z.File {
			if f.Name == "ids.txt" && !f.FileInfo().IsDir() {
				if entry != nil {
					return fmt.Errorf("ZIP 中有重複的 ids.txt")
				}
				entry = f
			}
		}
		if entry == nil {
			return fmt.Errorf("ZIP 缺少 ids.txt")
		}
		r, err := entry.Open()
		if err != nil {
			return err
		}
		defer r.Close()
		return scan(r, visit)
	}
	f, err := os.Open(path)
	if err != nil {
		return err
	}
	defer f.Close()
	return scan(f, visit)
}
