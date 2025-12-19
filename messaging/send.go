package messaging

import (
	"log"
	"strings"
)

// SendFollowUpMessage simulates sending a LinkedIn follow-up message.
// Supports simple template variables like {firstName}.
func SendFollowUpMessage(
	profileURL string,
	template string,
	firstName string,
	index int,
	total int,
) {
	message := strings.ReplaceAll(template, "{firstName}", firstName)

	log.Printf(
		"[MSG] (%d/%d) Would send follow-up message to %s with message: %q",
		index, total, profileURL, message,
	)
}

