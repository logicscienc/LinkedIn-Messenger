package stealth

import (
	"math"
	"math/rand"
	"time"

	"github.com/go-rod/rod"
)

// MoveMouseHumanLike simulates human mouse movement using JS events.
// Works in ALL rod versions.
func MoveMouseHumanLike(page *rod.Page, startX, startY, endX, endY float64) {
	steps := rand.Intn(25) + 35 

	// Bézier control point
	ctrlX := (startX+endX)/2 + rand.Float64()*120 - 60
	ctrlY := (startY+endY)/2 + rand.Float64()*120 - 60

	for i := 0; i <= steps; i++ {
		t := float64(i) / float64(steps)

		x := math.Pow(1-t, 2)*startX +
			2*(1-t)*t*ctrlX +
			math.Pow(t, 2)*endX

		y := math.Pow(1-t, 2)*startY +
			2*(1-t)*t*ctrlY +
			math.Pow(t, 2)*endY

		// micro jitter
		x += rand.Float64()*2 - 1
		y += rand.Float64()*2 - 1

		page.MustEval(`
			(x, y) => {
				document.dispatchEvent(
					new MouseEvent("mousemove", {
						clientX: x,
						clientY: y,
						bubbles: true
					})
				);
			}
		`, x, y)

		time.Sleep(time.Duration(rand.Intn(18)+8) * time.Millisecond)
	}
}


