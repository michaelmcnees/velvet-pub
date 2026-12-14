package feature_test

import (
	"encoding/json"
	"fmt"
	"net/url"
	"strings"
	"testing"

	"go.laravel.com/laraveltest"
	"go.laravel.com/model"
	"go.laravel.com/process"
	"go.laravel.com/processtest"
	"go.laravel.com/queuetest"

	"app/actions"
	"app/jobs"
	"app/models"
)

func TestDetectionsMapToAnExplicitnessLevel(t *testing.T) {
	cases := []struct {
		classes []string
		want    string
	}{
		{nil, models.Clothed},
		{[]string{"FACE_FEMALE", "FEET_EXPOSED"}, models.Clothed},
		{[]string{"FEMALE_BREAST_COVERED"}, models.Suggestive},
		{[]string{"FEMALE_BREAST_EXPOSED", "BELLY_EXPOSED"}, models.Nude},
		{[]string{"BUTTOCKS_EXPOSED"}, models.Nude},
		{[]string{"FEMALE_BREAST_EXPOSED", "FEMALE_GENITALIA_EXPOSED"}, models.Explicit},
	}
	for _, c := range cases {
		var detections []actions.Detection
		for _, class := range c.classes {
			detections = append(detections, actions.Detection{Class: class, Score: 0.9})
		}
		if got := actions.LevelOf(detections); got != c.want {
			t.Errorf("LevelOf(%v) = %s, want %s", c.classes, got, c.want)
		}
	}

	if got := actions.LevelOf([]actions.Detection{{Class: "FEMALE_GENITALIA_EXPOSED", Score: 0.2}}); got != models.Clothed {
		t.Errorf("a faint detection counted: %s", got)
	}
}

// fakeClassifier answers the classifier command with an exposed breast for any path containing
// "beach" and a face for everything else.
func fakeClassifier(client *laraveltest.Client) *processtest.Fake {
	return processtest.New(client).Respond("classify*", processtest.AnswerFunc(func(cmd *process.Command) processtest.Answer {
		found := map[string][]actions.Detection{}
		for _, path := range strings.Fields(cmd.Input) {
			class := "FACE_FEMALE"
			if strings.Contains(path, "beach") {
				class = "FEMALE_BREAST_EXPOSED"
			}
			found[path] = []actions.Detection{{Class: class, Score: 0.8}}
		}
		out, _ := json.Marshal(found)
		return processtest.Result{Output: string(out)}
	}))
}

func withClassifier() laraveltest.Option {
	return laraveltest.Env(map[string]string{"CLASSIFIER_COMMAND": "classify --json"})
}

func TestClassifyingSetsLevelsAndLeavesHandPickedOnesAlone(t *testing.T) {
	c := newCatalogue(t, withClassifier())
	processes := fakeClassifier(c.client)
	ctx := c.client.Context()

	if err := model.Update(ctx, &c.studio, map[string]any{"explicitness": models.Explicit, "explicitness_manual": true}); err != nil {
		t.Fatal(err)
	}

	if err := actions.ClassifyItems(ctx, []int64{c.beach.ID, c.studio.ID, c.clip.ID}); err != nil {
		t.Fatal(err)
	}

	processes.AssertRan("classify --json")
	c.client.AssertDatabaseHas("media_items", map[string]any{"id": c.beach.ID, "explicitness": models.Nude})
	c.client.AssertDatabaseHas("media_items", map[string]any{"id": c.studio.ID, "explicitness": models.Explicit, "explicitness_manual": true})

	c.get("/library?heat=nude").AssertProp("items.data.0.id", c.beach.ID).AssertPropMissing("items.data.1")
	c.get("/library?heat=bare").AssertPropMissing("items.data.2")
	c.get("/library?heat=covered").AssertPropMissing("items.data.0")
	c.get("/library?heat=explicit").AssertProp("items.data.0.id", c.studio.ID).AssertPropMissing("items.data.1")
}

func TestHeatCanBeSetByHandAndHandedBack(t *testing.T) {
	c := newCatalogue(t, withClassifier())
	ids := url.Values{"media_item_ids[]": {fmt.Sprint(c.beach.ID), fmt.Sprint(c.clip.ID)}}

	form := url.Values{"explicitness": {models.Suggestive}}
	for k, v := range ids {
		form[k] = v
	}
	c.client.From("/").ActingAs(&c.user).Put("/media/batch", form).AssertRedirectBackWithoutErrors()
	c.client.AssertDatabaseHas("media_items", map[string]any{"id": c.clip.ID, "explicitness": models.Suggestive, "explicitness_manual": true})

	fakeClassifier(c.client)
	if err := actions.ClassifyItems(c.client.Context(), []int64{c.beach.ID}); err != nil {
		t.Fatal(err)
	}
	c.client.AssertDatabaseHas("media_items", map[string]any{"id": c.beach.ID, "explicitness": models.Suggestive})

	form.Set("explicitness", "auto")
	c.client.From("/").ActingAs(&c.user).Put("/media/batch", form).AssertRedirectBackWithoutErrors()
	c.client.AssertDatabaseHas("media_items", map[string]any{"id": c.beach.ID, "explicitness": nil, "explicitness_manual": false})

	form.Set("explicitness", "spicy")
	c.client.From("/").ActingAs(&c.user).Put("/media/batch", form).AssertInvalid("explicitness")
}

func TestBackfillWaitsForAClassifier(t *testing.T) {
	c := newCatalogue(t)
	queued := queuetest.New(c.client)
	if err := (jobs.ClassifyNewMedia{}).Handle(c.client.Context()); err != nil {
		t.Fatal(err)
	}
	queued.AssertPushedTimes[jobs.ClassifyMedia](0)
}

func TestBackfillQueuesUnscoredItemsInBatches(t *testing.T) {
	c := newCatalogue(t, withClassifier())
	queued := queuetest.New(c.client)
	if err := (jobs.ClassifyNewMedia{}).Handle(c.client.Context()); err != nil {
		t.Fatal(err)
	}
	// Three processed items fit in one batch; the unprocessed one waits.
	queued.AssertPushed(func(job queuetest.Job[jobs.ClassifyMedia]) bool { return len(job.Job.IDs) == 3 })
}

func TestRouletteRemembersHeat(t *testing.T) {
	c := newCatalogue(t)
	client := c.client.WithoutRedirects()

	client.ActingAs(&c.user).Post("/roulette", url.Values{"heat": {"bare"}}).AssertRedirect("/roulette/spin")
	c.get("/roulette").AssertProp("choice.heat", "bare")

	spin := client.ActingAs(&c.user).Get("/roulette/spin").AssertFound()
	if !strings.Contains(spin.Header.Get("Location"), "heat=bare") {
		t.Fatalf("spin went to %q", spin.Header.Get("Location"))
	}

	client.ActingAs(&c.user).Post("/roulette", url.Values{"heat": {"scorching"}}).AssertInvalid("heat")
}
