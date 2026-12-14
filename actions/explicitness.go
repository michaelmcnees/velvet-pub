package actions

import (
	"context"
	"encoding/json"
	"errors"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"time"

	"go.laravel.com/date"
	"go.laravel.com/db"
	"go.laravel.com/model"
	"go.laravel.com/process"

	"app/models"
	"app/services"
)

var ErrNoClassifier = errors.New("no classifier is configured")

type Detection struct {
	Class string  `json:"class"`
	Score float64 `json:"score"`
}

// How sure the detector must be before a body part counts. Below this it is mostly noise.
const detectionFloor = 0.45

// LevelOf turns what the detector found into one explicitness level. It sees bodies, not acts,
// so explicit means exposed genitals or anus rather than anything about what is happening.
func LevelOf(detections []Detection) string {
	level := models.Clothed
	raise := func(to string) {
		if models.ExplicitnessRank(to) > models.ExplicitnessRank(level) {
			level = to
		}
	}
	for _, d := range detections {
		if d.Score < detectionFloor {
			continue
		}
		switch d.Class {
		case "FEMALE_GENITALIA_EXPOSED", "MALE_GENITALIA_EXPOSED", "ANUS_EXPOSED":
			raise(models.Explicit)
		case "FEMALE_BREAST_EXPOSED", "BUTTOCKS_EXPOSED":
			raise(models.Nude)
		case "FEMALE_BREAST_COVERED", "FEMALE_GENITALIA_COVERED", "BUTTOCKS_COVERED", "ANUS_COVERED", "MALE_BREAST_EXPOSED":
			raise(models.Suggestive)
		}
	}

	return level
}

// Detect runs the local classifier over images and returns what it found in each.
func Detect(ctx context.Context, paths []string) (map[string][]Detection, error) {
	command := strings.Fields(services.From(ctx).Media.Classifier)
	if len(command) == 0 {
		return nil, ErrNoClassifier
	}
	out, err := process.Input(strings.Join(paths, "\n")).Timeout(30*time.Minute).Run(ctx, command[0], command[1:]...)
	if err != nil {
		return nil, err
	}
	if err := out.EnsureSuccessful(); err != nil {
		return nil, err
	}
	found := map[string][]Detection{}
	if err := json.Unmarshal([]byte(out.Output), &found); err != nil {
		return nil, err
	}

	return found, nil
}

// ClassifyItems scores photos from their thumbnails and videos from a few frames across their
// length, keeping the most explicit frame. Levels someone set by hand are left alone.
func ClassifyItems(ctx context.Context, ids []int64) error {
	items, err := model.Query[models.MediaItem]().With("library").WhereIn("id", ids).WhereEq("explicitness_manual", false).Get(ctx)
	if err != nil || len(items) == 0 {
		return err
	}
	frames, err := os.MkdirTemp("", "velvet-classify-*")
	if err != nil {
		return err
	}
	defer os.RemoveAll(frames)

	images := map[string]int64{}
	paths := []string{}
	for i := range items {
		for _, path := range imagesOf(ctx, &items[i], frames) {
			images[path] = items[i].ID
			paths = append(paths, path)
		}
	}

	found := map[string][]Detection{}
	if len(paths) > 0 {
		if found, err = Detect(ctx, paths); err != nil {
			return err
		}
	}

	levels := map[int64]string{}
	for path, id := range images {
		detections, ok := found[path]
		if !ok {
			continue
		}
		level := LevelOf(detections)
		if current, seen := levels[id]; !seen || models.ExplicitnessRank(level) > models.ExplicitnessRank(current) {
			levels[id] = level
		}
	}

	now := date.Now(ctx)
	for _, item := range items {
		values := db.Values{"classified_at": now}
		if level, ok := levels[item.ID]; ok {
			values["explicitness"] = level
		}
		if _, err := db.Table("media_items").WhereEq("id", item.ID).WhereEq("explicitness_manual", false).Update(ctx, values); err != nil {
			return err
		}
	}

	return nil
}

func imagesOf(ctx context.Context, item *models.MediaItem, frames string) []string {
	if item.Kind == models.MediaPhoto {
		if item.ThumbnailPath != nil {
			if path := CachePath(ctx, *item.ThumbnailPath); fileExists(path) {
				return []string{path}
			}
		}
		return []string{MediaFilePath(item)}
	}
	if item.DurationMs == nil || *item.DurationMs <= 0 {
		return nil
	}

	var paths []string
	for _, at := range []float64{0.2, 0.4, 0.6, 0.8} {
		frame := filepath.Join(frames, strconv.FormatInt(item.ID, 10)+"-"+strconv.Itoa(int(at*100))+".jpg")
		seconds := strconv.FormatFloat(float64(*item.DurationMs)*at/1000, 'f', 2, 64)
		out, err := process.Run(ctx, services.From(ctx).Media.FFmpeg,
			"-v", "error", "-y", "-ss", seconds, "-i", MediaFilePath(item), "-frames:v", "1", "-vf", "scale=640:-2", frame)
		if err == nil && out.Successful() && fileExists(frame) {
			paths = append(paths, frame)
		}
	}

	return paths
}

func fileExists(path string) bool {
	info, err := os.Stat(path)

	return err == nil && !info.IsDir()
}
