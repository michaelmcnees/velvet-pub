package services

import (
	"context"

	laravel "go.laravel.com"
	"go.laravel.com/config"
	"go.laravel.com/httpclient"
)

type Services struct {
	Media Media
	// Web fetches bookmarked pages and their preview images.
	Web *httpclient.Client
}

type Media struct {
	// Root is the only directory libraries may point into, usually the read-only media mount.
	Root string
	// CachePath holds generated thumbnails and previews.
	CachePath string
	FFmpeg    string
	FFprobe   string
	// Classifier is the command that scores images for nudity locally; empty turns scoring off.
	Classifier string
}

func New(env *config.Env, app *laravel.App) Services {
	return Services{
		Media: Media{
			Root:       env.String("MEDIA_ROOT", "/media"),
			CachePath:  env.String("MEDIA_CACHE_PATH", "storage/app/media-cache"),
			FFmpeg:     env.String("FFMPEG_PATH", "ffmpeg"),
			FFprobe:    env.String("FFPROBE_PATH", "ffprobe"),
			Classifier: env.String("CLASSIFIER_COMMAND", ""),
		},
		Web: publicWeb(),
	}
}

func From(ctx context.Context) *Services {
	return laravel.ServicesOf[*Services](ctx)
}
