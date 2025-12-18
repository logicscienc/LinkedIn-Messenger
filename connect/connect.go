package connect

import "log"

// SendConnectionRequest is a SAFE mock function.
// It DOES NOT click or send real LinkedIn requests.
// This is intentional for assignment safety.
func SendConnectionRequest(profileURL string, note string) {
	log.Printf("[CONNECT] Would send connection request to %s with note: %q\n", profileURL, note)
}