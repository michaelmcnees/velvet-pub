package actions

import (
	"context"
	"crypto/rand"
	"encoding/hex"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path"
	"path/filepath"
	"strings"

	"go.laravel.com/db"
	"go.laravel.com/model"

	"app/models"
)

// The organizer is what outside tools such as Claude see. It only ever covers general libraries:
// homemade ones never leave Velvet, so none of these queries can return or change them.
const generalItem = `exists (select 1 from libraries gl where gl.id = m.library_id and gl.kind = 'general')
	and m.trashed_at is null and m.missing_at is null`

type OrganizeLibrary struct {
	ID        int64  `json:"id"`
	Name      string `json:"name"`
	Files     int    `json:"files"`
	NoCreator int    `json:"files_without_creator"`
	NoTags    int    `json:"files_without_tags"`
}

func OrganizeLibraries(ctx context.Context) ([]OrganizeLibrary, error) {
	return db.Select[OrganizeLibrary](ctx, `select l.id, l.name,
			count(m.id) as files,
			count(m.id) filter (where not exists (select 1 from creator_media_item cm where cm.media_item_id = m.id)) as no_creator,
			count(m.id) filter (where not exists (select 1 from media_item_tag mt where mt.media_item_id = m.id)) as no_tags
		from libraries l
		left join media_items m on m.library_id = l.id and m.trashed_at is null and m.missing_at is null
		where l.kind = 'general'
		group by l.id order by l.name`)
}

type OrganizeFolder struct {
	Name     string  `json:"name"`
	Path     string  `json:"path"`
	Files    int     `json:"files"`
	Creators *string `json:"creators"`
}

// ListFolders lists the folders directly inside one folder of a library, with how many files each
// holds (at any depth) and which creators those files are already filed under.
func ListFolders(ctx context.Context, libraryID int64, under string) ([]OrganizeFolder, int, error) {
	if _, err := generalLibrary(ctx, libraryID); err != nil {
		return nil, 0, err
	}
	prefix := ""
	if under = cleanFolder(under); under != "" {
		prefix = under + "/"
	}

	folders, err := db.Select[OrganizeFolder](ctx, `select split_part(substr(m.path, ?), '/', 1) as name,
			count(distinct m.id) as files,
			string_agg(distinct c.name, ', ') as creators
		from media_items m
		left join creator_media_item cm on cm.media_item_id = m.id
		left join creators c on c.id = cm.creator_id
		where m.library_id = ? and `+generalItem+` and m.path like ? and position('/' in substr(m.path, ?)) > 0
		group by 1 order by 1 limit 500`,
		len(prefix)+1, libraryID, escapeLike(prefix)+"%", len(prefix)+1)
	if err != nil {
		return nil, 0, err
	}
	for i := range folders {
		folders[i].Path = prefix + folders[i].Name
	}

	loose, err := db.SelectOne[int](ctx, `select count(*) from media_items m
		where m.library_id = ? and `+generalItem+` and m.path like ? and position('/' in substr(m.path, ?)) = 0`,
		libraryID, escapeLike(prefix)+"%", len(prefix)+1)

	return folders, loose, err
}

type OrganizeQuery struct {
	Library   int64
	Folder    string
	Search    string
	Creator   string
	Tag       string
	NoCreator bool
	NoTags    bool
	IDs       []int64
	Limit     int
	Offset    int
}

type OrganizeItem struct {
	ID         int64   `json:"id"`
	LibraryID  int64   `json:"library_id"`
	Path       string  `json:"path"`
	Kind       string  `json:"kind"`
	Title      *string `json:"title,omitempty"`
	Creators   *string `json:"creators,omitempty"`
	Tags       *string `json:"tags,omitempty"`
	Studio     *string `json:"studio,omitempty"`
	Rating     *int    `json:"stars,omitempty"`
	Width      *int    `json:"width,omitempty"`
	Height     *int    `json:"height,omitempty"`
	DurationMs *int64  `json:"duration_ms,omitempty"`
	Size       int64   `json:"size"`
}

