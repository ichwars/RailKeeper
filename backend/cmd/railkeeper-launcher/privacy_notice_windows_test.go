package main

import (
	"os"
	"strings"
	"testing"
	"unsafe"
)

func TestPrivacyNoticeVersion(t *testing.T) {
	path := privacyNoticePath(t.TempDir())
	if hasCurrentPrivacyNotice("") || hasCurrentPrivacyNotice(path) {
		t.Fatal("missing record should show the notice")
	}
	if err := recordPrivacyNotice(path); err != nil {
		t.Fatal(err)
	}
	if !hasCurrentPrivacyNotice(path) {
		t.Fatal("the written version should suppress the notice")
	}
	for _, content := range []string{"1\n", "2\n", "invalid", privacyNoticeVersion + "trailing"} {
		if err := os.WriteFile(path, []byte(content), 0600); err != nil {
			t.Fatal(err)
		}
		if hasCurrentPrivacyNotice(path) {
			t.Fatalf("unexpected acknowledgement for %q", content)
		}
		if err := recordPrivacyNotice(path); err != nil {
			t.Fatal(err)
		}
		if !hasCurrentPrivacyNotice(path) {
			t.Fatal("the new version should replace an outdated or invalid record")
		}
	}
}

func TestPrivacyDialogActionsAndDisclosure(t *testing.T) {
	for _, german := range []bool{true, false} {
		text := privacyDialogCopy(german)
		if text.desktop == "" || text.browser == "" || text.cancel == "" ||
			!strings.Contains(text.notice, "SmartScreen") || !strings.Contains(text.notice, "Microsoft Edge WebView2") {
			t.Errorf("incomplete privacy notice (German: %v): %+v", german, text)
		}
	}
}

func TestTaskDialogSDKLayout(t *testing.T) {
	if unsafe.Sizeof(uintptr(0)) == 8 {
		var config taskDialogConfig
		if unsafe.Sizeof(config) != 160 || unsafe.Offsetof(config.buttons) != 64 ||
			unsafe.Offsetof(config.callback) != 140 || unsafe.Sizeof(taskDialogButton{}) != 12 {
			t.Fatal("task dialog structs do not match the packed Win64 SDK layout")
		}
	}
}
