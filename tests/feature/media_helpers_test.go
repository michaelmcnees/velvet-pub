package feature_test

import (
	"image"
	"image/color"
	"image/jpeg"
	"os"
	"os/exec"
	"path/filepath"
	"testing"

	"go.laravel.com/laraveltest"
	"go.laravel.com/model"

	"app/models"
	"app/tests"
)

// newMediaClient builds a client whose media root and thumbnail cache are temporary folders.
func newMediaClient(t *testing.T, with ...laraveltest.Option) (*laraveltest.Client, string) {
	t.Helper()
	root := t.TempDir()

	client := tests.New(t, append([]laraveltest.Option{laraveltest.Env(map[string]string{
		"MEDIA_ROOT":       root,
		"MEDIA_CACHE_PATH": t.TempDir(),
	})}, with...)...)

	return client, root
}

func writePhoto(t *testing.T, path string, shade uint8) {
	t.Helper()
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		t.Fatal(err)
	}

	img := image.NewRGBA(image.Rect(0, 0, 64, 48))
	for x := range 64 {
		for y := range 48 {
			img.Set(x, y, color.RGBA{R: shade, G: uint8(x * 4), B: uint8(y * 5), A: 255})
		}
	}

	file, err := os.Create(path)
	if err != nil {
		t.Fatal(err)
	}
	defer file.Close()
	if err := jpeg.Encode(file, img, nil); err != nil {
		t.Fatal(err)
	}
}

func writeVideo(t *testing.T, path string) {
	t.Helper()
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		t.Fatal(err)
	}

	out, err := exec.Command("ffmpeg", "-v", "error", "-y", "-f", "lavfi", "-i", "testsrc=duration=3:size=160x120:rate=10",
		"-pix_fmt", "yuv420p", path).CombinedOutput()
	if err != nil {
		t.Fatalf("ffmpeg: %v\n%s", err, out)
	}
}

func createLibrary(t *testing.T, client *laraveltest.Client, root string, kind models.LibraryKind) models.Library {
	t.Helper()
	path := filepath.Join(root, string(kind))
	if err := os.MkdirAll(path, 0o755); err != nil {
		t.Fatal(err)
	}

	library := models.Library{Name: "My " + string(kind), Path: path, Kind: kind}
	if err := model.Create(client.Context(), &library); err != nil {
		t.Fatal(err)
	}

	return library
}
