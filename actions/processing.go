package actions

import (
	"context"
	"encoding/binary"
	"encoding/json"
	"fmt"
	"io"
	"math"
	"os"
	"path/filepath"
	"strconv"

	"go.laravel.com/config"
	"go.laravel.com/date"
	"go.laravel.com/model"
	"go.laravel.com/process"

	"app/models"
	"app/services"
)

const thumbnailWidth = 480

// ProcessMediaItem reads a file's dimensions and length, fingerprints it for duplicate
// detection, and renders its thumbnail. The item's library must be loaded.
func ProcessMediaItem(ctx context.Context, item *models.MediaItem) error {
	source := MediaFilePath(item)

	probe, err := probeFile(ctx, source)
	if err != nil {
		return fmt.Errorf("probe %s: %w", item.Path, err)
	}
	item.Width, item.Height = probe.width, probe.height
	item.Rotation = &probe.rotation
	if item.Kind == models.MediaVideo {
		item.DurationMs = probe.durationMs
	}

	hash, err := oshash(source)
	if err != nil {
		return fmt.Errorf("hash %s: %w", item.Path, err)
	}
	item.Oshash = &hash

	thumbnail := filepath.Join(thumbnailDir(item.ID), strconv.FormatInt(item.ID, 10)+".webp")
	if err := renderThumbnail(ctx, item, source, CachePath(ctx, thumbnail)); err != nil {
		return fmt.Errorf("thumbnail %s: %w", item.Path, err)
	}
	item.ThumbnailPath = &thumbnail

	phash, err := differenceHash(ctx, CachePath(ctx, thumbnail))
	if err != nil {
		return fmt.Errorf("perceptual hash %s: %w", item.Path, err)
	}
	item.Phash = &phash

	now := date.Now(ctx)
	item.ProcessedAt = &now
	item.FailedAt = nil

	return model.Save(ctx, item)
}

// MediaFilePath is the absolute path of an item's original file, wherever it sits now.
func MediaFilePath(item *models.MediaItem) string {
	if item.TrashedAt != nil {
		return trashFilePath(item)
	}

	return filepath.Join(item.Library.Path, item.Path)
}

// CachePath resolves a path inside the generated-media cache.
func CachePath(ctx context.Context, path string) string {
	root := services.From(ctx).Media.CachePath
	if !filepath.IsAbs(root) {
		root = filepath.Join(config.From(ctx).App.BasePath, root)
	}

	return filepath.Join(root, path)
}

func thumbnailDir(id int64) string {
	return filepath.Join("thumbnails", strconv.FormatInt(id/1000, 10))
}

type probeResult struct {
	width, height *int
	durationMs    *int64
	// rotation is how far players turn the picture. Phones usually record sideways and set it,
	// so a vertical clip reports landscape dimensions until they're swapped.
	rotation int
}

func probeFile(ctx context.Context, path string) (probeResult, error) {
	var result probeResult

	out, err := process.Run(ctx, services.From(ctx).Media.FFprobe,
		"-v", "error", "-print_format", "json", "-show_format", "-show_streams", path)
	if err != nil {
		return result, err
	}
	if err := out.EnsureSuccessful(); err != nil {
		return result, err
	}

	var parsed struct {
		Streams []struct {
			CodecType    string `json:"codec_type"`
			Width        int    `json:"width"`
			Height       int    `json:"height"`
			SideDataList []struct {
				Rotation float64 `json:"rotation"`
			} `json:"side_data_list"`
			Tags struct {
				Rotate string `json:"rotate"`
			} `json:"tags"`
		} `json:"streams"`
		Format struct {
			Duration string `json:"duration"`
		} `json:"format"`
	}
	if err := json.Unmarshal([]byte(out.Output), &parsed); err != nil {
		return result, err
	}

	for _, stream := range parsed.Streams {
		if stream.CodecType == "video" && stream.Width > 0 {
			degrees, _ := strconv.ParseFloat(stream.Tags.Rotate, 64)
			for _, data := range stream.SideDataList {
				if data.Rotation != 0 {
					degrees = data.Rotation
				}
			}
			result.rotation = ((int(math.Round(degrees)) % 360) + 360) % 360
			if result.rotation == 90 || result.rotation == 270 {
				result.width, result.height = new(stream.Height), new(stream.Width)
			} else {
				result.width, result.height = new(stream.Width), new(stream.Height)
			}
			break
		}
	}
	if seconds, err := strconv.ParseFloat(parsed.Format.Duration, 64); err == nil && seconds > 0 {
		result.durationMs = new(int64(math.Round(seconds * 1000)))
	}

	return result, nil
}

