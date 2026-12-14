package actions

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"os"
	"path"
	"path/filepath"
	"slices"
	"strings"
	"time"

	"go.laravel.com/db"
	"go.laravel.com/httpclient"
	"go.laravel.com/model"

	"app/models"
)

var (
	ErrWhisparrNotSet     = errors.New("whisparr isn't connected yet")
	ErrWhisparrOutside    = errors.New("that file isn't inside the folder Velvet shares with Whisparr")
	ErrWhisparrNotFound   = errors.New("whisparr couldn't find that any more")
	ErrWhisparrHomemade   = errors.New("whisparr can only save into a general library")
	ErrWhisparrIncomplete = errors.New("choose a library, root folder and quality profile first")
)

// LoadWhisparr returns the saved connection, or ErrWhisparrNotSet.
func LoadWhisparr(ctx context.Context) (models.WhisparrSettings, error) {
	settings, err := model.Query[models.WhisparrSettings]().OrderBy("id").First(ctx)
	if errors.Is(err, sql.ErrNoRows) {
		return settings, ErrWhisparrNotSet
	}

	return settings, err
}

func whisparr(settings models.WhisparrSettings) *httpclient.Client {
	return httpclient.BaseURL(strings.TrimRight(settings.URL, "/")+"/api/v3").
		Header("X-Api-Key", settings.APIKey.Value).
		AcceptJSON().
		Timeout(15 * time.Second).
		EnsureSuccessful()
}

type WhisparrStatus struct {
	Version string `json:"version"`
}

type WhisparrRootFolder struct {
	ID   int    `json:"id"`
	Path string `json:"path"`
}

type WhisparrProfile struct {
	ID   int    `json:"id"`
	Name string `json:"name"`
}

// WhisparrConnection is what the settings page shows once Velvet can reach Whisparr.
type WhisparrConnection struct {
	Version         string               `json:"version"`
	RootFolders     []WhisparrRootFolder `json:"root_folders"`
	QualityProfiles []WhisparrProfile    `json:"quality_profiles"`
	Error           string               `json:"error,omitempty"`
}

func CheckWhisparr(ctx context.Context, settings models.WhisparrSettings) WhisparrConnection {
	client := whisparr(settings).Timeout(5 * time.Second)

	status, err := client.GetJSON[WhisparrStatus](ctx, "/system/status")
	if err != nil {
		return WhisparrConnection{Error: describeWhisparrError(err)}
	}
	folders, err := client.GetJSON[[]WhisparrRootFolder](ctx, "/rootfolder")
	if err != nil {
		return WhisparrConnection{Error: describeWhisparrError(err)}
	}
	profiles, err := client.GetJSON[[]WhisparrProfile](ctx, "/qualityprofile")
	if err != nil {
		return WhisparrConnection{Error: describeWhisparrError(err)}
	}

	return WhisparrConnection{Version: status.Version, RootFolders: folders, QualityProfiles: profiles}
}

func describeWhisparrError(err error) string {
	var status *httpclient.StatusError
	if errors.As(err, &status) && status.Response.Status == 401 {
		return "Whisparr turned down the API key."
	}
	var connection *httpclient.ConnectionError
	if errors.As(err, &connection) {
		return "Velvet couldn't reach Whisparr at that address."
	}

	return "Whisparr answered with something Velvet didn't understand."
}

// WhisparrResult is one scene or performer from Whisparr's search, flattened for the page.
type WhisparrResult struct {
	ForeignID string   `json:"foreign_id"`
	Title     string   `json:"title"`
	Subtitle  string   `json:"subtitle"`
	Image     string   `json:"image"`
	Date      string   `json:"date,omitempty"`
	People    []string `json:"people,omitempty"`
	Added     bool     `json:"added"`
}

type whisparrImage struct {
	CoverType string `json:"coverType"`
	RemoteURL string `json:"remoteUrl"`
}

type whisparrCredit struct {
	Type      string `json:"type"`
	Performer struct {
		Name string `json:"name"`
	} `json:"performer"`
}

type whisparrSearchHit struct {
	ForeignID string         `json:"foreignId"`
	Movie     map[string]any `json:"movie"`
	Performer map[string]any `json:"performer"`
	Studio    map[string]any `json:"studio"`
}

