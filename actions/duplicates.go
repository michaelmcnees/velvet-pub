package actions

import (
	"context"
	"math/bits"
	"slices"

	"go.laravel.com/db"
	"go.laravel.com/model"

	"app/models"
)

// How far apart two perceptual hashes may be, in differing bits out of 64, to count as the same picture.
const (
	SimilarityExact = 0
	SimilarityClose = 4
	SimilarityLoose = 8
)

// Buckets with more members than this are flat or blank thumbnails that match everything, so the
// banded search skips them rather than comparing every pair.
const crowdedBucket = 2000

type hashedItem struct {
	ID     int64            `json:"id"`
	Kind   models.MediaKind `json:"kind"`
	Oshash *string          `json:"oshash"`
	Phash  *int64           `json:"phash"`
}

// FindDuplicates groups visible items that are byte-for-byte copies (same oshash) or, when distance
// is above zero, look alike (perceptual hashes within distance bits). Pairs someone marked as not
// duplicates are never joined directly. Groups come newest first, each sorted by ID.
func FindDuplicates(ctx context.Context, distance int) ([][]int64, error) {
	items, err := db.Table("media_items").
		Select("id", "kind", "oshash", "phash").
		WhereNotNull("processed_at").
		WhereNull("missing_at").
		WhereNull("trashed_at").
		OrderBy("id").
		Get[hashedItem](ctx)
	if err != nil {
		return nil, err
	}

	type pair struct{ a, b int64 }
	dismissed := map[pair]bool{}
	rows, err := db.Table("duplicate_dismissals").Select("first_id as a", "second_id as b").Get[struct {
		A int64 `json:"a"`
		B int64 `json:"b"`
	}](ctx)
	if err != nil {
		return nil, err
	}
	for _, row := range rows {
		dismissed[pair{min(row.A, row.B), max(row.A, row.B)}] = true
	}

	isDismissed := func(a, b int64) bool {
		return dismissed[pair{min(a, b), max(a, b)}]
	}
	groups := newDisjointSet(len(items))
	join := func(i, j int) {
		if !isDismissed(items[i].ID, items[j].ID) {
			groups.join(i, j)
		}
	}

	byHash := map[string][]int{}
	for i, item := range items {
		if item.Oshash != nil {
			byHash[*item.Oshash] = append(byHash[*item.Oshash], i)
		}
	}
	for _, same := range byHash {
		for _, j := range same[1:] {
			join(same[0], j)
		}
	}

	if distance > 0 {
		// Each look-alike joins the first earlier anchor it's close to, and becomes an anchor itself
		// otherwise. Joining only through anchors keeps a group from chaining through gradual
		// changes into hundreds of pictures that aren't alike end to end.
		//
		// Hashes are split into distance+1 bands: two hashes within distance bits agree exactly on
		// at least one band, so only anchors sharing a band need comparing.
		bands := min(distance+1, 8)
		width := 64 / bands
		buckets := make([]map[[2]uint64][]int, bands)
		for band := range buckets {
			buckets[band] = map[[2]uint64][]int{}
		}
		keys := func(item hashedItem) [][2]uint64 {
			kind := uint64(0)
			if item.Kind == models.MediaVideo {
				kind = 1
			}
			out := make([][2]uint64, bands)
			for band := range bands {
				out[band] = [2]uint64{kind, (uint64(*item.Phash) >> (band * width)) & (1<<width - 1)}
			}
			return out
		}

		for i, item := range items {
			if item.Phash == nil || featureless(*item.Phash) {
				continue
			}
			itemKeys := keys(item)
			anchor := -1
			for band, key := range itemKeys {
				members := buckets[band][key]
				if len(members) > crowdedBucket {
					continue
				}
				for _, j := range members {
					if bits.OnesCount64(uint64(*item.Phash)^uint64(*items[j].Phash)) <= distance && !isDismissed(item.ID, items[j].ID) {
						if anchor == -1 || j < anchor {
							anchor = j
						}
					}
				}
			}
			if anchor >= 0 {
				groups.join(i, anchor)
				continue
			}
			for band, key := range itemKeys {
				buckets[band][key] = append(buckets[band][key], i)
			}
		}
	}

	collected := map[int][]int64{}
	for i, item := range items {
		root := groups.find(i)
		collected[root] = append(collected[root], item.ID)
	}

	var result [][]int64
	for _, ids := range collected {
		if len(ids) > 1 {
			result = append(result, ids)
		}
	}
	slices.SortFunc(result, func(a, b []int64) int {
		return int(b[len(b)-1] - a[len(a)-1])
	})

	return result, nil
}

