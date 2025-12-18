package stealth

import (
	"log"
	"strings"

	"github.com/go-rod/rod"
)

// ExtractPostText extracts author + text from a GIVEN post
func ExtractPostText(post *rod.Element) {
	// Author
	author := "Unknown"
	if el, err := post.Element(`span[aria-hidden="true"]`); err == nil {
		author = strings.TrimSpace(el.MustText())
	}

	// Text
	text := "No text found"
	if el, err := post.Element(`div.feed-shared-update-v2__description, div.break-words`); err == nil {
		text = strings.TrimSpace(el.MustText())
	}

	log.Println("──────────── POST ────────────")
	log.Println("Author:", author)
	log.Println("Text:", text)
	log.Println("──────────────────────────────")
}


