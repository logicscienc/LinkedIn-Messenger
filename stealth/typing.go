package stealth

import (
	"log"
	
)

// TypeLikeHuman simulates human typing character by character.
// For demo purposes, it logs each character with random delay.
func TypeLikeHuman(input string) string {
	var typed string
	for _, ch := range input {
		typed += string(ch)
		log.Printf("[TYPING] %s", string(ch))
		// Random delay between 50–200ms
		HumanDelay(50, 200)
	}
	log.Println("[TYPING] Finished typing:", typed)
	return typed
}
