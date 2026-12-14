package whisparrwebhooks

import (
	"crypto/subtle"
	"errors"
	"net/http"

	"go.laravel.com/queue"
	"go.laravel.com/web"

	"app/actions"
	"app/jobs"
)

type file struct {
	Path         string `json:"path"`
	PreviousPath string `json:"previousPath"`
}

type payload struct {
	EventType string `json:"eventType"`
	Movie     struct {
		ID       int    `json:"id"`
		FilePath string `json:"filePath"`
	} `json:"movie"`
	MovieFile         *file  `json:"movieFile"`
	DeletedFiles      []file `json:"deletedFiles"`
	RenamedMovieFiles []file `json:"renamedMovieFiles"`
}

// Store takes Whisparr's Connect webhook. The secret in the address is the only credential, so
// it's compared in constant time; other events are acknowledged and ignored.
func Store(r *web.Request) *web.Response {
	settings, err := actions.LoadWhisparr(r)
	if errors.Is(err, actions.ErrWhisparrNotSet) {
		return web.Abort(http.StatusNotFound)
	}
	if err != nil {
		return web.Fail(err)
	}
	if subtle.ConstantTimeCompare([]byte(r.PathValue("secret")), []byte(settings.WebhookSecret)) != 1 {
		return web.Abort(http.StatusNotFound)
	}

	event, err := r.JSON[payload]()
	if err != nil {
		return web.Fail(err)
	}

	switch event.EventType {
	case "Download":
		path := event.Movie.FilePath
		if event.MovieFile != nil && event.MovieFile.Path != "" {
			path = event.MovieFile.Path
		}
		if path == "" {
			break
		}
		var replaced []string
		for _, old := range event.DeletedFiles {
			replaced = append(replaced, old.Path)
		}
		if _, err := queue.Dispatch(r, jobs.ImportWhisparrDownload{Path: path, SceneID: event.Movie.ID, Replaced: replaced}); err != nil {
			return web.Fail(err)
		}
	case "Rename":
		moves := map[string]string{}
		for _, renamed := range event.RenamedMovieFiles {
			if renamed.PreviousPath != "" && renamed.Path != "" {
				moves[renamed.PreviousPath] = renamed.Path
			}
		}
		if len(moves) > 0 {
			if _, err := queue.Dispatch(r, jobs.RenameWhisparrFiles{Moves: moves}); err != nil {
				return web.Fail(err)
			}
		}
	}

	return web.NoContent()
}
