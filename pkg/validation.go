package pkg

import (
	"bytes"
	"errors"
	"io"
	"mime/multipart"
	"path/filepath"
	"strings"

	"github.com/go-playground/validator/v10"
)

var Validation = validator.New()

var (
	ErrFileRequired   = errors.New("file is required")
	ErrFileTooLarge   = errors.New("file size exceeds limit")
	ErrInvalidFileExt = errors.New("invalid file type")
)

type ImageValidatorConfig struct {
	MaxSizeMB int
	AllowExt  []string
}

func ValidateAndReadImage(file *multipart.FileHeader, cfg ImageValidatorConfig) ([]byte, error) {
	if file == nil {
		return nil, ErrFileRequired
	}

	// 1. Cek ukuran file
	maxBytes := int64(cfg.MaxSizeMB) * 1024 * 1024
	if file.Size > maxBytes {
		return nil, ErrFileTooLarge
	}

	// 2. Cek ekstensi file
	ext := strings.ToLower(filepath.Ext(file.Filename))
	allowed := false
	for _, e := range cfg.AllowExt {
		if ext == strings.ToLower(e) {
			allowed = true
			break
		}
	}
	if !allowed {
		return nil, ErrInvalidFileExt
	}

	// 3. Baca file jadi []byte
	src, err := file.Open()
	if err != nil {
		return nil, err
	}
	defer src.Close()

	var buf bytes.Buffer
	if _, err := io.Copy(&buf, src); err != nil {
		return nil, err
	}

	return buf.Bytes(), nil
}
