package main

import "github.com/gdamore/tcell"

var handsArt = []string{
	"      .-.   .-.   .-.   .-.                 .-.   .-.   .-.   .-.",
	"     |   | |   | |   | |   |               |   | |   | |   | |   |",
	"     |   | |   | |   | |   |               |   | |   | |   | |   |",
	"     |___| |___| |___| |___|   ___   ___   |___| |___| |___| |___|",
	"     |                     |  |   | |   |  |                     |",
	"     |                     |__|   |_|   |__|                     |",
	"     |                     |  |   | |   |  |                     |",
	"     '---------------------'  '---' '---'  '---------------------'",
}

// Finger coordinates (x start, x end, y start, y end) relative to art top-left
type rect struct {
	x1, x2, y1, y2 int
}

var fingerCoords = map[string]rect{
	"Left Pinky":   {5, 9, 1, 3}, // x: 5 to 9
	"Left Ring":    {11, 15, 1, 3},
	"Left Middle":  {17, 21, 1, 3},
	"Left Index":   {23, 27, 1, 3},
	"Left Thumb":   {30, 34, 4, 6},
	"Right Thumb":  {36, 40, 4, 6},
	"Right Index":  {43, 47, 1, 3},
	"Right Middle": {49, 53, 1, 3},
	"Right Ring":   {55, 59, 1, 3},
	"Right Pinky":  {61, 65, 1, 3},
}

func drawHands(scr tcell.Screen, x, y int, activeFinger string, style tcell.Style, highlightStyle tcell.Style) {
	for r, line := range handsArt {
		for c, char := range line {
			s := style
			
			// Check collision with active finger
			inRegion := false
			
			if activeRect, ok := fingerCoords[activeFinger]; ok {
				// Simple bounding box check
				if c >= activeRect.x1 && c <= activeRect.x2 && r >= activeRect.y1 && r <= activeRect.y2 {
					inRegion = true
				}
			}
			
			// Apply highlight if we are "inside" the finger region
			if inRegion {
				// Only highlight non-space characters to keep the shape
				if char != ' ' {
					s = highlightStyle
				}
			}

			scr.SetContent(x+c, y+r, rune(char), nil, s)
		}
	}
}
