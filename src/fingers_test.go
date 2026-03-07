package main

import "testing"

func TestGetFingerForRune(t *testing.T) {
	tests := []struct {
		r      rune
		expect string
	}{
		{'1', "Left Pinky"},
		{'Q', "Left Pinky"},
		{'A', "Left Pinky"},
		{'Z', "Left Pinky"},
		{'~', "Left Pinky"},
		{'2', "Left Ring"},
		{'W', "Left Ring"},
		{'S', "Left Ring"},
		{'X', "Left Ring"},
		{'3', "Left Middle"},
		{'E', "Left Middle"},
		{'D', "Left Middle"},
		{'C', "Left Middle"},
		{'4', "Left Index"},
		{'R', "Left Index"},
		{'F', "Left Index"},
		{'V', "Left Index"},
		{'5', "Left Index"},
		{'T', "Left Index"},
		{'G', "Left Index"},
		{'B', "Left Index"},
		{' ', "Thumb"},
		{'6', "Right Index"},
		{'Y', "Right Index"},
		{'H', "Right Index"},
		{'N', "Right Index"},
		{'7', "Right Index"},
		{'U', "Right Index"},
		{'J', "Right Index"},
		{'M', "Right Index"},
		{'8', "Right Middle"},
		{'I', "Right Middle"},
		{'K', "Right Middle"},
		{',', "Right Middle"},
		{'9', "Right Ring"},
		{'O', "Right Ring"},
		{'L', "Right Ring"},
		{'.', "Right Ring"},
		{'0', "Right Pinky"},
		{'P', "Right Pinky"},
		{';', "Right Pinky"},
		{'/', "Right Pinky"},
		{'-', "Right Pinky"},
		{'=', "Right Pinky"},
		{'[', "Right Pinky"},
		{']', "Right Pinky"},
		{'\\', "Right Pinky"},
		{'\'', "Right Pinky"},
		{'`', "Left Pinky"},
		{'a', "Left Pinky"},
		{'z', "Left Pinky"},
		{'!', "Left Pinky"},
		{'@', "Left Ring"},
		{'#', "Left Middle"},
		{'$', "Left Index"},
		{'%', "Left Index"},
		{'^', "Right Index"},
		{'&', "Right Index"},
		{'*', "Right Middle"},
		{'(', "Right Ring"},
		{')', "Right Pinky"},
		{'_', "Right Pinky"},
		{'+', "Right Pinky"},
		{'{', "Right Pinky"},
		{'}', "Right Pinky"},
		{'|', "Right Pinky"},
		{':', "Right Pinky"},
		{'"', "Right Pinky"},
		{'<', "Right Middle"},
		{'>', "Right Ring"},
		{'?', "Right Pinky"},
	}

	for _, tc := range tests {
		got := getFingerForRune(tc.r)
		if got != tc.expect {
			t.Errorf("getFingerForRune(%q): expected %q, got %q", tc.r, tc.expect, got)
		}
	}
}