func FindForOrganizing(ctx context.Context, q OrganizeQuery) ([]OrganizeItem, int, error) {
	where := []string{generalItem}
	var args []any
	if q.Library != 0 {
		where = append(where, "m.library_id = ?")
		args = append(args, q.Library)
	}
	if folder := cleanFolder(q.Folder); folder != "" {
		where = append(where, "m.path like ?")
		args = append(args, escapeLike(folder+"/")+"%")
	}
	if q.Search != "" {
		pattern := "%" + escapeLike(strings.ToLower(q.Search)) + "%"
		where = append(where, `(lower(m.path) like ? or lower(coalesce(m.title, '')) like ?)`)
		args = append(args, pattern, pattern)
	}
	if q.Creator != "" {
		where = append(where, `exists (select 1 from creator_media_item cm join creators c on c.id = cm.creator_id
			where cm.media_item_id = m.id and lower(c.name) = lower(?))`)
		args = append(args, q.Creator)
	}
	if q.Tag != "" {
		where = append(where, `exists (select 1 from media_item_tag mt join tags t on t.id = mt.tag_id
			where mt.media_item_id = m.id and lower(t.name) = lower(?))`)
		args = append(args, q.Tag)
	}
	if q.NoCreator {
		where = append(where, "not exists (select 1 from creator_media_item cm where cm.media_item_id = m.id)")
	}
	if len(q.IDs) > 0 {
		where = append(where, "m.id in (?)")
		args = append(args, db.In(q.IDs))
	}
	if q.NoTags {
		where = append(where, "not exists (select 1 from media_item_tag mt where mt.media_item_id = m.id)")
	}
	filter := strings.Join(where, " and ")

	total, err := db.SelectOne[int](ctx, "select count(*) from media_items m where "+filter, args...)
	if err != nil {
		return nil, 0, err
	}

	limit := min(max(q.Limit, 1), 200)
	items, err := db.Select[OrganizeItem](ctx, `select m.id, m.library_id, m.path, m.kind, m.title, round(m.rating / 20.0)::int as rating, m.width, m.height, m.duration_ms, m.size,
			(select string_agg(c.name, ', ' order by c.name) from creator_media_item cm join creators c on c.id = cm.creator_id where cm.media_item_id = m.id) as creators,
			(select string_agg(t.name, ', ' order by t.name) from media_item_tag mt join tags t on t.id = mt.tag_id where mt.media_item_id = m.id) as tags,
			(select s.name from studios s where s.id = m.studio_id) as studio
		from media_items m where `+filter+` order by m.path limit ? offset ?`,
		append(args, limit, max(q.Offset, 0))...)

	return items, total, err
}

type NamedCount struct {
	Name    string  `json:"name"`
	Files   int     `json:"files"`
	Aliases *string `json:"aliases,omitempty"`
}

// OrganizeNames lists creators, tags or studios with how many general files use each.
func OrganizeNames(ctx context.Context, kind, search string, limit int) ([]NamedCount, error) {
	pattern := "%" + escapeLike(strings.ToLower(search)) + "%"
	limit = min(max(limit, 1), 500)
	switch kind {
	case "creators":
		return db.Select[NamedCount](ctx, `select c.name, count(m.id) as files,
				(select string_agg(a.alias, ', ') from creator_aliases a where a.creator_id = c.id) as aliases
			from creators c
			join creator_media_item cm on cm.creator_id = c.id
			join media_items m on m.id = cm.media_item_id and `+generalItem+`
			where lower(c.name) like ? or exists (select 1 from creator_aliases a where a.creator_id = c.id and lower(a.alias) like ?)
			group by c.id order by count(m.id) desc, c.name limit ?`, pattern, pattern, limit)
	case "tags":
		return db.Select[NamedCount](ctx, `select t.name, count(m.id) as files from tags t
			join media_item_tag mt on mt.tag_id = t.id
			join media_items m on m.id = mt.media_item_id and `+generalItem+`
			where lower(t.name) like ? group by t.id order by count(m.id) desc, t.name limit ?`, pattern, limit)
	case "studios":
		return db.Select[NamedCount](ctx, `select s.name, count(m.id) as files from studios s
			join media_items m on m.studio_id = s.id and `+generalItem+`
			where lower(s.name) like ? group by s.id order by count(m.id) desc, s.name limit ?`, pattern, limit)
	}

	return nil, fmt.Errorf("unknown kind %q: use creators, tags or studios", kind)
}

