package main

import (
	"bytes"
	"encoding/base64"
	"fmt"
	"image/png"
	"os"
	"path/filepath"
	"strings"
)

// The share canvas currently renders at most 1880 x 1188 pixels.
const maxSharePNGBytes = 16 * 1024 * 1024

func decodeSharePNG(dataURL string) ([]byte, error) {
	const prefix = "data:image/png;base64,"
	if !strings.HasPrefix(dataURL, prefix) {
		return nil, fmt.Errorf("expected a PNG data URL")
	}
	encoded := strings.TrimPrefix(dataURL, prefix)
	if len(encoded) > base64.StdEncoding.EncodedLen(maxSharePNGBytes) {
		return nil, fmt.Errorf("PNG exceeds size limit")
	}
	data, err := base64.StdEncoding.DecodeString(encoded)
	if err != nil || len(data) > maxSharePNGBytes {
		return nil, fmt.Errorf("invalid or oversized PNG data")
	}
	cfg, err := png.DecodeConfig(bytes.NewReader(data))
	if err != nil || cfg.Width <= 0 || cfg.Height <= 0 || cfg.Width > 4096 || cfg.Height > 4096 || int64(cfg.Width)*int64(cfg.Height) > 8*1024*1024 {
		return nil, fmt.Errorf("invalid PNG dimensions or header")
	}
	if _, err := png.Decode(bytes.NewReader(data)); err != nil {
		return nil, fmt.Errorf("invalid PNG: %w", err)
	}
	return data, nil
}

// Like Excel export, never overwrite an existing user file.
func saveSharePNG(destination string, data []byte) error {
	if !filepath.IsAbs(destination) || !strings.EqualFold(filepath.Ext(destination), ".png") {
		return fmt.Errorf("expected an absolute PNG destination")
	}
	out, err := os.OpenFile(destination, os.O_WRONLY|os.O_CREATE|os.O_EXCL, 0600)
	if os.IsExist(err) {
		return fmt.Errorf("image already exists; choose a different filename: %s", destination)
	}
	if err != nil {
		return err
	}
	if _, err = out.Write(data); err == nil {
		err = out.Sync()
	}
	if closeErr := out.Close(); err == nil {
		err = closeErr
	}
	if err != nil {
		_ = os.Remove(destination)
	}
	return err
}
