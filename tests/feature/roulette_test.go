package feature_test

import (
	"net/url"
	"strconv"
	"strings"
	"testing"
	"time"

	"go.laravel.com/model"

	"app/models"
)

func TestRouletteAsksFirstThenRemembersTheChoice(t *testing.T) {
	c := newCatalogue(t)
	client := c.client.WithoutRedirects()

	client.ActingAs(&c.user).Get("/roulette/spin").AssertRedirect("/roulette")

	client.ActingAs(&c.user).Post("/roulette", url.Values{"show": {"videos"}, "length": {"short"}, "shape": {"vertical"}}).
		AssertRedirect("/roulette/spin")
	c.get("/roulette").AssertProp("choice.length", "short").AssertProp("choice.shape", "vertical")

	spin := client.ActingAs(&c.user).Get("/roulette/spin").AssertFound()
	reel, err := url.Parse(spin.Header.Get("Location"))
	if err != nil || reel.Path != "/reel" {
		t.Fatalf("spin went to %q", spin.Header.Get("Location"))
	}
	query := reel.Query()
	if query.Get("sort") != "random" || query.Get("seed") == "" || query.Get("length") != "short" || query.Get("shape") != "vertical" {
		t.Fatalf("reel query = %v", query)
	}
}

func TestLongFormRouletteServesASingleVideo(t *testing.T) {
	c := newCatalogue(t)
	processed := time.Now()
	short := models.MediaItem{LibraryID: c.library.ID, Path: "short.mp4", Kind: models.MediaVideo, Size: 1, ModifiedAt: processed, ProcessedAt: &processed, DurationMs: new(int64(45000))}
	if err := model.Create(c.client.Context(), &short); err != nil {
		t.Fatal(err)
	}

	client := c.client.WithoutRedirects()
	client.ActingAs(&c.user).Post("/roulette", url.Values{"show": {"videos"}, "length": {"long"}}).AssertFound()
	spin := client.ActingAs(&c.user).Get("/roulette/spin").AssertFound()
	if !strings.HasPrefix(spin.Header.Get("Location"), "/media/"+strconv.FormatInt(c.clip.ID, 10)+"?") {
		t.Fatalf("long form spin went to %q", spin.Header.Get("Location"))
	}

	c.get("/library?length=short").AssertProp("items.data.0.id", short.ID).AssertPropMissing("items.data.1")
	c.get("/library?length=long").AssertProp("items.data.0.id", c.clip.ID).AssertPropMissing("items.data.1")
}