// SearchWhisparr looks up new scenes, performers or studios (kind "scene", "performer" or "studio").
func SearchWhisparr(ctx context.Context, settings models.WhisparrSettings, kind, term string) ([]WhisparrResult, error) {
	hits, err := searchWhisparr(ctx, settings, kind, term)
	if err != nil {
		return nil, err
	}

	results := make([]WhisparrResult, 0, len(hits))
	for _, hit := range hits {
		if result, ok := flatten(kind, hit); ok {
			results = append(results, result)
		}
	}

	return results, nil
}

func searchWhisparr(ctx context.Context, settings models.WhisparrSettings, kind, term string) ([]whisparrSearchHit, error) {
	if kind != "performer" && kind != "studio" {
		kind = "scene"
	}

	return whisparr(settings).QueryParam("term", term).GetJSON[[]whisparrSearchHit](ctx, "/search/"+kind)
}

func flatten(kind string, hit whisparrSearchHit) (WhisparrResult, bool) {
	text := func(values map[string]any, key string) string {
		value, _ := values[key].(string)
		return value
	}
	image := func(values map[string]any, preferred string) string {
		if poster := text(values, "remotePoster"); poster != "" {
			return poster
		}
		images, _ := values["images"].([]any)
		for _, raw := range images {
			if entry, ok := raw.(map[string]any); ok && (preferred == "" || text(entry, "coverType") == preferred) {
				return text(entry, "remoteUrl")
			}
		}
		return ""
	}
	added := func(values map[string]any) bool {
		id, _ := values["id"].(float64)
		return id > 0
	}

	if kind == "performer" {
		if hit.Performer == nil {
			return WhisparrResult{}, false
		}
		scenes, _ := hit.Performer["sceneCount"].(float64)
		subtitle := ""
		if scenes > 0 {
			subtitle = fmt.Sprintf("%.0f scenes", scenes)
		}
		return WhisparrResult{
			ForeignID: hit.ForeignID, Title: text(hit.Performer, "fullName"), Subtitle: subtitle,
			Image: image(hit.Performer, "headshot"), Added: added(hit.Performer),
		}, true
	}

	if kind == "studio" {
		if hit.Studio == nil {
			return WhisparrResult{}, false
		}
		subtitle := text(hit.Studio, "network")
		if scenes, _ := hit.Studio["totalSceneCount"].(float64); scenes > 0 {
			subtitle = strings.TrimPrefix(subtitle+fmt.Sprintf(" · %.0f scenes", scenes), " · ")
		}
		return WhisparrResult{
			ForeignID: hit.ForeignID, Title: text(hit.Studio, "title"), Subtitle: subtitle,
			Image: image(hit.Studio, ""), Added: added(hit.Studio),
		}, true
	}

	if hit.Movie == nil {
		return WhisparrResult{}, false
	}
	var people []string
	credits, _ := hit.Movie["credits"].([]any)
	for _, raw := range credits {
		if credit, ok := raw.(map[string]any); ok && !strings.EqualFold(text(credit, "type"), "crew") {
			if performer, ok := credit["performer"].(map[string]any); ok && text(performer, "name") != "" {
				people = append(people, text(performer, "name"))
			}
		}
	}
	date := text(hit.Movie, "releaseDate")
	if len(date) >= 10 {
		date = date[:10]
	}

	return WhisparrResult{
		ForeignID: hit.ForeignID, Title: text(hit.Movie, "title"), Subtitle: text(hit.Movie, "studioTitle"),
		Image: image(hit.Movie, ""), Date: date, People: people, Added: added(hit.Movie),
	}, true
}

