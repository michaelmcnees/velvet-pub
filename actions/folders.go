package actions

import (
	"context"
	"os"
	"path/filepath"
	"strings"

	"go.laravel.com/model"

	"app/models"
)

// ResolveMediaFolder accepts a path inside the media root, given either absolute or relative to it,
// and returns its real absolute path, or a message explaining why it can't be used.
func ResolveMediaFolder(root, input string) (string, string) {
	realRoot, err := filepath.EvalSymlinks(root)
	if err != nil {
		return "", "The media folder isn't available. Check that it's mounted."
	}

	candidate := input
	if !filepath.IsAbs(candidate) {
		candidate = filepath.Join(root, candidate)
	}

	real, err := filepath.EvalSymlinks(filepath.Clean(candidate))
	if err != nil {
		return "", "That folder doesn't exist."
	}

	relative, err := filepath.Rel(realRoot, real)
	if err != nil || relative == ".." || strings.HasPrefix(relative, ".."+string(filepath.Separator)) {
		return "", "Libraries must live inside " + root + "."
	}

	info, err := os.Stat(real)
	if err != nil || !info.IsDir() {
		return "", "That path isn't a folder."
	}

	return real, ""
}

// CreateMediaFolder makes a new folder inside a folder of the media root and returns its real path.
func CreateMediaFolder(root, parent, name string) (string, string) {
	name = strings.TrimSpace(name)
	if name == "" || name == "." || name == ".." || strings.ContainsAny(name, `/\`) || isHidden(name) {
		return "", "Use a plain folder name, without slashes or a leading dot."
	}

	base, problem := ResolveMediaFolder(root, parent)
	if problem != "" {
		return "", problem
	}

	path := filepath.Join(base, name)
	if err := os.Mkdir(path, 0o775); err != nil {
		if os.IsExist(err) {
			return "", "A folder with that name is already here."
		}
		return "", "Velvet couldn't create the folder. Check that the media volume is writable."
	}

	return path, ""
}

// FolderOverlap explains why a folder can't join Velvet when a library already covers it, or it
// would cover one, since the same files would then be listed twice. It returns "" when it's free.
func FolderOverlap(ctx context.Context, path string) string {
	libraries, err := model.Query[models.Library]().Get(ctx)
	if err != nil {
		return "Velvet couldn't check its libraries. Try again."
	}
	inside := func(child, parent string) bool {
		relative, err := filepath.Rel(parent, child)
		return err == nil && relative != ".." && !strings.HasPrefix(relative, ".."+string(filepath.Separator))
	}
	for _, library := range libraries {
		switch {
		case library.Path == path:
			return library.Name + " already uses this folder."
		case inside(path, library.Path):
			return "This folder is already inside " + library.Name + "."
		case inside(library.Path, path):
			return "This folder holds " + library.Name + "'s folder, so its files would be listed twice."
		}
	}

	return ""
}
