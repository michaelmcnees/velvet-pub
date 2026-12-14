package commands

import (
	"context"
	"flag"
	"strconv"
	"strings"

	laravel "go.laravel.com"
	"go.laravel.com/console"
	"go.laravel.com/model"

	"app/actions"
	"app/models"
)

// ImportStash copies tags, performers, studios and ratings from a Stash database.
type ImportStash struct {
	mappings mappingFlag
}

type mappingFlag []actions.PathMapping

func (m *mappingFlag) String() string { return "" }

func (m *mappingFlag) Set(value string) error {
	mapping, err := actions.ParsePathMapping(value)
	if err != nil {
		return err
	}
	*m = append(*m, mapping)

	return nil
}

func (*ImportStash) Name() string { return "stash:import" }
func (*ImportStash) Description() string {
	return "Import tags, performers, studios and ratings from a Stash database"
}

func (i *ImportStash) Flags(flags *flag.FlagSet) {
	i.mappings = nil
	flags.Var(&i.mappings, "map", "Rewrite a Stash path prefix to where Velvet sees it, as `/stash/path=/velvet/path` (repeatable)")
}

func (*ImportStash) Arguments() []laravel.Argument {
	return []laravel.Argument{
		{Name: "DATABASE", Description: "Path to a copy of Stash's stash-go.sqlite", Required: true},
	}
}

func (i *ImportStash) Run(ctx context.Context, c *console.Console) error {
	pending, err := model.Query[models.MediaItem]().WhereNull("processed_at").WhereNull("missing_at").Count(ctx)
	if err != nil {
		return err
	}
	if pending > 0 {
		c.Warnf("%d files are still being processed. They can only be matched by path for now; run the import again once processing finishes.", pending)
	}

	c.Info("Reading " + c.Args[0] + "...")
	result, err := actions.ImportStash(ctx, c.Args[0], i.mappings)
	if err != nil {
		return err
	}

	c.Table([]string{"From Stash", "Count"}, [][]string{
		{"Studios", strconv.Itoa(result.Studios)},
		{"Tags", strconv.Itoa(result.Tags)},
		{"Performers (now creators)", strconv.Itoa(result.Creators)},
		{"Scenes and images matched", strconv.Itoa(result.Matched)},
		{"Inside zip files (skipped)", strconv.Itoa(result.Zipped)},
		{"Not found in Velvet", strconv.Itoa(len(result.Unmatched))},
	})

	if len(result.Unmatched) > 0 {
		c.Warnf("%d Stash files weren't found in any Velvet library. The first few:", len(result.Unmatched))
		c.Line(strings.Join(result.Unmatched[:min(10, len(result.Unmatched))], "\n"))
		c.Info("If Stash and Velvet mount your media at different paths, add --map /stash/path=/velvet/path.")
	}

	c.Success("Stash import finished.")

	return nil
}
