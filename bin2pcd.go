package pcd

import (
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"
)

var (
	ErrUnsupportFileType = errors.New("unsupport file type")
	ErrFileNotFound      = errors.New("file not found")
	ErrInvalidFileSize   = errors.New("invalid file size")
	ErrEmptyFile         = errors.New("empty file")
)

func BinToPcd(sourceFile string, writer io.Writer) error {
	if sourceFile == "" {
		return errors.New("source file path cannot be empty")
	}

	if writer == nil {
		return errors.New("writer cannot be nil")
	}

	if _, err := os.Stat(sourceFile); os.IsNotExist(err) {
		return fmt.Errorf("%w: %s", ErrFileNotFound, sourceFile)
	}

	f, err := os.Open(sourceFile)
	if err != nil {
		return fmt.Errorf("failed to open file %s: %w", sourceFile, err)
	}
	defer f.Close()

	fileInfo, err := f.Stat()
	if err != nil {
		return fmt.Errorf("failed to get file info: %w", err)
	}

	if fileInfo.Size() == 0 {
		return fmt.Errorf("%w: %s", ErrEmptyFile, sourceFile)
	}

	if fileInfo.Size()%16 != 0 {
		return fmt.Errorf("%w: file size %d is not a multiple of 16 (4 floats per point)", ErrInvalidFileSize, fileInfo.Size())
	}

	ext := strings.ToLower(filepath.Ext(sourceFile))
	switch ext {
	case ".bin":
		bin, err := DecodeBin(f)
		if err != nil {
			return fmt.Errorf("failed to decode bin file: %w", err)
		}

		if len(bin.Points) == 0 {
			return errors.New("decoded bin file contains no points")
		}

		pcd, err := bin.ToPcd()
		if err != nil {
			return fmt.Errorf("failed to convert bin to pcd: %w", err)
		}

		if err := pcd.Encode(writer); err != nil {
			return fmt.Errorf("failed to encode pcd: %w", err)
		}

		return nil

	default:
		return fmt.Errorf("%w: %s", ErrUnsupportFileType, ext)
	}
}
