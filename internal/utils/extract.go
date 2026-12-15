package utils

import (
	"archive/tar"
	"context"
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"
)

type contextReader struct {
	ctx    context.Context
	reader io.Reader
}

func (r contextReader) Read(p []byte) (int, error) {
	if err := r.ctx.Err(); err != nil {
		return 0, err
	}
	return r.reader.Read(p)
}

func Extract(ctx context.Context, destDir string, r io.Reader) error {
	tr := tar.NewReader(r)

	for {
		if err := ctx.Err(); err != nil {
			return err
		}

		header, err := tr.Next()
		if err == io.EOF {
			break // End of archive
		}
		if err != nil {
			return fmt.Errorf("read archive header: %w", err)
		}

		name := header.Name

		if header.Typeflag == tar.TypeDir {
			name = strings.TrimSuffix(name, "/")
		}

		// verify entries are local to prevent writing outside of temp directory
		relPath, err := filepath.Localize(name)
		if err != nil {
			return fmt.Errorf("invalid archive path %s: %w", name, err)
		}

		destPath := filepath.Join(destDir, relPath)

		switch header.Typeflag {
		case tar.TypeDir:
			if err := os.MkdirAll(destPath, 0700); err != nil {
				return fmt.Errorf("create directory: %w", err)
			}
			continue
		case tar.TypeReg:
			if err := os.MkdirAll(filepath.Dir(destPath), 0700); err != nil {
				return fmt.Errorf("create parent directory: %w", err)
			}
		default:
			return fmt.Errorf("unsupported archive entry: %s", name)
		}

		f, err := os.OpenFile(destPath, os.O_CREATE|os.O_WRONLY|os.O_EXCL, 0600)
		if err != nil {
			return fmt.Errorf("create file: %w", err)
		}

		_, copyErr := io.Copy(f, contextReader{ctx, tr})

		closeErr := f.Close()
		if err := errors.Join(closeErr, copyErr); err != nil {
			return fmt.Errorf("write extracted file: %w", err)
		}
	}

	return nil
}
