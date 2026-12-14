package actions

import (
	"context"
	"fmt"
	"image"
	"image/draw"
	"image/png"
	"os"
	"path/filepath"
	"strconv"

	"github.com/corona10/goimagehash"
	"go.laravel.com/process"

	"app/models"
	"app/services"
)

const (
	spriteColumns = 5
	spriteRows    = 5
	spriteWidth   = 160
)

// VideoPhash is the perceptual hash Stash and StashDB give a video: 25 frames spread from 5% to
// 95% of its length, 160 pixels wide, tiled 5 by 5 and hashed together. Matching their recipe is
// what lets a re-encoded copy still find its StashDB scene.
func VideoPhash(ctx context.Context, item *models.MediaItem) (string, error) {
	if item.DurationMs == nil || *item.DurationMs <= 0 {
		return "", fmt.Errorf("phash %s: no duration", item.Path)
	}
	frames, err := os.MkdirTemp("", "velvet-phash-*")
	if err != nil {
		return "", err
	}
	defer os.RemoveAll(frames)

	duration := float64(*item.DurationMs) / 1000
	step := 0.9 * duration / float64(spriteColumns*spriteRows)
	var sprite *image.RGBA
	for i := range spriteColumns * spriteRows {
		frame := filepath.Join(frames, strconv.Itoa(i)+".png")
		at := strconv.FormatFloat(0.05*duration+float64(i)*step, 'f', 3, 64)
		out, err := process.Run(ctx, services.From(ctx).Media.FFmpeg,
			"-v", "error", "-y", "-ss", at, "-i", MediaFilePath(item), "-frames:v", "1",
			"-vf", "scale="+strconv.Itoa(spriteWidth)+":-2", "-c:v", "png", frame)
		if err != nil {
			return "", err
		}
		if !out.Successful() {
			return "", fmt.Errorf("phash frame %d of %s: %s", i, item.Path, out.ErrorOutput)
		}
		img, err := readPNG(frame)
		if err != nil {
			return "", err
		}
		height := img.Bounds().Dy()
		if sprite == nil {
			sprite = image.NewRGBA(image.Rect(0, 0, spriteWidth*spriteColumns, height*spriteRows))
		}
		at0 := image.Pt(spriteWidth*(i%spriteColumns), height*(i/spriteRows))
		draw.Draw(sprite, image.Rectangle{Min: at0, Max: at0.Add(img.Bounds().Size())}, img, img.Bounds().Min, draw.Src)
	}

	hash, err := goimagehash.PerceptionHash(sprite)
	if err != nil {
		return "", err
	}

	return fmt.Sprintf("%016x", hash.GetHash()), nil
}

func readPNG(path string) (image.Image, error) {
	file, err := os.Open(path)
	if err != nil {
		return nil, err
	}
	defer file.Close()

	return png.Decode(file)
}
