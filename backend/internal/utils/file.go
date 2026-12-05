package utils

import (
	"bytes"
	"context"
	"crypto/rand"
	"encoding/hex"
	"errors"
	"fmt"
	"io"
	"mime/multipart"
	"net/http"
	"path/filepath"
	"strings"
	"time"
)

var (
	ErrFileTooLarge       = errors.New("uploaded file exceeds maximum permitted size")
	ErrInvalidFileType    = errors.New("unsupported file type; only PDF files are allowed")
	ErrStorageUnavailable = errors.New("storage service request failed")
)

var allowedExtensions = map[string]string{
	".pdf": "application/pdf",
}

// SavedFileInfo contains metadata about a securely stored private file.
type SavedFileInfo struct {
	OriginalFilename string
	StoredFilename   string
	StoragePath      string
	MimeType         string
	FileSize         int64
}

// DocumentStorage abstracts private document upload and download operations.
type DocumentStorage interface {
	Upload(ctx context.Context, fileHeader *multipart.FileHeader, subDir string) (*SavedFileInfo, error)
	Download(ctx context.Context, objectPath string) (io.ReadCloser, string, int64, error)
}

// SupabaseStorage stores and retrieves private internship documents in a Supabase Storage bucket.
type SupabaseStorage struct {
	baseURL        string
	serviceRoleKey string
	bucket         string
	maxBytes       int64
	httpClient     *http.Client
}

// NewSupabaseStorage creates a DocumentStorage backed by Supabase Storage REST APIs.
func NewSupabaseStorage(baseURL, serviceRoleKey, bucket string, maxBytes int64) *SupabaseStorage {
	return &SupabaseStorage{
		baseURL:        strings.TrimRight(baseURL, "/"),
		serviceRoleKey: serviceRoleKey,
		bucket:         bucket,
		maxBytes:       maxBytes,
		httpClient:     &http.Client{Timeout: 30 * time.Second},
	}
}

func (s *SupabaseStorage) Upload(ctx context.Context, fileHeader *multipart.FileHeader, subDir string) (*SavedFileInfo, error) {
	if fileHeader == nil {
		return nil, errors.New("file is required")
	}
	if s.maxBytes > 0 && fileHeader.Size > s.maxBytes {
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

	// Read bounded bytes and verify actual content signature.
	limit := s.maxBytes + 1
	if s.maxBytes <= 0 {
		limit = 10*1024*1024 + 1
	}
	data, err := io.ReadAll(io.LimitReader(src, limit))
	if err != nil {
		return nil, fmt.Errorf("failed to read uploaded file: %w", err)
	}
	if s.maxBytes > 0 && int64(len(data)) > s.maxBytes {
		return nil, ErrFileTooLarge
	}

	sniffLen := len(data)
	if sniffLen > 512 {
		sniffLen = 512
	}
	detectedMIME := http.DetectContentType(data[:sniffLen])
	if !strings.HasPrefix(detectedMIME, expectedMIME) {
		return nil, ErrInvalidFileType
	}

	randBytes := make([]byte, 16)
	if _, err := rand.Read(randBytes); err != nil {
		return nil, fmt.Errorf("failed to generate safe filename: %w", err)
	}
	safeName := hex.EncodeToString(randBytes) + ext
	objectPath := strings.Trim(subDir, "/") + "/" + safeName

	endpoint := fmt.Sprintf("%s/storage/v1/object/%s/%s", s.baseURL, s.bucket, objectPath)
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, endpoint, bytes.NewReader(data))
	if err != nil {
		return nil, fmt.Errorf("failed to create storage upload request: %w", err)
	}
	req.Header.Set("apikey", s.serviceRoleKey)
	if !strings.HasPrefix(s.serviceRoleKey, "sb_secret_") {
		req.Header.Set("Authorization", "Bearer "+s.serviceRoleKey)
	}
	req.Header.Set("Content-Type", expectedMIME)
	req.Header.Set("x-upsert", "false")

	resp, err := s.httpClient.Do(req)
	if err != nil {
		return nil, fmt.Errorf("%w: %v", ErrStorageUnavailable, err)
	}
	defer resp.Body.Close()

	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		body, _ := io.ReadAll(io.LimitReader(resp.Body, 1024))
		return nil, fmt.Errorf("%w: status %d: %s", ErrStorageUnavailable, resp.StatusCode, strings.TrimSpace(string(body)))
	}

	return &SavedFileInfo{
		OriginalFilename: filepath.Base(fileHeader.Filename),
		StoredFilename:   safeName,
		StoragePath:      objectPath,
		MimeType:         expectedMIME,
		FileSize:         int64(len(data)),
	}, nil
}

func (s *SupabaseStorage) Download(ctx context.Context, objectPath string) (io.ReadCloser, string, int64, error) {
	cleaned := strings.TrimLeft(filepath.ToSlash(filepath.Clean(objectPath)), "/")
	if cleaned == "" || strings.Contains(cleaned, "..") {
		return nil, "", 0, errors.New("invalid storage object path")
	}

	endpoint := fmt.Sprintf("%s/storage/v1/object/%s/%s", s.baseURL, s.bucket, cleaned)
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, endpoint, nil)
	if err != nil {
		return nil, "", 0, fmt.Errorf("failed to create storage download request: %w", err)
	}
	req.Header.Set("apikey", s.serviceRoleKey)
	if !strings.HasPrefix(s.serviceRoleKey, "sb_secret_") {
		req.Header.Set("Authorization", "Bearer "+s.serviceRoleKey)
	}

	resp, err := s.httpClient.Do(req)
	if err != nil {
		return nil, "", 0, fmt.Errorf("%w: %v", ErrStorageUnavailable, err)
	}
	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		resp.Body.Close()
		return nil, "", 0, fmt.Errorf("%w: status %d", ErrStorageUnavailable, resp.StatusCode)
	}

	contentType := resp.Header.Get("Content-Type")
	if contentType == "" {
		contentType = "application/octet-stream"
	}
	return resp.Body, contentType, resp.ContentLength, nil
}
