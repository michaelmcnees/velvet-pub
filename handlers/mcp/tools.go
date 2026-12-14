package mcp

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"slices"

	"app/actions"
)

type tool struct {
	Name        string
	Description string
	Schema      map[string]any
	Run         func(ctx context.Context, arguments json.RawMessage) (any, error)
}

// typed decodes a tool's arguments into its own struct before running it.
func typed[T any](run func(ctx context.Context, args T) (any, error)) func(context.Context, json.RawMessage) (any, error) {
	return func(ctx context.Context, raw json.RawMessage) (any, error) {
		var args T
		if err := json.Unmarshal(raw, &args); err != nil {
			return nil, err
		}

		return run(ctx, args)
	}
}

func object(required []string, properties map[string]any) map[string]any {
	schema := map[string]any{"type": "object", "properties": properties, "additionalProperties": false}
	if len(required) > 0 {
		schema["required"] = required
	}

	return schema
}

func text(description string) map[string]any {
	return map[string]any{"type": "string", "description": description}
}

func integer(description string) map[string]any {
	return map[string]any{"type": "integer", "description": description}
}

func names(description string) map[string]any {
	return map[string]any{"type": "array", "items": map[string]any{"type": "string"}, "description": description}
}

func ids(description string) map[string]any {
	return map[string]any{"type": "array", "items": map[string]any{"type": "integer"}, "maxItems": 1000, "description": description}
}

func toolNamed(name string) (tool, bool) {
	for _, t := range tools {
		if t.Name == name {
			return t, true
		}
	}

	return tool{}, false
}

