package worlds

import (
	"encoding/json"
	"os"
	"path/filepath"
	"sort"
	"strconv"
	"sync"
)

type worldEntry struct{ age, slug, ageDir string }

type catalog struct {
	Schema    string `json:"schema"`
	WorldName string `json:"world_name"`
	Universe  string `json:"universe"`
	Seeds     struct {
		Seed         *string `json:"seed"`
		HistorySeed  *string `json:"history_seed"`
		NameSeed     *string `json:"name_seed"`
		CreatureSeed *string `json:"creature_seed"`
	} `json:"seeds"`
	Params struct {
		DFVersion   string `json:"df_version"`
		PresetTitle string `json:"preset_title"`
		Dimensions  string `json:"dimensions"`
		EndYear     *int   `json:"end_year"`
		CivNumber   *int   `json:"civ_number"`
		SiteCap     *int   `json:"site_cap"`
	} `json:"params"`
	Population struct {
		World  *int           `json:"world"`
		ByRace map[string]int `json:"by_race"`
	} `json:"population"`
	Sites struct {
		Count   *int              `json:"count"`
		Types   map[string]int    `json:"types"`
		Notable []json.RawMessage `json:"notable"`
	} `json:"sites"`
	Civs []json.RawMessage `json:"civs"`
}

func dataDir() string {
	if d := os.Getenv("DATA_DIR"); d != "" {
		return d
	}
	return "/data"
}

func List() []map[string]interface{} {
	entries, err := findWorlds(dataDir())
	if err != nil {
		return []map[string]interface{}{}
	}
	worlds := loadWorlds(entries)
	sortWorlds(worlds)
	return worlds
}

func findWorlds(dir string) ([]worldEntry, error) {
	ages, err := os.ReadDir(dir)
	if err != nil {
		return nil, err
	}
	var entries []worldEntry
	for _, a := range ages {
		if !a.IsDir() {
			continue
		}
		age := a.Name()
		ageDir := filepath.Join(dir, age)
		worlds, err := os.ReadDir(ageDir)
		if err != nil {
			continue
		}
		for _, e := range worlds {
			if !e.IsDir() {
				continue
			}
			entries = append(entries, worldEntry{age: age, slug: e.Name(), ageDir: ageDir})
		}
	}
	return entries, nil
}

func loadWorlds(entries []worldEntry) []map[string]interface{} {
	const workers = 20
	out := make([]map[string]interface{}, len(entries))
	var wg sync.WaitGroup
	sem := make(chan struct{}, workers)
	for i, e := range entries {
		wg.Add(1)
		sem <- struct{}{}
		go func(i int, e worldEntry) {
			defer wg.Done()
			defer func() { <-sem }()
			out[i] = loadWorld(e)
		}(i, e)
	}
	wg.Wait()

	compact := out[:0]
	for _, w := range out {
		if w != nil {
			compact = append(compact, w)
		}
	}
	return compact
}

func loadWorld(e worldEntry) map[string]interface{} {
	data, err := os.ReadFile(filepath.Join(e.ageDir, e.slug, "catalog.json"))
	if err != nil {
		return nil
	}
	var c catalog
	if err := json.Unmarshal(data, &c); err != nil {
		return nil
	}
	return map[string]interface{}{
		"slug":        e.slug,
		"age":         e.age,
		"world_name":  c.WorldName,
		"preset":      c.Params.PresetTitle,
		"dimensions":  c.Params.Dimensions,
		"end_year":    c.Params.EndYear,
		"sites":       c.Sites.Count,
		"civs":        len(c.Civs),
		"population":  c.Population.World,
		"has_legends": hasLegends(e.ageDir, e.slug),
		"has_map":     hasMap(e.ageDir, e.slug),
	}
}

func sortWorlds(worlds []map[string]interface{}) {
	sort.Slice(worlds, func(i, j int) bool {
		ai, aj := stringVal(worlds[i]["age"]), stringVal(worlds[j]["age"])
		if ai != aj {
			return ageLess(ai, aj)
		}
		pi, pj := intVal(worlds[i]["population"]), intVal(worlds[j]["population"])
		if pi != pj {
			return pi > pj
		}
		return stringVal(worlds[i]["world_name"]) < stringVal(worlds[j]["world_name"])
	})
}

func ageLess(a, b string) bool {
	na, errA := strconv.Atoi(a)
	nb, errB := strconv.Atoi(b)
	if errA == nil && errB == nil {
		return na < nb
	}
	return a < b
}

func hasLegends(dir, slug string) bool {
	for _, name := range []string{"legends_plus.xml", "legends.xml"} {
		if fi, err := os.Stat(filepath.Join(dir, slug, name)); err == nil && fi.Size() > 0 {
			return true
		}
	}
	return false
}

func hasMap(dir, slug string) bool {
	_, _, ok := MapFile(filepath.Join(dir, slug))
	return ok
}

func intVal(v interface{}) int {
	if n, ok := v.(*int); ok && n != nil {
		return *n
	}
	return 0
}

func stringVal(v interface{}) string {
	if s, ok := v.(string); ok {
		return s
	}
	return ""
}
