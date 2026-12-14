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

type World struct {
	Age        string `json:"age"`
	Civs       int    `json:"civs"`
	Dimensions string `json:"dimensions"`
	EndYear    *int   `json:"end_year"`
	HasLegends bool   `json:"has_legends"`
	HasMap     bool   `json:"has_map"`
	Population *int   `json:"population"`
	Preset     string `json:"preset"`
	Sites      *int   `json:"sites"`
	Slug       string `json:"slug"`
	WorldName  string `json:"world_name"`
}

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

func List() ([]World, error) {
	entries, err := findWorlds(dataDir())
	if err != nil {
		return nil, err
	}
	worlds := loadWorlds(entries)
	sortWorlds(worlds)
	return worlds, nil
}

func findWorlds(dir string) ([]worldEntry, error) {
	ages, err := os.ReadDir(dir)
	if err != nil {
		return nil, err
	}
	var entries []worldEntry
	for _, a := range ages {
		if !a.IsDir() || isTransientName(a.Name()) {
			continue
		}
		age := a.Name()
		ageDir := filepath.Join(dir, age)
		worlds, err := os.ReadDir(ageDir)
		if err != nil {
			continue
		}
		for _, e := range worlds {
			if !e.IsDir() || isTransientName(e.Name()) {
				continue
			}
			entries = append(entries, worldEntry{age: age, slug: e.Name(), ageDir: ageDir})
		}
	}
	return entries, nil
}

func loadWorlds(entries []worldEntry) []World {
	const workers = 20
	out := make([]*World, len(entries))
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

	worlds := []World{}
	for _, w := range out {
		if w != nil {
			worlds = append(worlds, *w)
		}
	}
	return worlds
}

func loadWorld(e worldEntry) *World {
	data, err := os.ReadFile(filepath.Join(e.ageDir, e.slug, "catalog.json"))
	if err != nil {
		return nil
	}
	var c catalog
	if err := json.Unmarshal(data, &c); err != nil {
		return nil
	}
	return &World{
		Slug:       e.slug,
		Age:        e.age,
		WorldName:  c.WorldName,
		Preset:     c.Params.PresetTitle,
		Dimensions: c.Params.Dimensions,
		EndYear:    c.Params.EndYear,
		Sites:      c.Sites.Count,
		Civs:       len(c.Civs),
		Population: c.Population.World,
		HasLegends: hasLegends(e.ageDir, e.slug),
		HasMap:     hasMap(e.ageDir, e.slug),
	}
}

func sortWorlds(worlds []World) {
	sort.Slice(worlds, func(i, j int) bool {
		a, b := worlds[i], worlds[j]
		if a.Age != b.Age {
			return ageLess(a.Age, b.Age)
		}
		if pa, pb := intVal(a.Population), intVal(b.Population); pa != pb {
			return pa > pb
		}
		return a.WorldName < b.WorldName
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

func intVal(n *int) int {
	if n != nil {
		return *n
	}
	return 0
}
