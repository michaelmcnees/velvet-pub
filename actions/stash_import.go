package actions

import (
	"context"
	"database/sql"
	"fmt"
	"net/url"
	"path"
	"path/filepath"
	"slices"
	"strings"
	"time"

	"go.laravel.com/date"
	"go.laravel.com/db"
	"go.laravel.com/model"
	_ "modernc.org/sqlite"

	"app/models"
)

// Stash moved studio links into their own table in schema 73, the oldest layout this importer reads.
const minimumStashSchema = 73

// PathMapping rewrites the start of a path as Stash saw it into the same place as Velvet sees it,
// for example /data to /media when the two containers mount the library differently.
type PathMapping struct {
	From string
	To   string
}

func ParsePathMapping(value string) (PathMapping, error) {
	from, to, ok := strings.Cut(value, "=")
	if !ok || from == "" || to == "" {
		return PathMapping{}, fmt.Errorf("path mapping %q should look like /stash/path=/velvet/path", value)
	}

	return PathMapping{From: filepath.Clean(from), To: filepath.Clean(to)}, nil
}

type StashImportResult struct {
	Studios   int
	Tags      int
	Creators  int
	Matched   int
	Zipped    int
	Unmatched []string
}

type stashEntry struct {
	id       int64
	title    string
	details  string
	date     string
	rating   sql.NullInt64
	studioID sql.NullInt64
	path     string
	zipped   bool
	oshash   string
}

type stashKind struct {
	entries    string
	tags       string
	performers string
}

var stashScenes = stashKind{
	entries: `SELECT s.id, COALESCE(s.title, ''), COALESCE(s.details, ''), COALESCE(CAST(s.date AS TEXT), ''), s.rating, s.studio_id,
			fo.path, f.basename, f.zip_file_id IS NOT NULL,
			COALESCE((SELECT CAST(fp.fingerprint AS TEXT) FROM files_fingerprints fp WHERE fp.file_id = f.id AND fp.type = 'oshash'), '')
		FROM scenes s
		JOIN scenes_files sf ON sf.scene_id = s.id AND sf."primary" = 1
		JOIN files f ON f.id = sf.file_id
		JOIN folders fo ON fo.id = f.parent_folder_id`,
	tags:       `SELECT scene_id, tag_id FROM scenes_tags`,
	performers: `SELECT scene_id, performer_id FROM performers_scenes`,
}

var stashImages = stashKind{
	entries: `SELECT i.id, COALESCE(i.title, ''), COALESCE(i.details, ''), COALESCE(CAST(i.date AS TEXT), ''), i.rating, i.studio_id,
			fo.path, f.basename, f.zip_file_id IS NOT NULL,
			COALESCE((SELECT CAST(fp.fingerprint AS TEXT) FROM files_fingerprints fp WHERE fp.file_id = f.id AND fp.type = 'oshash'), '')
		FROM images i
		JOIN images_files imf ON imf.image_id = i.id AND imf."primary" = 1
		JOIN files f ON f.id = imf.file_id
		JOIN folders fo ON fo.id = f.parent_folder_id`,
	tags:       `SELECT image_id, tag_id FROM images_tags`,
	performers: `SELECT image_id, performer_id FROM performers_images`,
}

// ImportStash copies studios, tags, performers and scene and image details from a Stash database
// onto the media Velvet already knows. It only fills in what Velvet doesn't have yet, so running
// it again after more files are processed is safe.
func ImportStash(ctx context.Context, databasePath string, mappings []PathMapping) (StashImportResult, error) {
	var result StashImportResult

	stash, err := openStash(ctx, databasePath)
	if err != nil {
		return result, err
	}
	defer stash.Close()

	studios, err := importStudios(ctx, stash)
	if err != nil {
		return result, err
	}
	tags, err := importTags(ctx, stash)
	if err != nil {
		return result, err
	}
	creators, err := importCreators(ctx, stash)
	if err != nil {
		return result, err
	}
	result.Studios, result.Tags, result.Creators = len(studios), len(tags), len(creators)

	libraries, err := model.Query[models.Library]().Get(ctx)
	if err != nil {
		return result, err
	}

	ids := stashIDs{studios: studios, tags: tags, creators: creators}
	for _, kind := range []stashKind{stashScenes, stashImages} {
		if err := importEntries(ctx, stash, kind, ids, libraries, mappings, &result); err != nil {
			return result, err
		}
	}

	return result, nil
}

