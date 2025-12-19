package main

import (
	"log"
	"math/rand"
	"strings"
	"time"

	"github.com/go-rod/rod"
	"github.com/go-rod/rod/lib/launcher"

	"robot/auth"
	"robot/config"
	"robot/search"
	"robot/connect"
	"robot/messaging"
)

// helper to check URL content
func contains(url, keyword string) bool {
	return strings.Contains(url, keyword)
}

// helper for limits
func min(a, b int) int {
	if a < b {
		return a
	}
	return b
}

func main() {
	rand.Seed(time.Now().UnixNano())

	// Load credentials from env
	creds := config.LoadEnv()

	log.Println("Starting browser...")

	// Launch browser
	l := launcher.New().
		Leakless(false).
		Headless(false).
		MustLaunch()

	browser := rod.New().ControlURL(l).MustConnect()
	defer browser.MustClose()

	page := browser.MustPage("https://www.linkedin.com/")
	page.MustWaitLoad()

	// -----------------------------
	// Authentication
	// -----------------------------
	auth.Login(page, creds)

	currentURL := page.MustInfo().URL
	log.Println("Current URL:", currentURL)

	if contains(currentURL, "feed") {
		log.Println("Login successful")

		// -----------------------------
		// Search & Targeting (safe demo)
		// -----------------------------
		query := search.SearchQuery{
			Title:    "Software Engineer",
			Company:  "Google",
			Location: "India",
			Keywords: []string{"Go", "React"},
		}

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

		// -----------------------------
		// Connection + Messaging (mocked)
		// -----------------------------
		note := "Hi, came across your profile and would love to connect!"
		followUpTemplate := "Hi {firstName}, thanks for connecting! Looking forward to staying in touch."

		maxToConnect := 2
		total := min(len(profiles), maxToConnect)

		for i, p := range profiles {
			if i >= maxToConnect {
				break
			}

			log.Println("Found profile:", p)

			// SAFE mocks (no real LinkedIn actions)
			connect.SendConnectionRequest(p, note)

			demoFirstName := "there" // assignment-safe placeholder

messaging.SendFollowUpMessage(
	p,
	followUpTemplate,
	demoFirstName,
	i+1,
	total,
)

		}

	} else {
		log.Println("Login issue detected")
	}

	time.Sleep(2 * time.Second) // safe pause before exit
}