// GeneralItemIDs keeps only the ids of files the organizer may touch.
func GeneralItemIDs(ctx context.Context, ids []int64) ([]int64, error) {
	if len(ids) == 0 {
		return nil, nil
	}

	return db.Select[int64](ctx, "select m.id from media_items m where m.id in (?) and "+generalItem+" order by m.id", db.In(ids))
}

// MergeNames folds creators or tags into one, keeping every file link. A creator's old names stay
// on as aliases, so a merge never loses how something was found. Into may be a brand-new name,
// which makes this a rename too.
func MergeNames(ctx context.Context, kind string, from []string, into string) (int, error) {
	into = strings.TrimSpace(into)
	if into == "" {
		return 0, errors.New("into needs a name")
	}
	table, pivot, column := "", "", ""
	switch kind {
	case "creators":
		table, pivot, column = "creators", "creator_media_item", "creator_id"
	case "tags":
		table, pivot, column = "tags", "media_item_tag", "tag_id"
	default:
		return 0, fmt.Errorf("unknown kind %q: use creators or tags", kind)
	}

	merged := 0
	err := db.Transaction(ctx, func(ctx context.Context) error {
		target, err := namedIDs(ctx, table, []string{into})
		if err != nil {
			return err
		}
		lowered := make([]any, 0, len(from))
		for _, name := range from {
			lowered = append(lowered, strings.ToLower(strings.TrimSpace(name)))
		}
		sources, err := db.Select[struct {
			ID   int64
			Name string
		}](ctx, "select id, name from "+table+" where lower(name) in (?) and id <> ?", db.In(lowered), target[0])
		if err != nil {
			return err
		}

		for _, source := range sources {
			if _, err := db.Exec(ctx, "insert into "+pivot+" (media_item_id, "+column+") select media_item_id, ? from "+pivot+" where "+column+" = ? on conflict do nothing", target[0], source.ID); err != nil {
				return err
			}
			if kind == "creators" {
				if _, err := db.Exec(ctx, `insert into creator_aliases (creator_id, alias)
					select ?::bigint, alias from creator_aliases where creator_id = ? union select ?::bigint, ?
					on conflict do nothing`, target[0], source.ID, target[0], source.Name); err != nil {
					return err
				}
				if _, err := db.Exec(ctx, "delete from creator_aliases where creator_id = ? and lower(alias) = lower(?)", target[0], into); err != nil {
					return err
				}
			}
			if _, err := db.Exec(ctx, "delete from "+table+" where id = ?", source.ID); err != nil {
				return err
			}
			merged++
		}

		return nil
	})

	return merged, err
}

type MoveResult struct {
	Batch   string   `json:"batch"`
	Moved   int      `json:"moved"`
	Skipped []string `json:"skipped,omitempty"`
}

// MoveFiles moves files into a folder of their own library, recording each move so the batch
// can be undone. Files never overwrite one another.
func MoveFiles(ctx context.Context, ids []int64, folder string) (MoveResult, error) {
	result := MoveResult{Batch: newBatch()}
	folder = cleanFolder(folder)
	if folder == "" || strings.HasPrefix(folder, ".") || strings.HasPrefix(path.Base(folder), ".") {
		return result, errors.New("folder must be a path inside the library, such as \"Ana Rose/Beach 2024\"")
	}

	ids, err := GeneralItemIDs(ctx, ids)
	if err != nil {
		return result, err
	}
	items, err := model.Query[models.MediaItem]().With("library").WhereIn("id", ids).OrderBy("id").Get(ctx)
	if err != nil {
		return result, err
	}

	for i := range items {
		item := &items[i]
		target := path.Join(folder, path.Base(filepath.ToSlash(item.Path)))
		from := item.Path
		if target == from {
			continue
		}
		if reason := relocate(ctx, item, target); reason != "" {
			result.Skipped = append(result.Skipped, from+": "+reason)
			continue
		}
		if err := db.Table("file_moves").Insert(ctx, db.Values{
			"batch": result.Batch, "media_item_id": item.ID, "from_path": from, "to_path": target,
		}); err != nil {
			return result, err
		}
		result.Moved++
	}

	return result, nil
}

