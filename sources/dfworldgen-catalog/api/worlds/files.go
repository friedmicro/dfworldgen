package worlds

import (
	"os"
	"path/filepath"
	"strings"
)

func Resolve(slug string) (worldDir, age string, ok bool) {
	root := dataDir()
	if fi, err := os.Stat(filepath.Join(root, slug, "catalog.json")); err == nil && !fi.IsDir() {
		return filepath.Join(root, slug), "", true
	}
	ages, err := os.ReadDir(root)
	if err != nil {
		return "", "", false
	}
	for _, a := range ages {
		if !a.IsDir() {
			continue
		}
		wd := filepath.Join(root, a.Name(), slug)
		if fi, err := os.Stat(filepath.Join(wd, "catalog.json")); err == nil && !fi.IsDir() {
			return wd, a.Name(), true
		}
	}
	return "", "", false
}

func ValidSlug(slug string) bool {
	if slug == "" || strings.ContainsAny(slug, "/\\.") {
		return false
	}
	_, _, ok := Resolve(slug)
	return ok
}

func Catalog(wd string) ([]byte, error) {
	return os.ReadFile(filepath.Join(wd, "catalog.json"))
}

func MapFile(wd string) (path, contentType string, ok bool) {
	for _, name := range []string{"world_map.png", "world_map.bmp"} {
		p := filepath.Join(wd, name)
		if fi, err := os.Stat(p); err == nil && fi.Size() > 0 {
			ct := "image/png"
			if strings.HasSuffix(name, ".bmp") {
				ct = "image/bmp"
			}
			return p, ct, true
		}
	}
	return "", "", false
}

func SaveFile(wd string) (path string, ok bool) {
	p := filepath.Join(wd, "save.tar.gz")
	if fi, err := os.Stat(p); err != nil || fi.Size() == 0 {
		return "", false
	}
	return p, true
}

func Delete(wd string) error {
	return os.RemoveAll(wd)
}
