package migrations

import (
	"context"

	"go.laravel.com/db"
	"go.laravel.com/schema"
)

var starterCards = map[string][]string{
	"talk": {
		"What was the moment you first wanted me?", "Describe our best night so far, in detail.",
		"What is something you have wanted to try but never said?", "Where on your body do you most like to be kissed?",
		"What outfit of mine do you think about later?", "What would a perfect slow morning together look like?",
		"Tell me a fantasy you have never told anyone.", "What do I do that drives you wild without my knowing?",
		"What is one word you would like me to say more often in bed?", "When do you feel most desired by me?",
	},
	"tease": {
		"Kiss me somewhere you never have before.", "Give a two-minute massage, anywhere you choose.",
		"Whisper what you want to do to me later.", "Take off one piece of clothing, slowly.",
		"Blindfold me and kiss me three times, anywhere.", "Trace a word on my back; I have to guess it.",
		"Use only your lips for the next minute.", "Send me a photo I will think about all day.",
		"Set a five-minute timer. Touch, but no kissing.", "Choose a toy and tell me how you will use it.",
	},
	"dream": {
		"Plan a weekend away: where, and what happens there?", "If we had a whole day with no plans, how would it go?",
		"Pick a room in the house we have never used. When?", "Describe a scene you would like us to film, just for us.",
		"What would you like me to wear next date night?", "Which yes from our list should we do first?",
	},
}

func createCardsAndDatesTables(ctx context.Context) error {
	err := schema.Create(ctx, "prompt_cards", func(table *schema.Blueprint) {
		table.ID()
		table.String("deck").Length(20).Index()
		table.String("text").Length(300)
		table.ForeignID("user_id").Nullable().Constrained().CascadeOnDelete()
		table.Timestamps()
	})
	if err != nil {
		return err
	}

	rows := []db.Values{}
	for _, deck := range []string{"talk", "tease", "dream"} {
		for _, text := range starterCards[deck] {
			rows = append(rows, db.Values{"deck": deck, "text": text, "created_at": db.Raw("now()"), "updated_at": db.Raw("now()")})
		}
	}
	if err := db.Table("prompt_cards").Insert(ctx, rows...); err != nil {
		return err
	}

	err = schema.Create(ctx, "date_nights", func(table *schema.Blueprint) {
		table.ID()
		table.ForeignID("user_id").Constrained().CascadeOnDelete()
		table.Date("planned_on").Index()
		table.String("title")
		table.Text("plan").Default("")
		table.String("outfit").Nullable()
		table.Boolean("private").Default(true)
		table.Timestamps()
	})
	if err != nil {
		return err
	}

	err = schema.Create(ctx, "date_night_toy", func(table *schema.Blueprint) {
		table.ForeignID("date_night_id").Constrained().CascadeOnDelete()
		table.ForeignID("toy_id").Constrained().CascadeOnDelete()
		table.Unique("date_night_id", "toy_id")
	})
	if err != nil {
		return err
	}

	return schema.Create(ctx, "date_night_wish", func(table *schema.Blueprint) {
		table.ForeignID("date_night_id").Constrained().CascadeOnDelete()
		table.ForeignID("wish_id").Constrained().CascadeOnDelete()
		table.Unique("date_night_id", "wish_id")
	})
}