// RequestFromWhisparr adds a scene (searching for it straight away), or a performer or studio
// (watching for their scenes) to Whisparr, saving into the root folder Velvet shares with it.
func RequestFromWhisparr(ctx context.Context, settings models.WhisparrSettings, kind, foreignID, term string) error {
	if settings.RootFolder == "" || settings.QualityProfileID == nil {
		return ErrWhisparrIncomplete
	}

	searchTerm := term
	if kind == "scene" {
		searchTerm = "stash:" + foreignID
	}
	hits, err := searchWhisparr(ctx, settings, kind, searchTerm)
	if err != nil {
		return err
	}
	index := slices.IndexFunc(hits, func(hit whisparrSearchHit) bool { return hit.ForeignID == foreignID })
	if index < 0 {
		return ErrWhisparrNotFound
	}
	hit := hits[index]

	client := whisparr(settings)
	if kind == "performer" {
		performer := hit.Performer
		performer["monitored"] = true
		performer["moviesMonitored"] = true
		performer["searchOnAdd"] = true
		performer["rootFolderPath"] = settings.RootFolder
		performer["qualityProfileId"] = *settings.QualityProfileID
		_, err = client.JSON(performer).Post(ctx, "/performer")

		return err
	}
	if kind == "studio" {
		studio := hit.Studio
		studio["monitored"] = true
		studio["moviesMonitored"] = true
		studio["searchOnAdd"] = true
		studio["rootFolderPath"] = settings.RootFolder
		studio["qualityProfileId"] = *settings.QualityProfileID
		_, err = client.JSON(studio).Post(ctx, "/studio")

		return err
	}

	scene := hit.Movie
	scene["monitored"] = true
	scene["rootFolderPath"] = settings.RootFolder
	scene["qualityProfileId"] = *settings.QualityProfileID
	scene["addOptions"] = map[string]any{"searchForMovie": true, "monitor": "movieOnly", "addMethod": "manual"}
	_, err = client.JSON(scene).Post(ctx, "/movie")

	return err
}

// WhisparrDownload is one entry in Whisparr's download queue.
type WhisparrDownload struct {
	Title    string  `json:"title"`
	Status   string  `json:"status"`
	Size     float64 `json:"size"`
	Left     float64 `json:"sizeleft"`
	TimeLeft string  `json:"timeleft"`
	Error    string  `json:"errorMessage"`
}

func WhisparrQueue(ctx context.Context, settings models.WhisparrSettings) ([]WhisparrDownload, error) {
	page, err := whisparr(settings).Timeout(5*time.Second).QueryParam("pageSize", "50").GetJSON[struct {
		Records []WhisparrDownload `json:"records"`
	}](ctx, "/queue")

	return page.Records, err
}

// WhisparrPath turns a path as Whisparr sees it into a library and a path relative to that
// library's root.
func WhisparrPath(ctx context.Context, settings models.WhisparrSettings, whisparrPath string) (models.Library, string, error) {
	if settings.LibraryID == nil {
		return models.Library{}, "", ErrWhisparrIncomplete
	}
	library, err := model.Find[models.Library](ctx, *settings.LibraryID)
	if err != nil {
		return library, "", err
	}
	if library.Kind != models.LibraryGeneral {
		return library, "", ErrWhisparrHomemade
	}

	// Whisparr may run on another system, so its paths are compared with forward slashes.
	root := strings.TrimRight(filepath.ToSlash(settings.RootFolder), "/")
	given := path.Clean(filepath.ToSlash(whisparrPath))
	inside, ok := strings.CutPrefix(given, root+"/")
	if root == "" || !ok || inside == "" || strings.HasPrefix(inside, "../") {
		return library, "", ErrWhisparrOutside
	}

	return library, filepath.Join(filepath.FromSlash(settings.LibraryFolder), filepath.FromSlash(inside)), nil
}

type whisparrScene struct {
	Title       string           `json:"title"`
	Overview    string           `json:"overview"`
	ReleaseDate string           `json:"releaseDate"`
	StudioTitle string           `json:"studioTitle"`
	Credits     []whisparrCredit `json:"credits"`
}

// ImportWhisparrDownload records a file Whisparr just finished, fills in its title, date,
// studio and performers from Whisparr, and folds any copies it replaced into it. It returns the
// item to process.
func ImportWhisparrDownload(ctx context.Context, settings models.WhisparrSettings, whisparrPath string, sceneID int, replaced []string) (int64, error) {
	library, relative, err := WhisparrPath(ctx, settings, whisparrPath)
	if err != nil {
		return 0, err
	}

	info, err := os.Stat(filepath.Join(library.Path, relative))
	if err != nil {
		return 0, fmt.Errorf("whisparr download: %w", err)
	}
	kind, ok := mediaKinds[strings.ToLower(filepath.Ext(relative))]
	if !ok {
		return 0, ErrUnsupportedUpload
	}

	var existing *models.MediaItem
	if found, err := model.Query[models.MediaItem]().WhereEq("library_id", library.ID).WhereEq("path", relative).First(ctx); err == nil {
		existing = &found
	} else if !errors.Is(err, sql.ErrNoRows) {
		return 0, err
	}
	id, _, err := recordFile(ctx, &library, existing, relative, kind, info)
	if err != nil {
		return 0, err
	}

	if sceneID > 0 {
		scene, err := whisparr(settings).GetJSON[whisparrScene](ctx, fmt.Sprintf("/movie/%d", sceneID))
		if err != nil {
			return id, fmt.Errorf("read scene from whisparr: %w", err)
		}
		if err := describeFromWhisparr(ctx, id, scene); err != nil {
			return id, err
		}
	}

	var oldIDs []int64
	for _, old := range replaced {
		if _, oldPath, err := WhisparrPath(ctx, settings, old); err == nil {
			if oldID, err := db.Table("media_items").WhereEq("library_id", library.ID).WhereEq("path", oldPath).Value[int64](ctx, "id"); err == nil && oldID != id {
				oldIDs = append(oldIDs, oldID)
			}
		}
	}
	if len(oldIDs) > 0 {
		if err := KeepDuplicate(ctx, id, oldIDs); err != nil {
			return id, err
		}
	}

	return id, nil
}

