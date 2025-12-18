package stealth

import (
	"math/rand"
	"time"
)

func HumanDelay(minMs, maxMs int) {
	d := time.Duration(rand.Intn(maxMs-minMs)+minMs) * time.Millisecond
	time.Sleep(d)
}
