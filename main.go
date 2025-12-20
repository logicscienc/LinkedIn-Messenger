package main

import (
	"encoding/json"
	"log"
	"math/rand"
	"os"
	"strings"
	"time"

	"github.com/go-rod/rod"
	"github.com/go-rod/rod/lib/launcher"

	"robot/auth"
	"robot/config"
	"robot/search"
	"robot/stealth"
)

// ---------------- Storage ----------------

type ActionRecord struct {
	ProfileURL string    `json:"profile_url"`
	Action     string    `json:"action"`
	Timestamp  time.Time `json:"timestamp"`
}

var stateFile = "state.json"

func loadState() ([]ActionRecord, error) {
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

func saveAction(profileURL, action string) error {
	records, err := loadState()
	if err != nil {
		return err
	}

	// Skip duplicates
	for _, r := range records {
		if r.ProfileURL == profileURL && r.Action == action {
			return nil
		}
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

// ---------------- Helpers ----------------

func contains(url, keyword string) bool {
	return strings.Contains(url, keyword)
}

func min(a, b int) int {
	if a < b {
		return a
	}
	return b
}

// ---------------- Main ----------------

func main() {
	rand.Seed(time.Now().UnixNano())

	creds := config.LoadEnv()

	log.Println("Starting browser...")

	l := launcher.New().
		Leakless(false).
		Headless(false).
		MustLaunch()

	browser := rod.New().ControlURL(l).MustConnect()
	defer browser.MustClose()

	page := browser.MustPage("https://www.linkedin.com/").MustWaitLoad()

	// Authentication
	auth.Login(page, creds)

	currentURL := page.MustInfo().URL
	log.Println("Current URL:", currentURL)

	if !contains(currentURL, "feed") {
		log.Println("Login issue detected")
		return
	}

	log.Println("Login successful")

	// Search & Targeting
	query := search.SearchQuery{
		Title:    "Software Engineer",
		Company:  "Google",
		Location: "India",
		Keywords: []string{"Go", "React"},
	}

	log.Println("Simulating typing for search query...")
	typedQuery := stealth.TypeLikeHuman(query.Title + " " + strings.Join(query.Keywords, " "))
	log.Println("Finished typing demo:", typedQuery)

	searchURL := query.BuildURL()
	log.Println("Demo Search URL:", searchURL)

	profiles, err := search.SearchProfiles(page, searchURL, 2)
	if err != nil {
		log.Fatal(err)
	}

	log.Println("Demo extracted profiles:")
	for _, p := range profiles {
		log.Println("-", p)
	}

	// Connection + Messaging (Safe Demo)
	note := "Hi, came across your profile and would love to connect!"
	followUpTemplate := "Hi {firstName}, thanks for connecting! Looking forward to staying in touch."

	maxToConnect := 2
	total := min(len(profiles), maxToConnect)

	for i, p := range profiles {
		if i >= maxToConnect {
			break
		}

		log.Println("--------------------------------------------------")
		log.Printf("Processing profile %d/%d: %s\n", i+1, total, p)

		// Save discovery
		if err := saveAction(p, "profile_discovered"); err != nil {
			log.Println("Error saving action:", err)
		}

		// Mock connection request
		log.Printf("[CONNECT] Would send connection request to %s with note: %q", p, note)
		if err := saveAction(p, "connect_attempt"); err != nil {
			log.Println("Error saving action:", err)
		}

		
		msg := strings.ReplaceAll(followUpTemplate, "{firstName}", "there")
		log.Printf("[MSG] (%d/%d) Would send follow-up message to %s with message: %q", i+1, total, p, msg)
		if err := saveAction(p, "followup_message_sent"); err != nil {
			log.Println("Error saving action:", err)
		}

		stealth.HumanDelay(1500, 3500)
	}

	log.Println("Demo run completed successfully")
	time.Sleep(2 * time.Second)
}





