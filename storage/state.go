package storage

import (
	"encoding/json"
	"os"
	"sync"
	"time"
)

var mu sync.Mutex

const stateFile = "state/actions.json"

// ActionRecord represents one tracked action
type ActionRecord struct {
	ProfileURL string    `json:"profile_url"`
	Action     string    `json:"action"`
	Timestamp  time.Time `json:"timestamp"`
}

// LoadState reads existing actions or returns empty slice
func LoadState() ([]ActionRecord, error) {
	mu.Lock()
	defer mu.Unlock()

	if _, err := os.Stat(stateFile); os.IsNotExist(err) {
		return []ActionRecord{}, nil
	}

	data, err := os.ReadFile(stateFile)
	if err != nil {
		return nil, err
	}

	var records []ActionRecord
	if err := json.Unmarshal(data, &records); err != nil {
		return nil, err
	}

	return records, nil
}

// SaveAction appends a new action safely
func SaveAction(profileURL, action string) error {
	mu.Lock()
	defer mu.Unlock()

	// Ensure folder exists
	os.MkdirAll("state", os.ModePerm)

	records, err := LoadState()
	if err != nil {
		return err
	}

	newRecord := ActionRecord{
		ProfileURL: profileURL,
		Action:     action,
		Timestamp:  time.Now().UTC(),
	}

	records = append(records, newRecord)

	data, err := json.MarshalIndent(records, "", "  ")
	if err != nil {
		return err
	}

	return os.WriteFile(stateFile, data, 0644)
}