func openStash(ctx context.Context, databasePath string) (*sql.DB, error) {
	absolute, err := filepath.Abs(databasePath)
	if err != nil {
		return nil, err
	}

	dsn := (&url.URL{Scheme: "file", Path: absolute, RawQuery: "mode=ro"}).String()
	stash, err := sql.Open("sqlite", dsn)
	if err != nil {
		return nil, err
	}

	var version int
	if err := stash.QueryRowContext(ctx, `SELECT version FROM schema_migrations LIMIT 1`).Scan(&version); err != nil {
		stash.Close()
		return nil, fmt.Errorf("%s doesn't look like a Stash database: %w", databasePath, err)
	}
	if version < minimumStashSchema {
		stash.Close()
		return nil, fmt.Errorf("this Stash database uses schema %d, and the import needs %d or newer; update Stash, start it once, then try again", version, minimumStashSchema)
	}

	return stash, nil
}

func importStudios(ctx context.Context, stash *sql.DB) (map[int64]int64, error) {
	rows, err := stash.QueryContext(ctx, `SELECT s.id, s.name, COALESCE(s.details, ''), s.parent_id,
		COALESCE((SELECT url FROM studio_urls u WHERE u.studio_id = s.id ORDER BY position LIMIT 1), '')
		FROM studios s ORDER BY s.id`)
	if err != nil {
		return nil, fmt.Errorf("read studios: %w", err)
	}
	defer rows.Close()

	ids := map[int64]int64{}
	parents := map[int64]int64{}
	for rows.Next() {
		var id int64
		var name, details, link string
		var parent sql.NullInt64
		if err := rows.Scan(&id, &name, &details, &parent, &link); err != nil {
			return nil, err
		}

		studio, _, err := model.FirstOrCreate[models.Studio](ctx,
			db.Values{"name": name},
			db.Values{"details": optional(details), "url": optional(link)},
		)
		if err != nil {
			return nil, fmt.Errorf("import studio %s: %w", name, err)
		}
		ids[id] = studio.ID
		if parent.Valid {
			parents[id] = parent.Int64
		}
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}

	for child, parent := range parents {
		_, err := db.Table("studios").WhereEq("id", ids[child]).WhereNull("parent_id").
			Update(ctx, db.Values{"parent_id": ids[parent]})
		if err != nil {
			return nil, fmt.Errorf("link parent studio: %w", err)
		}
	}

	return ids, nil
}

func importTags(ctx context.Context, stash *sql.DB) (map[int64]int64, error) {
	rows, err := stash.QueryContext(ctx, `SELECT id, name, COALESCE(description, '') FROM tags ORDER BY id`)
	if err != nil {
		return nil, fmt.Errorf("read tags: %w", err)
	}
	defer rows.Close()

	ids := map[int64]int64{}
	for rows.Next() {
		var id int64
		var name, description string
		if err := rows.Scan(&id, &name, &description); err != nil {
			return nil, err
		}

		tag, _, err := model.FirstOrCreate[models.Tag](ctx,
			db.Values{"name": name},
			db.Values{"description": optional(description)},
		)
		if err != nil {
			return nil, fmt.Errorf("import tag %s: %w", name, err)
		}
		ids[id] = tag.ID
	}

	return ids, rows.Err()
}

