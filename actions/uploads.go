package actions

import (
	"context"
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"
	"time"
	"unicode"

	"go.laravel.com/web"

	"app/models"
)

var ErrUnsupportedUpload = errors.New("only photos and videos can be uploaded")

// SaveUpload copies an uploaded photo or video into the library's Uploads/<year-month> folder,
// never replacing an existing file, and records it so it can be processed right away.
func SaveUpload(ctx context.Context, library *models.Library, upload *web.Upload, now time.Time) (int64, error) {
	destination, path, err := reserveUpload(library, upload.Name, "."+upload.Extension(), now)
	if err != nil {
		return 0, err
	}

	if err := copyUpload(destination, upload); err != nil {
		os.Remove(path)
		return 0, err
	}

	return recordUpload(ctx, library, path)
}

// reserveUpload claims a new, empty file for an upload in the library's Uploads/<year-month> folder.
func reserveUpload(library *models.Library, name, extension string, now time.Time) (*os.File, string, error) {
	if _, ok := mediaKinds[extension]; !ok {
		return nil, "", ErrUnsupportedUpload
	}

	folder := filepath.Join(library.Path, "Uploads", now.Format("2006-01"))
	if err := os.MkdirAll(folder, 0o775); err != nil {
		return nil, "", fmt.Errorf("create upload folder: %w", err)
	}

	return createUnique(folder, uploadBaseName(name, now), extension)
}

func recordUpload(ctx context.Context, library *models.Library, path string) (int64, error) {
	info, err := os.Stat(path)
	if err != nil {
		return 0, err
	}
	relative, err := filepath.Rel(library.Path, path)
	if err != nil {
		return 0, err
	}

	id, _, err := recordFile(ctx, library, nil, relative, mediaKinds[filepath.Ext(path)], info)

	return id, err
}

func copyUpload(destination *os.File, upload *web.Upload) error {
	defer destination.Close()

	source, err := upload.Open()
	if err != nil {
		return err
	}
	defer source.Close()

	if _, err := io.Copy(destination, source); err != nil {
		return fmt.Errorf("save upload: %w", err)
	}

	return destination.Close()
}

// uploadBaseName keeps a readable name from the one the browser sent, dropping anything that
// could act as a path or hide the file.
func uploadBaseName(name string, now time.Time) string {
	base := strings.TrimSuffix(filepath.Base(name), filepath.Ext(name))
	base = strings.Map(func(r rune) rune {
		if r == '/' || r == '\\' || unicode.IsControl(r) {
			return -1
		}
		return r
	}, base)
	base = strings.TrimLeft(strings.TrimSpace(base), ".")
	if base == "" {
		return "Upload " + now.Format("2006-01-02 150405")
	}
	if len(base) > 120 {
		base = base[:120]
	}

	return base
}

func createUnique(folder, base, extension string) (*os.File, string, error) {
	for attempt := 0; attempt < 1000; attempt++ {
		name := base + extension
		if attempt > 0 {
			name = fmt.Sprintf("%s (%d)%s", base, attempt, extension)
		}

		path := filepath.Join(folder, name)
		file, err := os.OpenFile(path, os.O_WRONLY|os.O_CREATE|os.O_EXCL, 0o664)
		if err == nil {
			return file, path, nil
		}
		if !os.IsExist(err) {
			return nil, "", fmt.Errorf("create %s: %w", path, err)
		}
	}

	return nil, "", fmt.Errorf("too many files named %s in %s", base, folder)
}
