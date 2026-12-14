package promptcards

import (
	"slices"
	"strings"

	"go.laravel.com/inertia"
	"go.laravel.com/model"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/models"
)

type Search struct {
	Deck string `json:"deck"`
}

// Index deals a whole deck; the phone shuffles it so every draw is instant.
func Index(r *web.Request) *web.Response {
	search, err := r.Query[Search]()
	if err != nil {
		return web.Fail(err)
	}
	if !slices.Contains(models.PromptDecks, search.Deck) {
		search.Deck = models.PromptDecks[0]
	}
	cards, err := model.Query[models.PromptCard]().WhereEq("deck", search.Deck).OrderBy("id").Get(r)
	if err != nil {
		return web.Fail(err)
	}

	return inertia.Render("Games/Cards", inertia.Props{
		"cards": cards,
		"deck":  search.Deck,
		"decks": models.PromptDecks,
		"me":    models.CurrentUser(r).ID,
	})
}

type NewCard struct {
	Deck string `json:"deck"`
	Text string `json:"text"`
}

func (f *NewCard) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.Deck, rule.Required, rule.In(models.PromptDecks...)),
		rule.Field(&f.Text, rule.Required, rule.Max(300)),
	)
}

func Store(r *web.Request) *web.Response {
	form, err := r.Validate[NewCard]()
	if err != nil {
		return web.Fail(err)
	}
	user := models.CurrentUser(r).ID
	card := models.PromptCard{Deck: form.Deck, Text: strings.TrimSpace(form.Text), UserID: &user}
	if err := model.Create(r, &card); err != nil {
		return web.Fail(err)
	}

	return web.Back()
}

func Destroy(r *web.Request) *web.Response {
	card, err := model.FromRoute[models.PromptCard](r, "card")
	if err != nil {
		return web.Fail(err)
	}
	if card.UserID == nil || *card.UserID != models.CurrentUser(r).ID {
		return web.Abort(403)
	}
	if err := model.Delete(r, &card); err != nil {
		return web.Fail(err)
	}

	return web.Back()
}