func importCreators(ctx context.Context, stash *sql.DB) (map[int64]int64, error) {
	rows, err := stash.QueryContext(ctx, `SELECT id, name, COALESCE(disambiguation, ''), COALESCE(details, ''),
		COALESCE(gender, ''), COALESCE(CAST(birthdate AS TEXT), ''), COALESCE(country, ''), favorite
		FROM performers ORDER BY id`)
	if err != nil {
		return nil, fmt.Errorf("read performers: %w", err)
	}
	defer rows.Close()

	ids := map[int64]int64{}
	for rows.Next() {
		var id int64
		var name, disambiguation, details, gender, birthdate, country string
		var favorite bool
		if err := rows.Scan(&id, &name, &disambiguation, &details, &gender, &birthdate, &country, &favorite); err != nil {
			return nil, err
		}

		creator, err := findOrCreateCreator(ctx, models.Creator{
			Name:           name,
			Disambiguation: optional(disambiguation),
			Details:        optional(details),
			Gender:         optional(strings.ToLower(gender)),
			Birthdate:      parseDate(birthdate),
			Country:        optional(country),
			Favorite:       favorite,
		})
		if err != nil {
			return nil, fmt.Errorf("import performer %s: %w", name, err)
		}
		ids[id] = creator.ID
	}
	if err := rows.Err(); err != nil {
		return nil, err
	}

	if err := importCreatorExtras(ctx, stash, ids, `SELECT performer_id, alias FROM performer_aliases`, "creator_aliases", "alias"); err != nil {
		return nil, err
	}
	if err := importCreatorExtras(ctx, stash, ids, `SELECT performer_id, url FROM performer_urls ORDER BY position`, "creator_links", "url"); err != nil {
		return nil, err
	}

	return ids, nil
}

func findOrCreateCreator(ctx context.Context, creator models.Creator) (models.Creator, error) {
	existing, err := model.Query[models.Creator]().WhereEq("name", creator.Name).Get(ctx)
	if err != nil {
		return creator, err
	}
	for _, candidate := range existing {
		if deref(candidate.Disambiguation) == deref(creator.Disambiguation) {
			return candidate, nil
		}
	}

	err = model.Create(ctx, &creator)

	return creator, err
}

func importCreatorExtras(ctx context.Context, stash *sql.DB, creators map[int64]int64, query, table, column string) error {
	rows, err := stash.QueryContext(ctx, query)
	if err != nil {
		return fmt.Errorf("read %s: %w", table, err)
	}
	defer rows.Close()

	var values []db.Values
	for rows.Next() {
		var performer int64
		var value string
		if err := rows.Scan(&performer, &value); err != nil {
			return err
		}
		if creator, ok := creators[performer]; ok && value != "" {
			values = append(values, db.Values{"creator_id": creator, column: value})
		}
	}
	if err := rows.Err(); err != nil || len(values) == 0 {
		return err
	}

	_, err = db.Table(table).Upsert(ctx, values, []string{"creator_id", column}, []string{column})

	return err
}

type stashIDs struct {
	studios  map[int64]int64
	tags     map[int64]int64
	creators map[int64]int64
}

func importEntries(ctx context.Context, stash *sql.DB, kind stashKind, ids stashIDs, libraries []models.Library, mappings []PathMapping, result *StashImportResult) error {
	tags, err := stashLinks(ctx, stash, kind.tags, ids.tags)
	if err != nil {
		return err
	}
	creators, err := stashLinks(ctx, stash, kind.performers, ids.creators)
	if err != nil {
		return err
	}

	rows, err := stash.QueryContext(ctx, kind.entries)
	if err != nil {
		return fmt.Errorf("read stash entries: %w", err)
	}
	defer rows.Close()

	var entries []stashEntry
	for rows.Next() {
		var entry stashEntry
		var folder, basename string
		err := rows.Scan(&entry.id, &entry.title, &entry.details, &entry.date, &entry.rating, &entry.studioID,
			&folder, &basename, &entry.zipped, &entry.oshash)
		if err != nil {
			return err
		}
		entry.path = path.Join(filepath.ToSlash(folder), basename)
		entries = append(entries, entry)
	}
	if err := rows.Err(); err != nil {
		return err
	}
	rows.Close()

	for _, entry := range entries {
		if entry.zipped {
			result.Zipped++
			continue
		}

		items, err := matchItems(ctx, entry, libraries, mappings)
		if err != nil {
			return err
		}
		if len(items) == 0 {
			result.Unmatched = append(result.Unmatched, entry.path)
			continue
		}

		for i := range items {
			if err := applyStashEntry(ctx, &items[i], entry, ids, tags[entry.id], creators[entry.id]); err != nil {
				return err
			}
		}
		result.Matched++
	}

	return nil
}

