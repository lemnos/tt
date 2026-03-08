package main

import "strings"

var fingerMap = map[rune]string{
	// Left Pinky
	'1': "Left Pinky", 'Q': "Left Pinky", 'A': "Left Pinky", 'Z': "Left Pinky",
	'!': "Left Pinky", 'q': "Left Pinky", 'a': "Left Pinky", 'z': "Left Pinky",
	'`': "Left Pinky", '~': "Left Pinky",

	// Left Ring
	'2': "Left Ring", 'W': "Left Ring", 'S': "Left Ring", 'X': "Left Ring",
	'@': "Left Ring", 'w': "Left Ring", 's': "Left Ring", 'x': "Left Ring",

	// Left Middle
	'3': "Left Middle", 'E': "Left Middle", 'D': "Left Middle", 'C': "Left Middle",
	'#': "Left Middle", 'e': "Left Middle", 'd': "Left Middle", 'c': "Left Middle",

	// Left Index
	'4': "Left Index", 'R': "Left Index", 'F': "Left Index", 'V': "Left Index",
	'$': "Left Index", 'r': "Left Index", 'f': "Left Index", 'v': "Left Index",
	'5': "Left Index", 'T': "Left Index", 'G': "Left Index", 'B': "Left Index",
	'%': "Left Index", 't': "Left Index", 'g': "Left Index", 'b': "Left Index",

	// Thumbs
	' ': "Thumb",

	// Right Index
	'6': "Right Index", 'Y': "Right Index", 'H': "Right Index", 'N': "Right Index",
	'^': "Right Index", 'y': "Right Index", 'h': "Right Index", 'n': "Right Index",
	'7': "Right Index", 'U': "Right Index", 'J': "Right Index", 'M': "Right Index",
	'&': "Right Index", 'u': "Right Index", 'j': "Right Index", 'm': "Right Index",

	// Right Middle
	'8': "Right Middle", 'I': "Right Middle", 'K': "Right Middle", ',': "Right Middle",
	'*': "Right Middle", 'i': "Right Middle", 'k': "Right Middle", '<': "Right Middle",

	// Right Ring
	'9': "Right Ring", 'O': "Right Ring", 'L': "Right Ring", '.': "Right Ring",
	'(': "Right Ring", 'o': "Right Ring", 'l': "Right Ring", '>': "Right Ring",

	// Right Pinky
	'0': "Right Pinky", 'P': "Right Pinky", ';': "Right Pinky", '/': "Right Pinky",
	')': "Right Pinky", 'p': "Right Pinky", ':': "Right Pinky", '?': "Right Pinky",
	'-': "Right Pinky", '[': "Right Pinky", '\'': "Right Pinky",
	'_': "Right Pinky", '{': "Right Pinky", '"': "Right Pinky",
	'=': "Right Pinky", ']': "Right Pinky", '\\': "Right Pinky",
	'+': "Right Pinky", '}': "Right Pinky", '|': "Right Pinky",
}

func getFingerForRune(r rune) string {
	if finger, ok := fingerMap[r]; ok {
		return finger
	}
	return ""
}

func getHandForFinger(finger string) string {
	if strings.Contains(finger, "Left") {
		return "Left"
	}
	if strings.Contains(finger, "Right") {
		return "Right"
	}
	return ""
}
