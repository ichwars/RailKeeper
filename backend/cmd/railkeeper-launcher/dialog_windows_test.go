package main

import "testing"

func TestWindowsDialogLanguage(t *testing.T) {
	tests := []struct {
		name     string
		language uintptr
		german   bool
	}{
		{"German", 0x0407, true},
		{"Swiss German", 0x0807, true},
		{"Austrian German", 0x0c07, true},
		{"US English", 0x0409, false},
		{"British English", 0x0809, false},
		{"French fallback", 0x040c, false},
		{"unknown fallback", 0, false},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			if got := isGermanUILanguage(test.language); got != test.german {
				t.Errorf("German for language ID %#04x = %t, want %t", test.language, got, test.german)
			}
		})
	}
}

func TestCloseDialogCopy(t *testing.T) {
	for _, test := range []struct {
		german bool
		lines  [4]string
	}{
		{true, [4]string{"RailKeeper beenden?", "Ungespeicherte Eingaben können verloren gehen.", "RailKeeper beenden", "Weiterarbeiten"}},
		{false, [4]string{"Close RailKeeper?", "Unsaved changes may be lost.", "Close RailKeeper", "Keep working"}},
	} {
		heading, message, close, cancel := closeDialogCopy(test.german)
		if got := [4]string{heading, message, close, cancel}; got != test.lines {
			t.Errorf("close dialog copy = %q, want %q", got, test.lines)
		}
	}
}
