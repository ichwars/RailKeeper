package api

import (
	"bytes"
	"errors"
	"io"
	"mime"
	"net/http"
	"os"
	"path"
	"strings"
	"time"
)

type vehicleMediaDisposition int

const (
	mediaDownload vehicleMediaDisposition = iota
	mediaAttachmentPreview
	mediaImagePreview
)

type storedVehicleMedia struct {
	name, blobID, storagePath string
}

func (a *App) serveStoredVehicleMedia(
	w http.ResponseWriter, r *http.Request, media storedVehicleMedia, mode vehicleMediaDisposition, failureCode string,
) {
	detail := "Bild konnte nicht geladen werden."
	pathCode := "image_path_invalid"
	if failureCode == "attachment_download_failed" {
		detail = "Beilage konnte nicht geladen werden."
		pathCode = "attachment_path_invalid"
	}
	if failureCode == "image_thumbnail_failed" {
		detail = "Bildvorschau konnte nicht geladen werden."
	}

	var content io.ReadSeeker
	var modified time.Time
	if media.blobID != "" {
		data, err := a.loadFileBlob(r.Context(), media.blobID)
		if err != nil {
			a.logger.Error("vehicle media blob load failed", "error", err)
			respondProblem(w, http.StatusInternalServerError, failureCode, detail)
			return
		}
		content = bytes.NewReader(data)
		modified = time.Now().UTC()
	} else {
		if _, err := confinedDataPath(a.dataDir, media.storagePath); err != nil {
			respondProblem(w, http.StatusInternalServerError, pathCode, detail)
			return
		}
		root, err := os.OpenRoot(a.dataDir)
		if err != nil {
			a.logger.Error("vehicle media directory open failed", "error", err)
			respondProblem(w, http.StatusInternalServerError, failureCode, detail)
			return
		}
		defer func() { _ = root.Close() }()
		file, err := root.Open(media.storagePath)
		if errors.Is(err, os.ErrNotExist) {
			http.NotFound(w, r)
			return
		}
		if err != nil {
			a.logger.Error("vehicle media file open failed", "error", err)
			respondProblem(w, http.StatusInternalServerError, failureCode, detail)
			return
		}
		defer func() { _ = file.Close() }()
		info, err := file.Stat()
		if err != nil || !info.Mode().IsRegular() {
			http.NotFound(w, r)
			return
		}
		content, modified = file, info.ModTime()
	}
	if err := serveVehicleMedia(w, r, content, media.name, mode, modified); err != nil {
		a.logger.Error("vehicle media file read failed", "error", err)
		respondProblem(w, http.StatusInternalServerError, failureCode, detail)
	}
}

func serveVehicleMedia(
	w http.ResponseWriter, r *http.Request, content io.ReadSeeker, name string,
	mode vehicleMediaDisposition, modified time.Time,
) error {
	// Classify and serve the same stream. A restore can supply arbitrary MIME metadata.
	var prefix [512]byte
	n, err := io.ReadFull(content, prefix[:])
	if err != nil && !errors.Is(err, io.EOF) && !errors.Is(err, io.ErrUnexpectedEOF) {
		return err
	}
	if _, err := content.Seek(0, io.SeekStart); err != nil {
		return err
	}

	mediaType, disposition := vehicleMediaHeaders(http.DetectContentType(prefix[:n]), name, mode)
	w.Header().Set("X-Content-Type-Options", "nosniff")
	w.Header().Set("Content-Type", mediaType)
	w.Header().Set("Content-Disposition", mime.FormatMediaType(disposition, map[string]string{
		"filename": cleanOriginalFileName(name),
	}))
	if mediaType == "text/html; charset=utf-8" {
		w.Header().Set("Content-Security-Policy", "sandbox; default-src 'none'; img-src data: blob:; style-src 'unsafe-inline'; frame-ancestors 'self'")
	}
	http.ServeContent(w, r, name, modified, content)
	return nil
}

func vehicleMediaHeaders(detected, name string, mode vehicleMediaDisposition) (mediaType, disposition string) {
	const binary = "application/octet-stream"
	disposition = "inline"
	if mode == mediaDownload {
		disposition = "attachment"
	}
	if isAllowedImageMime(detected) {
		return detected, disposition
	}
	if mode == mediaImagePreview {
		return binary, "attachment"
	}
	switch detected {
	case "application/pdf":
		return detected, disposition
	case "text/plain; charset=utf-8", "text/xml; charset=utf-8":
		return "text/plain; charset=utf-8", disposition
	case "text/html; charset=utf-8":
		ext := strings.ToLower(path.Ext(name))
		if mode == mediaAttachmentPreview && (ext == ".html" || ext == ".htm") {
			return detected, disposition
		}
	}
	return binary, "attachment"
}
