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

	// "robot/stealth"
)


func contains(url, keyword string) bool {
	return strings.Contains(url, keyword)
}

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

	page := browser.MustPage("https://www.linkedin.com/")

	page.MustWaitLoad()

	auth.Login(page, creds)

	currentURL := page.MustInfo().URL
	log.Println("Current URL:", currentURL)

	if contains(currentURL, "feed") {
	log.Println("Login successful")

	profiles, err := search.SearchProfiles(
		page,
		"https://www.linkedin.com/search/results/people/?keywords=software%20engineer",
		3,
	)
	if err != nil {
		log.Fatal(err)
	}

	note := "Hi, came across your profile and would love to connect!"

maxToConnect := 2
for i, p := range profiles {
	if i >= maxToConnect {
		break
	}

	log.Println("Found profile:", p)
	connect.SendConnectionRequest(p, note)
}


} else {
	log.Println("Login issue detected")
}


	// stealth.ScrollAndRead(page, 5)

	// select {}
} 