var tools = []tool{
	{
		Name:        "list_libraries",
		Description: "List the libraries Claude may organize, with how many files each has and how many still lack a creator or tags.",
		Schema:      object(nil, map[string]any{}),
		Run: typed(func(ctx context.Context, _ struct{}) (any, error) {
			return actions.OrganizeLibraries(ctx)
		}),
	},
	{
		Name:        "list_folders",
		Description: "List the folders directly inside a folder of a library, with file counts (at any depth) and the creators those files are already filed under. Also says how many files sit loose in the folder itself.",
		Schema: object([]string{"library_id"}, map[string]any{
			"library_id": integer("Library id from list_libraries."),
			"folder":     text("Folder inside the library, such as \"Ana Rose\". Leave out for the top level."),
		}),
		Run: typed(func(ctx context.Context, args struct {
			LibraryID int64  `json:"library_id"`
			Folder    string `json:"folder"`
		}) (any, error) {
			folders, loose, err := actions.ListFolders(ctx, args.LibraryID, args.Folder)
			return map[string]any{"folders": folders, "loose_files": loose}, err
		}),
	},
	{
		Name:        "find_files",
		Description: "Find files to organize, with their path, creators, tags, studio, rating and size. Combine filters freely; results are ordered by path.",
		Schema: object(nil, map[string]any{
			"library_id":      integer("Only this library."),
			"folder":          text("Only files somewhere inside this folder."),
			"search":          text("Words in the path or title."),
			"creator":         text("Only files filed under this creator."),
			"tag":             text("Only files with this tag."),
			"without_creator": map[string]any{"type": "boolean", "description": "Only files with no creator yet."},
			"without_tags":    map[string]any{"type": "boolean", "description": "Only files with no tags yet."},
			"ids":             ids("Only these files."),
			"limit":           integer("At most this many, up to 200. Defaults to 50."),
			"offset":          integer("Skip this many, for paging."),
		}),
		Run: typed(func(ctx context.Context, args struct {
			LibraryID      int64   `json:"library_id"`
			Folder         string  `json:"folder"`
			Search         string  `json:"search"`
			Creator        string  `json:"creator"`
			Tag            string  `json:"tag"`
			WithoutCreator bool    `json:"without_creator"`
			WithoutTags    bool    `json:"without_tags"`
			IDs            []int64 `json:"ids"`
			Limit          int     `json:"limit"`
			Offset         int     `json:"offset"`
		}) (any, error) {
			if args.Limit == 0 {
				args.Limit = 50
			}
			files, total, err := actions.FindForOrganizing(ctx, actions.OrganizeQuery{
				Library: args.LibraryID, Folder: args.Folder, Search: args.Search, Creator: args.Creator, Tag: args.Tag,
				NoCreator: args.WithoutCreator, NoTags: args.WithoutTags, IDs: args.IDs, Limit: args.Limit, Offset: args.Offset,
			})
			return map[string]any{"total": total, "files": files}, err
		}),
	},
	{
		Name:        "list_names",
		Description: "List creators, tags or studios with how many files use each, most used first. Creators include their aliases. Useful for spotting near-duplicate names to merge.",
		Schema: object([]string{"kind"}, map[string]any{
			"kind":   map[string]any{"type": "string", "enum": []string{"creators", "tags", "studios"}},
			"search": text("Only names (or creator aliases) containing this."),
			"limit":  integer("At most this many, up to 500. Defaults to 100."),
		}),
		Run: typed(func(ctx context.Context, args struct {
			Kind   string `json:"kind"`
			Search string `json:"search"`
			Limit  int    `json:"limit"`
		}) (any, error) {
			if args.Limit == 0 {
				args.Limit = 100
			}
			return actions.OrganizeNames(ctx, args.Kind, args.Search, args.Limit)
		}),
	},
	{
		Name:        "update_files",
		Description: "Change details on many files at once: add or remove tags and creators, set the studio or a 1-5 star rating. Names are matched without regard to case and created when new.",
		Schema: object([]string{"ids"}, map[string]any{
			"ids":             ids("Files to change."),
			"add_tags":        names("Tags to add."),
			"remove_tags":     names("Tags to remove."),
			"add_creators":    names("Creators to add."),
			"remove_creators": names("Creators to remove."),
			"studio":          text("Studio to set. An empty string clears it."),
			"rating":          integer("Stars from 1 to 5, or 0 to clear."),
		}),
		Run: typed(func(ctx context.Context, args struct {
			IDs            []int64  `json:"ids"`
			AddTags        []string `json:"add_tags"`
			RemoveTags     []string `json:"remove_tags"`
			AddCreators    []string `json:"add_creators"`
			RemoveCreators []string `json:"remove_creators"`
			Studio         *string  `json:"studio"`
			Rating         *int     `json:"rating"`
		}) (any, error) {
			if args.Rating != nil && (*args.Rating < 0 || *args.Rating > 5) {
				return nil, errors.New("rating must be 0 to 5")
			}
			allowed, err := actions.GeneralItemIDs(ctx, args.IDs)
			if err != nil || len(allowed) == 0 {
				return map[string]any{"changed": 0}, err
			}
			if err := actions.RemoveCreators(ctx, allowed, args.RemoveCreators); err != nil {
				return nil, err
			}
			err = actions.ApplyBatch(ctx, allowed, actions.BatchChanges{
				AddTags: args.AddTags, RemoveTags: args.RemoveTags, AddCreators: args.AddCreators, Studio: args.Studio, Rating: args.Rating,
			})
			return map[string]any{"changed": len(allowed)}, err
		}),
	},
	{
		Name:        "merge_names",
		Description: "Fold creators or tags into one name, keeping every file link. Into may be a new name, which renames. Merged creator names are kept as aliases.",
		Schema: object([]string{"kind", "from", "into"}, map[string]any{
			"kind": map[string]any{"type": "string", "enum": []string{"creators", "tags"}},
			"from": names("Names to fold in."),
			"into": text("The name to keep."),
		}),
		Run: typed(func(ctx context.Context, args struct {
			Kind string   `json:"kind"`
			From []string `json:"from"`
			Into string   `json:"into"`
		}) (any, error) {
			merged, err := actions.MergeNames(ctx, args.Kind, args.From, args.Into)
			return map[string]any{"merged": merged, "into": args.Into}, err
		}),
	},
	{
		Name:        "move_files",
		Description: "Move files into a folder of their own library on disk, such as \"Ana Rose/Beach 2024\", creating it if needed. Never overwrites; clashes are skipped and listed. Returns a batch id for undo_move.",
		Schema: object([]string{"ids", "folder"}, map[string]any{
			"ids":    ids("Files to move."),
			"folder": text("Destination folder, relative to the library."),
		}),
		Run: typed(func(ctx context.Context, args struct {
			IDs    []int64 `json:"ids"`
			Folder string  `json:"folder"`
		}) (any, error) {
			return actions.MoveFiles(ctx, args.IDs, args.Folder)
		}),
	},
	{
		Name:        "undo_move",
		Description: "Put every file from a move_files batch back where it was.",
		Schema:      object([]string{"batch"}, map[string]any{"batch": text("Batch id from move_files.")}),
		Run: typed(func(ctx context.Context, args struct {
			Batch string `json:"batch"`
		}) (any, error) {
			return actions.UndoMoves(ctx, args.Batch)
		}),
	},
	{
		Name:        "find_duplicates",
		Description: "Find groups of duplicate files: exact copies, or close or loose look-alikes. Each group lists its files so you can pick one to keep.",
		Schema: object(nil, map[string]any{
			"match": map[string]any{"type": "string", "enum": []string{"exact", "close", "loose"}, "description": "Defaults to exact."},
			"limit": integer("At most this many groups, up to 50. Defaults to 20."),
		}),
		Run: typed(func(ctx context.Context, args struct {
			Match string `json:"match"`
			Limit int    `json:"limit"`
		}) (any, error) {
			distance := map[string]int{"": actions.SimilarityExact, "exact": actions.SimilarityExact, "close": actions.SimilarityClose, "loose": actions.SimilarityLoose}
			d, ok := distance[args.Match]
			if !ok {
				return nil, fmt.Errorf("match must be exact, close or loose")
			}
			groups, err := actions.FindDuplicates(ctx, d)
			if err != nil {
				return nil, err
			}
			limit := min(max(args.Limit, 1), 50)
			if args.Limit == 0 {
				limit = 20
			}
			found := []any{}
			for _, group := range groups {
				if len(found) == limit {
					break
				}
				files, _, err := actions.FindForOrganizing(ctx, actions.OrganizeQuery{IDs: group, Limit: len(group)})
				if err != nil {
					return nil, err
				}
				if len(files) > 1 {
					found = append(found, files)
				}
			}
			return map[string]any{"groups": found}, nil
		}),
	},
	{
		Name:        "keep_duplicate",
		Description: "Keep one file from a duplicate group: its copies' tags, creators, favorites, lists and collections fold into it, and the copies go to the trash.",
		Schema: object([]string{"keep", "copies"}, map[string]any{
			"keep":   integer("The file to keep."),
			"copies": ids("The copies to fold in and trash."),
		}),
		Run: typed(func(ctx context.Context, args struct {
			Keep   int64   `json:"keep"`
			Copies []int64 `json:"copies"`
		}) (any, error) {
			allowed, err := actions.GeneralItemIDs(ctx, append([]int64{args.Keep}, args.Copies...))
			if err != nil {
				return nil, err
			}
			if !slices.Contains(allowed, args.Keep) {
				return nil, errors.New("that file isn't in a library Claude can organize")
			}
			copies := make([]int64, 0, len(allowed))
			for _, id := range allowed {
				if id != args.Keep {
					copies = append(copies, id)
				}
			}
			return map[string]any{"kept": args.Keep, "trashed": len(copies)}, actions.KeepDuplicate(ctx, args.Keep, copies)
		}),
	},
	{
		Name:        "trash_files",
		Description: "Move files to Velvet's trash. They stay restorable with restore_files for 30 days.",
		Schema:      object([]string{"ids"}, map[string]any{"ids": ids("Files to trash.")}),
		Run: typed(func(ctx context.Context, args struct {
			IDs []int64 `json:"ids"`
		}) (any, error) {
			allowed, err := actions.GeneralItemIDs(ctx, args.IDs)
			if err != nil {
				return nil, err
			}
			moved, err := actions.TrashItems(ctx, allowed)
			return map[string]any{"trashed": moved}, err
		}),
	},
	{
		Name:        "restore_files",
		Description: "Bring trashed files back to where they were.",
		Schema:      object([]string{"ids"}, map[string]any{"ids": ids("Files to restore.")}),
		Run: typed(func(ctx context.Context, args struct {
			IDs []int64 `json:"ids"`
		}) (any, error) {
			allowed, err := actions.TrashedGeneralItemIDs(ctx, args.IDs)
			if err != nil {
				return nil, err
			}
			restored, err := actions.RestoreItems(ctx, allowed)
			return map[string]any{"restored": restored}, err
		}),
	},
}
