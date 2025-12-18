package stealth

import (
	"log"
	"math/rand"
	"strconv"
	"time"

	"github.com/go-rod/rod"
)

// ScrollAndRead scrolls step-by-step and reads visible posts
func ScrollAndRead(page *rod.Page, steps int) {
	log.Println("Starting human-like scroll & read...")

	for i := 0; i < steps; i++ {
		// Scroll a bit
		distance := rand.Intn(400) + 200 // 200–600px
		page.MustEval(`() => window.scrollBy(0, ` + strconv.Itoa(distance) + `)`)

		HumanDelay(1200, 2500)

		// Read a visible post AFTER scrolling
		readVisiblePost(page)

		HumanDelay(2000, 4000)
	}

	log.Println("Finished scroll & read session")
}

// Reads a post that is currently visible
func readVisiblePost(page *rod.Page) {
	posts := page.MustElements(`div.feed-shared-update-v2`)
	if len(posts) == 0 {
		log.Println("No posts visible")
		return
	}

	// Pick a random visible post
	post := posts[rand.Intn(len(posts))]
	post.MustScrollIntoView()

	time.Sleep(time.Duration(rand.Intn(2000)+1500) * time.Millisecond)

	log.Println("Reading visible post")

	// ✅ THIS WAS MISSING
	ExtractPostText(post)
}