func renderThumbnail(ctx context.Context, item *models.MediaItem, source, target string) error {
	if err := os.MkdirAll(filepath.Dir(target), 0o755); err != nil {
		return err
	}

	args := []string{"-v", "error", "-y"}
	if item.Kind == models.MediaVideo && item.DurationMs != nil && *item.DurationMs > 2000 {
		args = append(args, "-ss", strconv.FormatFloat(float64(*item.DurationMs)/10000, 'f', 2, 64))
	}
	args = append(args,
		"-i", source,
		"-frames:v", "1",
		"-vf", fmt.Sprintf("scale='min(%d,iw)':-2", thumbnailWidth),
		"-c:v", "libwebp", "-quality", "80",
		target,
	)

	out, err := process.Run(ctx, services.From(ctx).Media.FFmpeg, args...)
	if err != nil {
		return err
	}

	return out.EnsureSuccessful()
}

// differenceHash computes a 64-bit dHash from a 9×8 greyscale copy of the thumbnail.
func differenceHash(ctx context.Context, thumbnail string) (int64, error) {
	out, err := process.Run(ctx, services.From(ctx).Media.FFmpeg,
		"-v", "error", "-i", thumbnail, "-vf", "scale=9:8:flags=area,format=gray", "-f", "rawvideo", "pipe:1")
	if err != nil {
		return 0, err
	}
	if err := out.EnsureSuccessful(); err != nil {
		return 0, err
	}

	pixels := []byte(out.Output)
	if len(pixels) != 72 {
		return 0, fmt.Errorf("expected 72 pixels, got %d", len(pixels))
	}

	var hash uint64
	for row := range 8 {
		for col := range 8 {
			hash <<= 1
			if pixels[row*9+col] > pixels[row*9+col+1] {
				hash |= 1
			}
		}
	}

	return int64(hash), nil
}

// oshash matches the OpenSubtitles hash Stash uses, so files can be matched to a Stash library.
func oshash(path string) (string, error) {
	const chunk = 64 * 1024

	file, err := os.Open(path)
	if err != nil {
		return "", err
	}
	defer file.Close()

	info, err := file.Stat()
	if err != nil {
		return "", err
	}
	size := info.Size()

	sum := uint64(size)
	read := func(offset int64) error {
		buf := make([]byte, chunk)
		n, err := file.ReadAt(buf, offset)
		if err != nil && err != io.EOF {
			return err
		}
		for i := 0; i+8 <= n; i += 8 {
			sum += binary.LittleEndian.Uint64(buf[i : i+8])
		}
		return nil
	}

	if err := read(0); err != nil {
		return "", err
	}
	if err := read(max(size-chunk, 0)); err != nil {
		return "", err
	}

	return fmt.Sprintf("%016x", sum), nil
}

// CorrectOrientation re-reads the dimensions of files processed before rotation was understood,
// a batch at a time, and reports how many it checked.
func CorrectOrientation(ctx context.Context, batch int) (int, error) {
	items, err := model.Query[models.MediaItem]().With("library").
		WhereNull("rotation").WhereNotNull("processed_at").WhereNull("missing_at").WhereNull("trashed_at").
		OrderBy("id").Limit(batch).Get(ctx)
	if err != nil {
		return 0, err
	}

	for i := range items {
		item := &items[i]
		rotation := 0
		if probe, err := probeFile(ctx, MediaFilePath(item)); err == nil {
			rotation = probe.rotation
			if probe.width != nil {
				item.Width, item.Height = probe.width, probe.height
			}
		}
		item.Rotation = &rotation
		if err := model.Save(ctx, item); err != nil {
			return i, err
		}
	}

	return len(items), nil
}