// KeepDuplicate merges what people added to the copies into the one being kept (tags, creators,
// favorites, list and collection memberships, and any details it lacks), then trashes the copies.
func KeepDuplicate(ctx context.Context, keep int64, copies []int64) error {
	copies = slices.DeleteFunc(slices.Clone(copies), func(id int64) bool { return id == keep })
	if len(copies) == 0 {
		return nil
	}

	err := db.Transaction(ctx, func(ctx context.Context) error {
		for _, table := range []struct{ name, column string }{
			{"media_item_tag", "tag_id"},
			{"creator_media_item", "creator_id"},
			{"favorites", "user_id"},
			{"list_items", "list_id"},
			{"collection_items", "collection_id"},
		} {
			_, err := db.Exec(ctx,
				"insert into "+table.name+" (media_item_id, "+table.column+") select ?, "+table.column+
					" from "+table.name+" where media_item_id in (?) on conflict do nothing",
				keep, db.In(copies),
			)
			if err != nil {
				return err
			}
		}

		kept, err := model.Find[models.MediaItem](ctx, keep)
		if err != nil {
			return err
		}
		others, err := model.Query[models.MediaItem]().WhereIn("id", copies).Latest("rating").Get(ctx)
		if err != nil {
			return err
		}
		for _, other := range others {
			kept.Title = cmpOr(kept.Title, other.Title)
			kept.Details = cmpOr(kept.Details, other.Details)
			kept.Date = cmpOr(kept.Date, other.Date)
			kept.Rating = cmpOr(kept.Rating, other.Rating)
			kept.StudioID = cmpOr(kept.StudioID, other.StudioID)
		}

		return model.Save(ctx, &kept)
	})
	if err != nil {
		return err
	}

	_, err = TrashItems(ctx, copies)

	return err
}

// BestCopy is the copy worth keeping: the largest picture, then the largest file, then the
// first one imported.
func BestCopy(items []models.MediaItem) int64 {
	pixels := func(item models.MediaItem) int {
		if item.Width == nil || item.Height == nil {
			return 0
		}
		return *item.Width * *item.Height
	}

	return slices.MaxFunc(items, func(a, b models.MediaItem) int {
		if pixels(a) != pixels(b) {
			return pixels(a) - pixels(b)
		}
		if a.Size != b.Size {
			return int(a.Size - b.Size)
		}
		return int(b.ID - a.ID)
	}).ID
}

// ExactDuplicateCounts reports how many groups of byte-for-byte copies there are, and how many
// copies resolving them all would trash.
func ExactDuplicateCounts(ctx context.Context) (groups, copies int, err error) {
	found, err := FindDuplicates(ctx, SimilarityExact)
	for _, ids := range found {
		copies += len(ids) - 1
	}

	return len(found), copies, err
}

// ResolveExactDuplicates keeps the best of every group of byte-for-byte copies and trashes the
// rest, merging what people added to them as KeepDuplicate does. It returns how many copies
// went to the trash.
func ResolveExactDuplicates(ctx context.Context) (int, error) {
	found, err := FindDuplicates(ctx, SimilarityExact)
	if err != nil {
		return 0, err
	}

	trashed := 0
	for _, ids := range found {
		items, err := model.Query[models.MediaItem]().WhereIn("id", ids).OrderBy("id").Get(ctx)
		if err != nil {
			return trashed, err
		}
		if len(items) < 2 {
			continue
		}
		if err := KeepDuplicate(ctx, BestCopy(items), ids); err != nil {
			return trashed, err
		}
		trashed += len(items) - 1
	}

	return trashed, nil
}

// DismissDuplicates records that these items only look alike, so they aren't grouped again.
func DismissDuplicates(ctx context.Context, ids []int64) error {
	var rows []db.Values
	for x, a := range ids {
		for _, b := range ids[x+1:] {
			rows = append(rows, db.Values{"first_id": min(a, b), "second_id": max(a, b)})
		}
	}
	if len(rows) == 0 {
		return nil
	}
	_, err := db.Table("duplicate_dismissals").InsertOrIgnore(ctx, rows...)

	return err
}

// A hash with almost every bit the same comes from a flat or smoothly shaded picture: dark
// frames, plain backgrounds, gradients. Those all look alike to the hash, so they're only
// matched as exact copies.
func featureless(hash int64) bool {
	ones := bits.OnesCount64(uint64(hash))

	return ones <= 4 || ones >= 60
}

func cmpOr[T any](current, fallback *T) *T {
	if current != nil {
		return current
	}

	return fallback
}

type disjointSet struct{ parent []int }

func newDisjointSet(n int) *disjointSet {
	u := &disjointSet{parent: make([]int, n)}
	for i := range u.parent {
		u.parent[i] = i
	}

	return u
}

func (u *disjointSet) find(i int) int {
	for u.parent[i] != i {
		u.parent[i] = u.parent[u.parent[i]]
		i = u.parent[i]
	}

	return i
}

func (u *disjointSet) join(i, j int) {
	u.parent[u.find(i)] = u.find(j)
}
