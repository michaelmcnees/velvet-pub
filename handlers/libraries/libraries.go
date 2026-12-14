package libraries

import (
	"os"
	"path/filepath"
	"strings"

	"go.laravel.com/auth"
	"go.laravel.com/inertia"
	"go.laravel.com/model"
	"go.laravel.com/queue"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/actions"
	"app/jobs"
	"app/models"
	"app/services"
)

type NewLibrary struct {
	Name       string             `json:"name"`
	Path       string             `json:"path"`
	Kind       models.LibraryKind `json:"kind"`
	FolderRule models.FolderRule  `json:"folder_rule"`
}

func (f *NewLibrary) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.Name, rule.Required, rule.Max(255)),
		rule.Field(&f.Path, rule.Required, rule.Max(1024)),
		rule.Field(&f.Kind, rule.Required, rule.In(models.LibraryGeneral, models.LibraryHomemade)),
		rule.Field(&f.FolderRule, rule.Required, folderRules),
	)
}

var folderRules = rule.In(models.FolderRuleNone, models.FolderRuleCreator, models.FolderRuleCreatorShoot)

type LibrarySettings struct {
	Name       string            `json:"name"`
	FolderRule models.FolderRule `json:"folder_rule"`
}

func (f *LibrarySettings) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.Name, rule.Required, rule.Max(255)),
		rule.Field(&f.FolderRule, rule.Required, folderRules),
	)
}

func Index(r *web.Request) *web.Response {
	if err := auth.Authorize(r, models.ManageLibraries()); err != nil {
		return web.Fail(err)
	}

	libraries, err := model.Query[models.Library]().WhereNull("parent_id").WithCount("items").
		WithQuery("folders", func(q *model.Builder[models.Library]) *model.Builder[models.Library] {
			return q.WithCount("items").OrderBy("path")
		}).
		OrderBy("name").OrderBy("id").Get(r)
	if err != nil {
		return web.Fail(err)
	}

	return inertia.Render("Libraries/Index", inertia.Props{"libraries": libraries})
}

type Browse struct {
	In string `json:"in"`
	// To names the library the chosen folder will join, instead of starting a new library.
	To int64 `json:"to"`
}

type Folder struct {
	Name    string  `json:"name"`
	Path    string  `json:"path"`
	Library *string `json:"library"`
}

type Location struct {
	Path    string   `json:"path"`
	Parent  *string  `json:"parent"`
	Library *string  `json:"library"`
	Folders []Folder `json:"folders"`
}

func Create(r *web.Request) *web.Response {
	if err := auth.Authorize(r, models.ManageLibraries()); err != nil {
		return web.Fail(err)
	}

	query, err := r.Query[Browse]()
	if err != nil {
		return web.Fail(err)
	}

	root := services.From(r).Media.Root
	location, err := browse(r, root, query.In)
	if err != nil {
		return web.Fail(err)
	}

	props := inertia.Props{"root": root, "browse": location, "target": nil}
	if query.To != 0 {
		target, err := model.Query[models.Library]().WhereNull("parent_id").Find(r, query.To)
		if err != nil {
			return web.Fail(err)
		}
		props["target"] = target
	}

	return inertia.Render("Libraries/Create", props)
}

// browse lists the folders inside one folder of the media root, falling back to the root itself
// when the requested folder is missing or outside it.
func browse(r *web.Request, root, in string) (Location, error) {
	realRoot, err := filepath.EvalSymlinks(root)
	if err != nil {
		return Location{Folders: []Folder{}}, nil
	}

	current := realRoot
	if in != "" {
		if resolved, problem := actions.ResolveMediaFolder(root, in); problem == "" {
			current = resolved
		}
	}

	libraries, err := model.Query[models.Library]().Get(r)
	if err != nil {
		return Location{}, err
	}
	used := map[string]string{}
	for _, library := range libraries {
		used[library.Path] = library.Name
	}

	entries, err := os.ReadDir(current)
	if err != nil {
		return Location{}, err
	}

	location := Location{Path: relativeTo(realRoot, current), Library: libraryAt(used, current), Folders: []Folder{}}
	if current != realRoot {
		parent := relativeTo(realRoot, filepath.Dir(current))
		location.Parent = &parent
	}

	for _, entry := range entries {
		name := entry.Name()
		if strings.HasPrefix(name, ".") || name == "@eaDir" || name == "#recycle" {
			continue
		}

		full := filepath.Join(current, name)
		if info, err := os.Stat(full); err != nil || !info.IsDir() {
			continue
		}
		real, err := filepath.EvalSymlinks(full)
		if err != nil {
			continue
		}

		location.Folders = append(location.Folders, Folder{Name: name, Path: relativeTo(realRoot, full), Library: libraryAt(used, real)})
	}

	return location, nil
}

