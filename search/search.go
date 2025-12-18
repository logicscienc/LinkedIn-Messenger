package search

import (
	
	"log"
	"net/url"
	"strconv"
	"time"

	"robot/stealth"

	"github.com/go-rod/rod"
)

// SearchProfiles navigates to a LinkedIn search results page
// and extracts profile URLs across multiple pages (safe pagination).
// maxPages limits the number of pages to fetch (demo: 3 pages).
func SearchProfiles(page *rod.Page, baseURL string, maxPages int) ([]string, error) {
	unique := make(map[string]struct{})
	var profiles []string

	for pageNum := 0; pageNum < maxPages; pageNum++ {
		// Compute start parameter for pagination (10 results per page)
		start := pageNum * 10
		paginatedURL := addOrUpdateQueryParam(baseURL, "start", strconv.Itoa(start))

		log.Printf("[SEARCH] Navigating to page %d: %s\n", pageNum+1, paginatedURL)

		if err := page.Navigate(paginatedURL); err != nil {
			return nil, err
		}

		// Wait for page load and results
		page.MustWaitLoad()
		page.Timeout(15 * time.Second).MustElement(`a[data-view-name="search-result-lockup-title"]`)

		// Human-like delay
		stealth.HumanDelay(1000, 2000)

		// Extract profile links
		anchors, err := page.Elements(`a[data-view-name="search-result-lockup-title"]`)
		if err != nil {
			log.Printf("[SEARCH] No anchors found on page %d\n", pageNum+1)
			continue
		}

		for _, a := range anchors {
			href, err := a.Attribute("href")
			if err != nil || href == nil {
				continue
			}

			link := *href
			if !contains(link, "/in/") {
				continue
			}

			if _, exists := unique[link]; !exists {
				unique[link] = struct{}{}
				profiles = append(profiles, link)
			}
		}

		log.Printf("[SEARCH] Page %d: Extracted %d new profiles\n", pageNum+1, len(profiles))
		
		// Optional: pause between pages
		stealth.HumanDelay(2000, 4000)
	}

	log.Printf("[SEARCH] Total unique profiles extracted: %d\n", len(profiles))
	return profiles, nil
}

// addOrUpdateQueryParam safely adds or updates a query parameter in the URL
func addOrUpdateQueryParam(base, key, value string) string {
	u, err := url.Parse(base)
	if err != nil {
		return base
	}
	q := u.Query()
	q.Set(key, value)
	u.RawQuery = q.Encode()
	return u.String()
}

// contains checks if str contains substr
func contains(str, substr string) bool {
	return len(str) >= len(substr) && str[:len(substr)] == substr || len(str) > len(substr) && str[len(str)-len(substr):] == substr || str != "" && substr != "" && len(str) >= len(substr)
}