// UndoMoves puts a batch of moved files back where they were, newest first.
func UndoMoves(ctx context.Context, batch string) (MoveResult, error) {
	result := MoveResult{Batch: batch}
	moves, err := db.Select[struct {
		ID          int64
		MediaItemID int64
		FromPath    string
		ToPath      string
	}](ctx, "select id, media_item_id, from_path, to_path from file_moves where batch = ? and undone_at is null order by id desc", batch)
	if err != nil {
		return result, err
	}
	if len(moves) == 0 {
		return result, fmt.Errorf("no moves to undo in batch %s", batch)
	}

	for _, move := range moves {
		item, err := model.Query[models.MediaItem]().With("library").Find(ctx, move.MediaItemID)
		if err != nil {
			return result, err
		}
		if item.Path != move.ToPath {
			result.Skipped = append(result.Skipped, move.ToPath+": it has moved again since")
			continue
		}
		if reason := relocate(ctx, &item, move.FromPath); reason != "" {
			result.Skipped = append(result.Skipped, move.ToPath+": "+reason)
			continue
		}
		if _, err := db.Exec(ctx, "update file_moves set undone_at = now() where id = ?", move.ID); err != nil {
			return result, err
		}
		result.Moved++
	}

	return result, nil
}

func relocate(ctx context.Context, item *models.MediaItem, target string) string {
	if item.TrashedAt != nil {
		return "it is in the trash"
	}
	taken, err := db.Table("media_items").WhereEq("library_id", item.LibraryID).WhereEq("path", target).Exists(ctx)
	if err != nil {
		return err.Error()
	}
	destination := filepath.Join(item.Library.Path, filepath.FromSlash(target))
	if _, err := os.Lstat(destination); taken || err == nil {
		return "a file with that name is already there"
	}
	if err := moveFile(filepath.Join(item.Library.Path, filepath.FromSlash(item.Path)), destination); err != nil {
		if errors.Is(err, fs.ErrNotExist) {
			return "the file is missing on disk"
		}
		return err.Error()
	}
	item.Path = target
	if err := model.Save(ctx, item); err != nil {
		return err.Error()
	}

	return ""
}

func generalLibrary(ctx context.Context, id int64) (models.Library, error) {
	library, err := model.Query[models.Library]().WhereEq("kind", models.LibraryGeneral).Find(ctx, id)
	if db.IsNotFound(err) {
		return library, fmt.Errorf("no library %d", id)
	}

	return library, err
}

// cleanFolder turns a folder from outside into a tidy relative path, refusing escapes upward.
func cleanFolder(folder string) string {
	folder = path.Clean("/" + strings.Trim(strings.ReplaceAll(folder, "\\", "/"), "/"))

	return strings.TrimPrefix(folder, "/")
}

func newBatch() string {
	buf := make([]byte, 8)
	_, _ = rand.Read(buf)

	return hex.EncodeToString(buf)
}

// RemoveCreators unlinks creators from files, matching names in any case.
func RemoveCreators(ctx context.Context, ids []int64, names []string) error {
	if len(ids) == 0 || len(names) == 0 {
		return nil
	}
	lowered := make([]any, len(names))
	for i, name := range names {
		lowered[i] = strings.ToLower(strings.TrimSpace(name))
	}
	_, err := db.Exec(ctx, `delete from creator_media_item where media_item_id in (?)
		and creator_id in (select id from creators where lower(name) in (?))`, db.In(ids), db.In(lowered))

	return err
}

// TrashedGeneralItemIDs keeps only trashed files from general libraries, for restoring.
func TrashedGeneralItemIDs(ctx context.Context, ids []int64) ([]int64, error) {
	if len(ids) == 0 {
		return nil, nil
	}

	return db.Select[int64](ctx, `select m.id from media_items m
		where m.id in (?) and m.trashed_at is not null
			and exists (select 1 from libraries gl where gl.id = m.library_id and gl.kind = 'general')`, db.In(ids))
}
