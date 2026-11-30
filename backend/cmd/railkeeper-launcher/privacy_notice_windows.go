package main

import (
	"io"
	"os"
	"path/filepath"
)

// Bump this when the disclosure changes so existing Windows profiles see it again.
const privacyNoticeVersion = "2\n"

func privacyNoticePath(cache string) string {
	if cache == "" {
		return ""
	}
	return filepath.Join(cache, "RailKeeper", "webview2-privacy-notice")
}

func hasCurrentPrivacyNotice(path string) bool {
	if path == "" {
		return false
	}
	file, err := os.Open(path)
	if err != nil {
		return false
	}
	defer file.Close()
	data, err := io.ReadAll(io.LimitReader(file, int64(len(privacyNoticeVersion)+1)))
	return err == nil && string(data) == privacyNoticeVersion
}

func recordPrivacyNotice(path string) error {
	dir := filepath.Dir(path)
	if err := os.MkdirAll(dir, 0700); err != nil {
		return err
	}
	file, err := os.CreateTemp(dir, "webview2-notice-*")
	if err != nil {
		return err
	}
	defer os.Remove(file.Name())
	_, writeErr := io.WriteString(file, privacyNoticeVersion)
	closeErr := file.Close()
	if writeErr != nil {
		return writeErr
	}
	if closeErr != nil {
		return closeErr
	}
	return os.Rename(file.Name(), path)
}