func relativeTo(root, path string) string {
	relative, err := filepath.Rel(root, path)
	if err != nil || relative == "." {
		return ""
	}

	return filepath.ToSlash(relative)
}

func libraryAt(used map[string]string, path string) *string {
	if name, ok := used[path]; ok {
		return &name
	}

	return nil
}

func Store(r *web.Request) *web.Response {
	if err := auth.Authorize(r, models.ManageLibraries()); err != nil {
		return web.Fail(err)
	}

	form, err := r.Validate[NewLibrary]()
	if err != nil {
		return web.Fail(err)
	}

	path, problem := actions.ResolveMediaFolder(services.From(r).Media.Root, form.Path)
	if problem != "" {
		return web.Invalid("path", problem)
	}

	if problem := actions.FolderOverlap(r, path); problem != "" {
		return web.Invalid("path", problem)
	}

	organizer := models.CurrentUser(r).ID
	library := models.Library{Name: form.Name, Path: path, Kind: form.Kind, FolderRule: form.FolderRule, OrganizerID: &organizer}
	if err := model.Create(r, &library); err != nil {
		return web.Fail(err)
	}

	if err := jobs.QueueScan(r, &library); err != nil {
		return web.Fail(err)
	}

	inertia.Flash(r, "status", library.Name+" was added and is being scanned.")

	return web.RedirectRoute("libraries.index")
}

func Update(r *web.Request) *web.Response {
	library, err := model.FromRoute[models.Library](r, "library")
	if err != nil {
		return web.Fail(err)
	}

	if err := auth.Authorize(r, models.ManageLibraries()); err != nil {
		return web.Fail(err)
	}

	form, err := r.Validate[LibrarySettings]()
	if err != nil {
		return web.Fail(err)
	}

	ruleChanged := library.FolderRule != form.FolderRule
	library.Name = form.Name
	library.FolderRule = form.FolderRule
	if ruleChanged {
		organizer := models.CurrentUser(r).ID
		library.OrganizerID = &organizer
	}
	if library.ParentID != nil {
		return web.Abort(404)
	}
	if err := model.Save(r, &library); err != nil {
		return web.Fail(err)
	}
	folders, err := model.Query[models.Library]().WhereEq("parent_id", library.ID).Get(r)
	if err != nil {
		return web.Fail(err)
	}
	for i := range folders {
		folders[i].Name, folders[i].FolderRule, folders[i].OrganizerID = library.Name, library.FolderRule, library.OrganizerID
		if err := model.Save(r, &folders[i]); err != nil {
			return web.Fail(err)
		}
	}

	status := library.Name + " was saved."
	if ruleChanged && library.FolderRule != models.FolderRuleNone {
		for _, each := range append([]models.Library{library}, folders...) {
			if _, err := queue.Dispatch(r, jobs.ApplyFolderRule{LibraryID: each.ID}); err != nil {
				return web.Fail(err)
			}
		}
		status = library.Name + " was saved. Its folders are being filed now."
	}
	inertia.Flash(r, "status", status)

	return web.Back()
}

func Destroy(r *web.Request) *web.Response {
	library, err := model.FromRoute[models.Library](r, "library")
	if err != nil {
		return web.Fail(err)
	}

	if err := auth.Authorize(r, models.ManageLibraries()); err != nil {
		return web.Fail(err)
	}

	if err := model.Delete(r, &library); err != nil {
		return web.Fail(err)
	}

	inertia.Flash(r, "status", library.Name+" was removed from Velvet. Its files were not touched.")

	return web.RedirectRoute("libraries.index")
}
