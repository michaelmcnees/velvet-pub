package actions

import (
	"context"
	"errors"
	"time"

	"go.laravel.com/httpclient"
)

// StashDBURL is StashDB's GraphQL endpoint, the same one Whisparr's StashDB lists call.
const StashDBURL = "https://stashdb.org/graphql"

var ErrNoStashDBKey = errors.New("no StashDB API key is saved")

// StashTag is a StashDB tag, such as the one that marks vertical scenes.
type StashTag struct {
	ID          string   `json:"id"`
	Name        string   `json:"name"`
	Description string   `json:"description"`
	Aliases     []string `json:"aliases"`
}

// SearchStashTags looks tags up by name or alias. Only the search term is sent.
func SearchStashTags(ctx context.Context, key, term string) ([]StashTag, error) {
	if key == "" {
		return nil, ErrNoStashDBKey
	}
	type answer struct {
		Data struct {
			QueryTags struct {
				Tags []StashTag `json:"tags"`
			} `json:"queryTags"`
		} `json:"data"`
		Errors []struct {
			Message string `json:"message"`
		} `json:"errors"`
	}
	query := map[string]any{
		"query":     `query($term: String!) { queryTags(input: {text: $term, per_page: 12}) { tags { id name description aliases } } }`,
		"variables": map[string]any{"term": term},
	}
	found, err := httpclient.Header("ApiKey", key).AcceptJSON().Timeout(15 * time.Second).EnsureSuccessful().
		JSON(query).PostJSON[answer](ctx, StashDBURL)
	if err != nil {
		return nil, err
	}
	if len(found.Errors) > 0 {
		return nil, errors.New(found.Errors[0].Message)
	}

	return found.Data.QueryTags.Tags, nil
}
