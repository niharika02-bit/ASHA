package service

import (
	"crypto/rand"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"mime/multipart"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"time"
)

var (
	ErrMediaTooLarge    = errors.New("media file exceeds upload limit")
	ErrUnsupportedMedia = errors.New("unsupported media type")
	ErrEmptyMedia       = errors.New("media file is empty")
)

type MediaAsset struct {
	AssetID      string    `json:"assetId"`
	Purpose      string    `json:"purpose"`
	ContentType  string    `json:"contentType"`
	SizeBytes    int64     `json:"sizeBytes"`
	OriginalName string    `json:"originalName"`
	CreatedAt    time.Time `json:"createdAt"`
}

type MediaStore struct {
	Dir      string
	MaxBytes int64
}

func NewMediaStore(dir string, maxBytes int64) (*MediaStore, error) {
	if strings.TrimSpace(dir) == "" {
		return nil, errors.New("media directory is required")
	}
	if maxBytes <= 0 {
		maxBytes = 10 * 1024 * 1024
	}
	if err := os.MkdirAll(dir, 0o750); err != nil {
		return nil, fmt.Errorf("create media directory: %w", err)
	}
	return &MediaStore{Dir: dir, MaxBytes: maxBytes}, nil
}

func (m *MediaStore) Save(file multipart.File, header *multipart.FileHeader, purpose string) (MediaAsset, error) {
	if file == nil || header == nil {
		return MediaAsset{}, ErrEmptyMedia
	}
	if header.Size <= 0 {
		return MediaAsset{}, ErrEmptyMedia
	}
	if header.Size > m.MaxBytes {
		return MediaAsset{}, ErrMediaTooLarge
	}

	limited := io.LimitReader(file, m.MaxBytes+1)
	buf := make([]byte, 512)
	n, err := io.ReadFull(limited, buf)
	if err != nil && err != io.ErrUnexpectedEOF {
		return MediaAsset{}, err
	}
	if n == 0 {
		return MediaAsset{}, ErrEmptyMedia
	}
	buf = buf[:n]
	contentType := http.DetectContentType(buf)
	ext, ok := allowedImageExtension(contentType)
	if !ok {
		return MediaAsset{}, ErrUnsupportedMedia
	}

	id, err := randomAssetID(ext)
	if err != nil {
		return MediaAsset{}, err
	}
	path := filepath.Join(m.Dir, id)
	out, err := os.OpenFile(path, os.O_CREATE|os.O_EXCL|os.O_WRONLY, 0o640)
	if err != nil {
		return MediaAsset{}, fmt.Errorf("create media file: %w", err)
	}
	defer out.Close()

	written, err := out.Write(buf)
	if err != nil {
		_ = os.Remove(path)
		return MediaAsset{}, err
	}
	remaining, err := io.Copy(out, limited)
	if err != nil {
		_ = os.Remove(path)
		return MediaAsset{}, err
	}
	total := int64(written) + remaining
	if total > m.MaxBytes {
		_ = os.Remove(path)
		return MediaAsset{}, ErrMediaTooLarge
	}

	asset := MediaAsset{
		AssetID:      id,
		Purpose:      purpose,
		ContentType:  contentType,
		SizeBytes:    total,
		OriginalName: filepath.Base(header.Filename),
		CreatedAt:    time.Now(),
	}
	if err := out.Close(); err != nil {
		_ = os.Remove(path)
		return MediaAsset{}, err
	}
	meta, err := json.Marshal(asset)
	if err != nil {
		_ = os.Remove(path)
		return MediaAsset{}, err
	}
	if err := os.WriteFile(m.metadataPath(id), meta, 0o640); err != nil {
		_ = os.Remove(path)
		_ = os.Remove(m.metadataPath(id))
		return MediaAsset{}, fmt.Errorf("write media metadata: %w", err)
	}
	return asset, nil
}

func (m *MediaStore) metadataPath(assetID string) string {
	return filepath.Join(m.Dir, assetID+".meta.json")
}

func (m *MediaStore) Metadata(assetID string) (MediaAsset, error) {
	if !m.Exists(assetID) {
		return MediaAsset{}, os.ErrNotExist
	}
	b, err := os.ReadFile(m.metadataPath(assetID))
	if err != nil {
		return MediaAsset{}, err
	}
	var asset MediaAsset
	if err := json.Unmarshal(b, &asset); err != nil {
		return MediaAsset{}, err
	}
	if asset.AssetID != assetID {
		return MediaAsset{}, errors.New("media metadata does not match asset id")
	}
	return asset, nil
}

func (m *MediaStore) Purge() error {
	entries, err := os.ReadDir(m.Dir)
	if err != nil {
		return err
	}
	for _, entry := range entries {
		if entry.IsDir() {
			continue
		}
		name := entry.Name()
		if !strings.HasPrefix(name, "asset-") {
			continue
		}
		if err := os.Remove(filepath.Join(m.Dir, name)); err != nil && !errors.Is(err, os.ErrNotExist) {
			return err
		}
	}
	return nil
}

func (m *MediaStore) Exists(assetID string) bool {
	if filepath.Base(assetID) != assetID || !strings.HasPrefix(assetID, "asset-") {
		return false
	}
	if _, ok := allowedImageExtension(mimeFromExtension(filepath.Ext(assetID))); !ok {
		return false
	}
	info, err := os.Stat(filepath.Join(m.Dir, assetID))
	return err == nil && !info.IsDir()
}

func mimeFromExtension(ext string) string {
	switch strings.ToLower(ext) {
	case ".jpg", ".jpeg":
		return "image/jpeg"
	case ".png":
		return "image/png"
	case ".webp":
		return "image/webp"
	default:
		return ""
	}
}

func allowedImageExtension(contentType string) (string, bool) {
	switch contentType {
	case "image/jpeg":
		return ".jpg", true
	case "image/png":
		return ".png", true
	case "image/webp":
		return ".webp", true
	default:
		return "", false
	}
}

func randomAssetID(ext string) (string, error) {
	buf := make([]byte, 16)
	if _, err := rand.Read(buf); err != nil {
		return "", fmt.Errorf("generate asset id: %w", err)
	}
	return "asset-" + hex.EncodeToString(buf) + ext, nil
}
