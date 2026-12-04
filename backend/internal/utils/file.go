package utils

import (
	"crypto/rand"
	"encoding/hex"
	"errors"
	"fmt"
	"io"
	"mime/multipart"
	"net/http"
	"os"
	"path/filepath"
	"strings"
)

var (
	ErrFileTooLarge    = errors.New("uploaded file exceeds maximum permitted size")
	ErrInvalidFileType = errors.New("unsupported file type; allowed types are PDF, PNG, and JPEG")
)

var allowedExtensions = map[string]string{
	".pdf":  "application/pdf",
	".png":  "image/png",
	".jpg":  "image/jpeg",
	".jpeg": "image/jpeg",
}

// SavedFileInfo contains metadata about a securely stored private file.
type SavedFileInfo struct {
	OriginalFilename string
	StoredFilename   string
	StoragePath      string
	MimeType         string
	FileSize         int64
}

// SavePrivateDocumentDetailed validates and stores a multipart file privately, returning full metadata.
func SavePrivateDocumentDetailed(fileHeader *multipart.FileHeader, baseDir, subDir string, maxBytes int64) (*SavedFileInfo, error) {
	if fileHeader == nil {
		return nil, errors.New("file is required")
	}
	if maxBytes > 0 && fileHeader.Size > maxBytes {
		return nil, ErrFileTooLarge
	}

	ext := strings.ToLower(filepath.Ext(fileHeader.Filename))
	expectedMIME, ok := allowedExtensions[ext]
	if !ok {
		return nil, ErrInvalidFileType
	}

	src, err := fileHeader.Open()
	if err != nil {
		return nil, fmt.Errorf("failed to open uploaded file: %w", err)
	}
	defer src.Close()

	// Read header bytes for content-type sniffing.
	sniffBuf := make([]byte, 512)
	n, err := src.Read(sniffBuf)
	if err != nil && !errors.Is(err, io.EOF) {
		return nil, fmt.Errorf("failed to read uploaded file: %w", err)
	}
	detectedMIME := http.DetectContentType(sniffBuf[:n])
	if !strings.HasPrefix(detectedMIME, expectedMIME) {
		return nil, ErrInvalidFileType
	}

	if _, err := src.Seek(0, io.SeekStart); err != nil {
		return nil, fmt.Errorf("failed to reset file reader: %w", err)
	}

	targetDir := filepath.Join(baseDir, subDir)
	if err := os.MkdirAll(targetDir, 0750); err != nil {
		return nil, fmt.Errorf("failed to prepare upload directory: %w", err)
	}

	randBytes := make([]byte, 16)
	if _, err := rand.Read(randBytes); err != nil {
		return nil, fmt.Errorf("failed to generate safe filename: %w", err)
	}
	safeName := hex.EncodeToString(randBytes) + ext
	destPath := filepath.Join(targetDir, safeName)

	dst, err := os.OpenFile(destPath, os.O_CREATE|os.O_WRONLY|os.O_EXCL, 0640)
	if err != nil {
		return nil, fmt.Errorf("failed to create destination file: %w", err)
	}
	defer dst.Close()

	// Enforce maxBytes while copying in case Size header was spoofed.
	limited := io.LimitReader(src, maxBytes+1)
	written, err := io.Copy(dst, limited)
	if err != nil {
		_ = os.Remove(destPath)
		return nil, fmt.Errorf("failed to write uploaded file: %w", err)
	}
	if maxBytes > 0 && written > maxBytes {
		_ = os.Remove(destPath)
		return nil, ErrFileTooLarge
	}

	return &SavedFileInfo{
		OriginalFilename: filepath.Base(fileHeader.Filename),
		StoredFilename:   safeName,
		StoragePath:      filepath.ToSlash(filepath.Join(subDir, safeName)),
		MimeType:         expectedMIME,
		FileSize:         written,
	}, nil
}

// SavePrivateDocument validates a multipart file's size, extension, and content signature,
// then writes it to baseDir/subDir with a cryptographically random filename.
func SavePrivateDocument(fileHeader *multipart.FileHeader, baseDir, subDir string, maxBytes int64) (string, error) {
	info, err := SavePrivateDocumentDetailed(fileHeader, baseDir, subDir, maxBytes)
	if err != nil {
		return "", err
	}
	return info.StoragePath, nil
}
