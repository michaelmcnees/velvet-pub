package actions

import (
	"context"

	"fmt"
	"go.laravel.com/date"
	"os"
	"path/filepath"
	"strconv"
	"strings"

	"go.laravel.com/model"
	"go.laravel.com/web"

	"app/models"
)

// SaveToyPhoto keeps a resized copy of a toy's photo in the cache, replacing any earlier one.
func SaveToyPhoto(ctx context.Context, toy *models.Toy, upload *web.Upload) error {
	return savePhoto(ctx, toy, upload.Path())
}

func savePhoto(ctx context.Context, toy *models.Toy, source string) error {
	photo := filepath.Join("toys", strconv.FormatInt(toy.ID, 10)+".webp")
	if err := renderThumbnail(ctx, &models.MediaItem{Kind: models.MediaPhoto}, source, CachePath(ctx, photo)); err != nil {
		return err
	}
	toy.PhotoPath = &photo

	return model.Save(ctx, toy)
}

// SaveToyPhotoFrom downloads a shop's product photo for a toy.
func SaveToyPhotoFrom(ctx context.Context, toy *models.Toy, image string) error {
	body, contentType, err := fetch(ctx, image, imageLimit)
	if err != nil {
		return err
	}
	if !strings.HasPrefix(contentType, "image/") {
		return fmt.Errorf("the photo is %s, not an image", contentType)
	}
	download, err := os.CreateTemp("", "velvet-toy-*")
	if err != nil {
		return err
	}
	defer os.Remove(download.Name())
	if _, err := download.Write(body); err != nil {
		download.Close()
		return err
	}
	download.Close()

	return savePhoto(ctx, toy, download.Name())
}

func DeleteToyPhoto(ctx context.Context, toy *models.Toy) {
	if toy.PhotoPath != nil {
		os.Remove(CachePath(ctx, *toy.PhotoPath))
	}
}

// CheckToyPrice reads a wishlist item's shop page and notes when the price falls.
func CheckToyPrice(ctx context.Context, toy *models.Toy) error {
	if toy.URL == nil || !toy.Wishlist {
		return nil
	}
	page, _, err := ParseBookmarkURL(*toy.URL)
	if err != nil {
		return nil
	}
	details, err := LookUpToy(ctx, page)
	now := date.Now(ctx)
	toy.PriceCheckedAt = &now
	if err != nil || details.PriceCents == 0 {
		return model.Save(ctx, toy)
	}

	if toy.PriceCents != nil && details.PriceCents < *toy.PriceCents {
		toy.PreviousPriceCents = toy.PriceCents
		toy.PriceDroppedAt = &now
	} else if toy.PriceCents != nil && details.PriceCents > *toy.PriceCents {
		toy.PreviousPriceCents = nil
		toy.PriceDroppedAt = nil
	}
	toy.PriceCents = &details.PriceCents
	if details.Currency != "" {
		currency := strings.ToUpper(details.Currency)
		toy.Currency = &currency
	}

	return model.Save(ctx, toy)
}
