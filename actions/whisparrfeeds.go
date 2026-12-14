package actions

import (
	"context"
	"errors"
	"fmt"
	"strings"

	"app/models"
)

const (
	tagListImplementation = "StashDBTagsImport"
	// feedPrefix marks the import lists Velvet made, so it lists and removes only its own.
	feedPrefix = "Velvet · "
	feedLimit  = 50
)

var ErrWhisparrNoTagList = errors.New("this Whisparr has no StashDB Tags list")

// TagFeed is a Whisparr import list that adds new StashDB scenes carrying one tag.
type TagFeed struct {
	ID   int    `json:"id"`
	Name string `json:"name"`
}

type importList struct {
	ID             int    `json:"id"`
	Name           string `json:"name"`
	Implementation string `json:"implementation"`
}

// TagFeeds lists the tag feeds Velvet set up in Whisparr.
func TagFeeds(ctx context.Context, settings models.WhisparrSettings) ([]TagFeed, error) {
	lists, err := whisparr(settings).GetJSON[[]importList](ctx, "/importlist")
	if err != nil {
		return nil, err
	}
	feeds := []TagFeed{}
	for _, list := range lists {
		if name, ok := strings.CutPrefix(list.Name, feedPrefix); ok && list.Implementation == tagListImplementation {
			feeds = append(feeds, TagFeed{ID: list.ID, Name: name})
		}
	}

	return feeds, nil
}

// FollowTag adds a Whisparr import list that grabs new StashDB scenes with the tag, newest
// first, into the folder Velvet shares with Whisparr. Whisparr refreshes it hourly.
func FollowTag(ctx context.Context, settings models.WhisparrSettings, tagID, tagName string) error {
	if settings.RootFolder == "" || settings.QualityProfileID == nil {
		return ErrWhisparrIncomplete
	}
	if settings.StashDBKey == nil || settings.StashDBKey.Value == "" {
		return ErrNoStashDBKey
	}

	client := whisparr(settings)
	schemas, err := client.GetJSON[[]map[string]any](ctx, "/importlist/schema")
	if err != nil {
		return err
	}
	var list map[string]any
	for _, schema := range schemas {
		if schema["implementation"] == tagListImplementation {
			list = schema
		}
	}
	if list == nil {
		return ErrWhisparrNoTagList
	}

	fields, _ := list["fields"].([]any)
	for _, raw := range fields {
		field, ok := raw.(map[string]any)
		if !ok {
			continue
		}
		switch field["name"] {
		case "apiKey":
			field["value"] = settings.StashDBKey.Value
		case "tags":
			field["value"] = tagID
		case "limit":
			field["value"] = feedLimit
		}
	}
	list["name"] = feedPrefix + tagName
	list["enabled"] = true
	list["enableAuto"] = true
	list["monitor"] = "movieOnly"
	list["searchOnAdd"] = true
	list["rootFolderPath"] = settings.RootFolder
	list["qualityProfileId"] = *settings.QualityProfileID
	delete(list, "presets")

	_, err = client.JSON(list).Post(ctx, "/importlist")

	return err
}

// UnfollowTag removes one of Velvet's tag feeds. Scenes it already added stay in Whisparr.
func UnfollowTag(ctx context.Context, settings models.WhisparrSettings, id int) error {
	feeds, err := TagFeeds(ctx, settings)
	if err != nil {
		return err
	}
	for _, feed := range feeds {
		if feed.ID == id {
			_, err := whisparr(settings).Delete(ctx, fmt.Sprintf("/importlist/%d", id))
			return err
		}
	}

	return ErrWhisparrNotFound
}
