package main

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"os"
	"os/exec"
	"path/filepath"
	"time"
)

const (
	stateURL   = "http://state.serpents.friedmicro-lab.org"
	catalogURL = "http://dfworldgen.ai.lucia.friedmicro-lab.org"
)

var (
	stateClient   = &http.Client{Timeout: 30 * time.Second}
	catalogClient = &http.Client{
		Transport: &http.Transport{ResponseHeaderTimeout: 30 * time.Second},
	}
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
	resp, err := stateClient.Get(stateURL)
	if err != nil {
		return "", err
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return "", fmt.Errorf("automation-state returned status %d", resp.StatusCode)
	}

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
	saveURL := fmt.Sprintf("%s/save?slug=%s", catalogURL, url.QueryEscape(slug))
	resp, err := catalogClient.Get(saveURL)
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

	if err := os.MkdirAll(dfRoot, 0755); err != nil {
		return fmt.Errorf("create %s: %w", dfRoot, err)
	}

	stage := filepath.Join(dfRoot, ".download-tmp")
	if err := os.RemoveAll(stage); err != nil {
		return fmt.Errorf("clear %s: %w", stage, err)
	}
	if err := os.MkdirAll(stage, 0755); err != nil {
		return fmt.Errorf("create %s: %w", stage, err)
	}
	defer os.RemoveAll(stage)

	if err := extractTarGz(resp.Body, stage); err != nil {
		return err
	}
	staged := filepath.Join(stage, "save")
	if fi, err := os.Stat(staged); err != nil || !fi.IsDir() {
		return fmt.Errorf("archive did not contain a save/ directory (extracted into %s)", stage)
	}

	if err := os.RemoveAll(saveRoot); err != nil {
		return fmt.Errorf("remove %s: %w", saveRoot, err)
	}
	if err := os.Rename(staged, saveRoot); err != nil {
		return fmt.Errorf("install save: %w", err)
	}

	return nil
}

func extractTarGz(r io.Reader, dir string) error {
	cmd := exec.Command("tar", "-xzf", "-", "-C", dir)
	cmd.Stdin = r
	var stderr bytes.Buffer
	cmd.Stderr = &stderr

	if err := cmd.Run(); err != nil {
		return fmt.Errorf("extract failed: %v: %s", err, stderr.String())
	}
	return nil
}
