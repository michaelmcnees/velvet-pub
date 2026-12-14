package mediabatch

import (
	"go.laravel.com/auth"
	"go.laravel.com/model"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/actions"
	"app/models"
)

type Changes struct {
	MediaItemIDs []int64                       `json:"media_item_ids"`
	AddTags      []string                      `json:"add_tags"`
	RemoveTags   []string                      `json:"remove_tags"`
	AddCreators  []string                      `json:"add_creators"`
	Studio       validation.Sometimes[*string] `json:"studio"`
	Rating       validation.Sometimes[int]     `json:"rating"`
	Explicitness validation.Sometimes[string]  `json:"explicitness"`
}

func (f *Changes) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.MediaItemIDs, rule.Required, rule.Max(1000), rule.Each(model.Exists[models.MediaItem]())),
		rule.Field(&f.AddTags, rule.Max(50), rule.Each(rule.Max(255))),
		rule.Field(&f.RemoveTags, rule.Max(50), rule.Each(rule.Max(255))),
		rule.Field(&f.AddCreators, rule.Max(50), rule.Each(rule.Max(255))),
		rule.Field(&f.Studio, rule.Max(255)),
		rule.Field(&f.Rating, rule.Between(0, 5)),
		rule.Field(&f.Explicitness, rule.In("auto", models.Clothed, models.Suggestive, models.Nude, models.Explicit)),
	)
}

func Update(r *web.Request) *web.Response {
	if err := auth.Authorize(r, models.EditMediaItems()); err != nil {
		return web.Fail(err)
	}

	form, err := r.Validate[Changes]()
	if err != nil {
		return web.Fail(err)
	}

	changes := actions.BatchChanges{AddTags: form.AddTags, RemoveTags: form.RemoveTags, AddCreators: form.AddCreators}
	if studio, ok := form.Studio.Get(); ok {
		if studio == nil {
			studio = new("")
		}
		changes.Studio = studio
	}
	if rating, ok := form.Rating.Get(); ok {
		changes.Rating = &rating
	}
	if level, ok := form.Explicitness.Get(); ok {
		changes.Explicitness = &level
	}

	if err := actions.ApplyBatch(r, form.MediaItemIDs, changes); err != nil {
		return web.Fail(err)
	}

	return web.Back()
}
