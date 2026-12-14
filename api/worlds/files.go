package worlds

import (
	"os"
	"path/filepath"
	"strings"
)

func isTransientName(name string) bool {
	return strings.HasPrefix(name, ".") ||
		strings.HasSuffix(name, ".tmp") ||
		strings.HasSuffix(name, ".old")
}

func ValidName(slug string) bool {
	return slug != "" && !strings.ContainsAny(slug, "/\\.")
}

func Resolve(slug string) (worldDir string, ok bool) {
	if !ValidName(slug) {
		return "", false
	}
	root := dataDir()
	if fi, err := os.Stat(filepath.Join(root, slug, "catalog.json")); isCatalog(fi, err) {
		return filepath.Join(root, slug), true
	}
	ages, err := os.ReadDir(root)
	if err != nil {
		return "", false
	}
	for _, a := range ages {
		if !a.IsDir() || isTransientName(a.Name()) {
			continue
		}
		wd := filepath.Join(root, a.Name(), slug)
		if fi, err := os.Stat(filepath.Join(wd, "catalog.json")); isCatalog(fi, err) {
			return wd, true
		}
	}
	return "", false
}

func isCatalog(fi os.FileInfo, err error) bool {
	return err == nil && !fi.IsDir() && fi.Size() > 0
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