func describeFromWhisparr(ctx context.Context, id int64, scene whisparrScene) error {
	item, err := model.Find[models.MediaItem](ctx, id)
	if err != nil {
		return err
	}

	var performers []string
	for _, credit := range scene.Credits {
		if !strings.EqualFold(credit.Type, "crew") && credit.Performer.Name != "" {
			performers = append(performers, credit.Performer.Name)
		}
	}
	creators, err := namedIDs(ctx, "creators", performers)
	if err != nil {
		return err
	}
	studio, err := studioID(ctx, scene.StudioTitle)
	if err != nil {
		return err
	}

	item.Title = cmpOr(item.Title, trimmedOrNil(scene.Title))
	item.Details = cmpOr(item.Details, trimmedOrNil(scene.Overview))
	item.StudioID = cmpOr(item.StudioID, studio)
	if released, err := time.Parse(time.DateOnly, firstN(scene.ReleaseDate, 10)); err == nil && item.Date == nil {
		item.Date = &released
	}
	if err := model.Save(ctx, &item); err != nil {
		return err
	}
	for _, creator := range creators {
		_, err := db.Exec(ctx, "insert into creator_media_item (media_item_id, creator_id) values (?, ?) on conflict do nothing", id, creator)
		if err != nil {
			return err
		}
	}

	return nil
}

func firstN(text string, n int) string {
	if len(text) > n {
		return text[:n]
	}

	return text
}

// RenameWhisparrFiles follows files Whisparr renamed, so they keep their tags and history.
func RenameWhisparrFiles(ctx context.Context, settings models.WhisparrSettings, moves map[string]string) error {
	for from, to := range moves {
		library, oldPath, err := WhisparrPath(ctx, settings, from)
		if err != nil {
			continue
		}
		_, newPath, err := WhisparrPath(ctx, settings, to)
		if err != nil {
			continue
		}
		_, err = db.Table("media_items").WhereEq("library_id", library.ID).WhereEq("path", oldPath).
			Update(ctx, db.Values{"path": newPath, "missing_at": nil})
		if err != nil {
			return err
		}
	}

	return nil
}

// WhisparrImport is a file Whisparr finished importing, read back from its history.
type WhisparrImport struct {
	Path    string
	SceneID int
	At      time.Time
}

// WhisparrImportsSince reads Whisparr's history for imports after since, oldest first. It is
// the fallback for webhooks that never arrive.
func WhisparrImportsSince(ctx context.Context, settings models.WhisparrSettings, since time.Time) ([]WhisparrImport, error) {
	records, err := whisparr(settings).
		QueryParam("date", since.UTC().Format(time.RFC3339)).
		QueryParam("eventType", "downloadFolderImported").
		GetJSON[[]struct {
		MovieID int               `json:"movieId"`
		Date    time.Time         `json:"date"`
		Data    map[string]string `json:"data"`
	}](ctx, "/history/since")
	if err != nil {
		return nil, err
	}

	var imports []WhisparrImport
	for _, record := range records {
		path := record.Data["importedPath"]
		if path == "" {
			path = record.Data["ImportedPath"]
		}
		if path != "" {
			imports = append(imports, WhisparrImport{Path: path, SceneID: record.MovieID, At: record.Date})
		}
	}
	slices.SortFunc(imports, func(a, b WhisparrImport) int { return a.At.Compare(b.At) })

	return imports, nil
}
