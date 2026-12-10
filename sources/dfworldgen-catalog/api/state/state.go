package state

import (
	"bytes"
	"encoding/json"
	"fmt"
	"net/http"
	"os"
	"strings"
	"time"
)

var client = &http.Client{Timeout: 10 * time.Second}

func url() string {
	if u := os.Getenv("STATE_URL"); u != "" {
		return u
	}
	return "http://state.serpents.friedmicro-lab.org"
}

func SelectWorld(slug string) error {
	body, _ := json.Marshal(map[string]json.RawMessage{
		"state_key":   json.RawMessage(`"selected_world"`),
		"state_value": mustJSON(slug),
	})
	req, err := http.NewRequest(http.MethodPost, strings.TrimRight(url(), "/")+"/", bytes.NewReader(body))
	if err != nil {
		return err
	}
	req.Header.Set("Content-Type", "application/json")
	resp, err := client.Do(req)
	if err != nil {
		return fmt.Errorf("reach automation-state: %w", err)
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return fmt.Errorf("automation-state status %d", resp.StatusCode)
	}
	return nil
}

func mustJSON(v interface{}) json.RawMessage {
	b, _ := json.Marshal(v)
	return b
}
