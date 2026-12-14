package jobs

import (
	"context"

	"go.laravel.com/model"
	"go.laravel.com/queue"

	"app/actions"
	"app/models"
)

// CheckWishlistPrices queues a price check for every wishlist item that links to a shop.
type CheckWishlistPrices struct{}

func (CheckWishlistPrices) Handle(ctx context.Context) error {
	toys, err := model.Query[models.Toy]().WhereEq("wishlist", true).WhereNotNull("url").Get(ctx)
	if err != nil {
		return err
	}
	for _, toy := range toys {
		if _, err := queue.Dispatch(ctx, CheckToyPrice{ToyID: toy.ID}); err != nil {
			return err
		}
	}

	return nil
}

type CheckToyPrice struct {
	ToyID int64 `json:"toy_id"`
}

func (j CheckToyPrice) Handle(ctx context.Context) error {
	toy, err := model.Query[models.Toy]().WhereEq("id", j.ToyID).First(ctx)
	if err != nil {
		return nil
	}

	return actions.CheckToyPrice(ctx, &toy)
}
