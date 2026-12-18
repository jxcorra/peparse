package files

import (
	"archive/zip"
	"errors"
	"io"
	"os"
	"path/filepath"
	"strings"
)

const maxEntrySize = 10 << 20

var errEscapes = errors.New("archive entry escapes destination")

// CASE: FILE-ZIP-1 | bad | archive entry name joined onto the destination
func ZipSlipBad(archive, dest string) error {
	reader, err := zip.OpenReader(archive)
	if err != nil {
		return err
	}
	defer reader.Close()

	for _, entry := range reader.File {
		target := filepath.Join(dest, entry.Name)

		out, err := os.OpenFile(target, os.O_CREATE|os.O_WRONLY|os.O_TRUNC, 0o600)
		if err != nil {
			return err
		}

		if err := copyEntry(out, entry); err != nil {
			return err
		}
	}

	return nil
}

// CASE: FILE-ZIP-2 | good | entry path must stay under the destination
func ZipSlipGood(archive, dest string) error {
	reader, err := zip.OpenReader(archive)
	if err != nil {
		return err
	}
	defer reader.Close()

	root := filepath.Clean(dest) + string(os.PathSeparator)

	for _, entry := range reader.File {
		target := filepath.Join(dest, entry.Name)
		if !strings.HasPrefix(target, root) {
			return errEscapes
		}

		out, err := os.OpenFile(target, os.O_CREATE|os.O_WRONLY|os.O_TRUNC, 0o600)
		if err != nil {
			return err
		}

		if err := copyEntry(out, entry); err != nil {
			return err
		}
	}

	return nil
}

func copyEntry(out *os.File, entry *zip.File) error {
	defer out.Close()

	in, err := entry.Open()
	if err != nil {
		return err
	}
	defer in.Close()

	_, err = io.Copy(out, io.LimitReader(in, maxEntrySize))

	return err
}
