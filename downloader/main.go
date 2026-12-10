package main

import (
	"bytes"
	"encoding/json"
	"fmt"
	"net/http"
	"os"
	"os/exec"
	"path/filepath"
)

const (
	stateURL   = "http://state.serpents.friedmicro-lab.org"
	catalogURL = "http://dfworldgen.ai.lucia.friedmicro-lab.org"
)

func main() {
	fmt.Println("DF World Downloader starting...")

	world, err := getSelectedWorld()
	if err != nil {
		fmt.Printf("Error fetching selected world: %v\n", err)
		os.Exit(1)
	}
	if world == "" {
		fmt.Println("No world selected")
		os.Exit(1)
	}

	fmt.Printf("Selected world: %s\n", world)
	if err := downloadWorld(world); err != nil {
		fmt.Printf("Download failed: %v\n", err)
		os.Exit(1)
	}
	fmt.Printf("Download complete: %s\n", world)
}

func getSelectedWorld() (string, error) {
	resp, err := http.Get(stateURL)
	if err != nil {
		return "", err
	}
	defer resp.Body.Close()

	var states map[string]json.RawMessage
	if err := json.NewDecoder(resp.Body).Decode(&states); err != nil {
		return "", err
	}

	raw, ok := states["selected_world"]
	if !ok {
		return "", nil
	}
	var world string
	if err := json.Unmarshal(raw, &world); err != nil {
		return "", err
	}
	return world, nil
}

func downloadWorld(slug string) error {
	url := fmt.Sprintf("%s/save?slug=%s", catalogURL, slug)
	resp, err := http.Get(url)
	if err != nil {
		return err
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return fmt.Errorf("catalog returned status %d", resp.StatusCode)
	}

	dfRoot := os.Getenv("DF_SAVE_DIR")
	if dfRoot == "" {
		dfRoot = "/mnt/md0/home/friedmicro/.local/share/Bay 12 Games/Dwarf Fortress"
	}
	saveRoot := filepath.Join(dfRoot, "save")

	os.RemoveAll(saveRoot)
	os.MkdirAll(dfRoot, 0755)

	cmd := exec.Command("tar", "-xzf", "-", "-C", dfRoot)
	cmd.Stdin = resp.Body
	var stderr bytes.Buffer
	cmd.Stderr = &stderr

	if err := cmd.Run(); err != nil {
		return fmt.Errorf("extract failed: %v: %s", err, stderr.String())
	}

	return nil
}