// stashLinks reads a Stash join table into Velvet IDs, keyed by the Stash scene or image ID.
func stashLinks(ctx context.Context, stash *sql.DB, query string, velvetIDs map[int64]int64) (map[int64][]int64, error) {
	rows, err := stash.QueryContext(ctx, query)
	if err != nil {
		return nil, fmt.Errorf("read stash links: %w", err)
	}
	defer rows.Close()

	links := map[int64][]int64{}
	for rows.Next() {
		var entry, related int64
		if err := rows.Scan(&entry, &related); err != nil {
			return nil, err
		}
		if id, ok := velvetIDs[related]; ok {
			links[entry] = append(links[entry], id)
		}
	}

	return links, rows.Err()
}

func matchItems(ctx context.Context, entry stashEntry, libraries []models.Library, mappings []PathMapping) ([]models.MediaItem, error) {
	query := func() *model.Builder[models.MediaItem] {
		return model.Query[models.MediaItem]().With("tags", "creators")
	}

	if entry.oshash != "" {
		items, err := query().WhereEq("oshash", entry.oshash).Get(ctx)
		if err != nil || len(items) > 0 {
			return items, err
		}
	}

	for _, candidate := range velvetPaths(entry.path, mappings) {
		for _, library := range libraries {
			relative, err := filepath.Rel(library.Path, candidate)
			if err != nil || relative == ".." || strings.HasPrefix(relative, ".."+string(filepath.Separator)) {
				continue
			}

			items, err := query().WhereEq("library_id", library.ID).WhereEq("path", relative).Get(ctx)
			if err != nil || len(items) > 0 {
				return items, err
			}
		}
	}

	return nil, nil
}

func velvetPaths(stashPath string, mappings []PathMapping) []string {
	candidates := []string{filepath.FromSlash(stashPath)}
	for _, mapping := range mappings {
		if stashPath == mapping.From || strings.HasPrefix(stashPath, mapping.From+"/") {
			candidates = append(candidates, filepath.Join(mapping.To, strings.TrimPrefix(stashPath, mapping.From)))
		}
	}

	return candidates
}

func applyStashEntry(ctx context.Context, item *models.MediaItem, entry stashEntry, ids stashIDs, tagIDs, creatorIDs []int64) error {
	updates := db.Values{}
	if item.Title == nil && entry.title != "" {
		updates["title"] = entry.title
	}
	if item.Details == nil && entry.details != "" {
		updates["details"] = entry.details
	}
	if day := parseDate(entry.date); item.Date == nil && day != nil {
		updates["date"] = *day
	}
	if item.Rating == nil && entry.rating.Valid {
		updates["rating"] = entry.rating.Int64
	}
	if studio, ok := ids.studios[entry.studioID.Int64]; item.StudioID == nil && entry.studioID.Valid && ok {
		updates["studio_id"] = studio
	}

	if len(updates) > 0 {
		updates["updated_at"] = date.Now(ctx)
		if _, err := db.Table("media_items").WhereEq("id", item.ID).Update(ctx, updates); err != nil {
			return fmt.Errorf("update %s: %w", item.Path, err)
		}
	}

	if _, err := model.Sync(ctx, item, "tags", union(tagIDsOf(item.Tags), tagIDs)); err != nil {
		return fmt.Errorf("tag %s: %w", item.Path, err)
	}
	if _, err := model.Sync(ctx, item, "creators", union(creatorIDsOf(item.Creators), creatorIDs)); err != nil {
		return fmt.Errorf("credit %s: %w", item.Path, err)
	}

	return nil
}

func union(existing, more []int64) []int64 {
	all := slices.Concat(existing, more)
	slices.Sort(all)

	return slices.Compact(all)
}

func tagIDsOf(tags []models.Tag) []int64 {
	ids := make([]int64, len(tags))
	for i, tag := range tags {
		ids[i] = tag.ID
	}

	return ids
}

func creatorIDsOf(creators []models.Creator) []int64 {
	ids := make([]int64, len(creators))
	for i, creator := range creators {
		ids[i] = creator.ID
	}

	return ids
}

func optional(value string) *string {
	if value == "" {
		return nil
	}

	return &value
}

func deref(value *string) string {
	if value == nil {
		return ""
	}

	return *value
}

func parseDate(value string) *time.Time {
	if len(value) < 10 {
		return nil
	}

	day, err := time.Parse(time.DateOnly, value[:10])
	if err != nil {
		return nil
	}

	return &day
}
