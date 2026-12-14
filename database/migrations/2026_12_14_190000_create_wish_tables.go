package migrations

import (
	"context"

	"go.laravel.com/db"
	"go.laravel.com/schema"
)

// The starting yes, no, maybe list. Couples add their own ideas on top.
var starterWishes = map[string][]string{
	"Closeness": {
		"A long massage with oil", "Showering together", "Slow dancing in the living room",
		"Kissing for ten minutes with nothing else", "Falling asleep tangled up", "Blindfolded touch",
		"Ice cubes or warm wax play", "Feeding each other in bed",
	},
	"Words": {
		"Dirty talk", "Sexting during the day", "Writing a fantasy down for the other to read",
		"Being told exactly what to do", "Praise", "Telling a story while touching",
	},
	"Play": {
		"Roleplay as strangers meeting at a bar", "Strip poker or another strip game", "A costume or outfit",
		"Teasing with no finish until later", "Taking turns being in charge", "Edging",
		"Using a toy on each other", "Trying a new toy together", "A remote-control toy out in public",
	},
	"Restraint": {
		"Hands held down", "Soft cuffs or ties", "Blindfold", "Light spanking", "Hair pulling",
		"A safe word and a scene planned together", "Being teased while tied up",
	},
	"Places": {
		"Somewhere other than the bed", "In the car", "Outdoors, somewhere private",
		"A hotel night", "In front of a mirror", "With the lights on",
	},
	"Watching": {
		"Watching something together", "Taking photos of each other", "Filming ourselves, just for us",
		"Watching the other touch themselves", "Reading erotica out loud",
	},
	"Adventures": {
		"Lingerie shopping together", "Visiting a sex shop together", "A themed date night",
		"A weekend away just for this", "Trying something from a list like this one each month",
	},
}

func createWishTables(ctx context.Context) error {
	err := schema.Create(ctx, "wishes", func(table *schema.Blueprint) {
		table.ID()
		table.String("category").Length(40)
		table.String("text")
		table.ForeignID("user_id").Nullable().Constrained().CascadeOnDelete()
		table.Timestamps()
	})
	if err != nil {
		return err
	}

	err = schema.Create(ctx, "wish_answers", func(table *schema.Blueprint) {
		table.ID()
		table.ForeignID("user_id").Constrained().CascadeOnDelete()
		table.ForeignID("wish_id").Constrained().CascadeOnDelete()
		table.String("answer").Length(5)
		table.Timestamps()
		table.Unique("user_id", "wish_id")
	})
	if err != nil {
		return err
	}

	rows := []db.Values{}
	for _, category := range []string{"Closeness", "Words", "Play", "Restraint", "Places", "Watching", "Adventures"} {
		for _, text := range starterWishes[category] {
			rows = append(rows, db.Values{"category": category, "text": text, "created_at": db.Raw("now()"), "updated_at": db.Raw("now()")})
		}
	}

	return db.Table("wishes").Insert(ctx, rows...)
}
