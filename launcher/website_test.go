package main

import (
	"os"
	"path/filepath"
	"regexp"
	"testing"
)

// The download site draws with copies of the launcher's own files, so that its folder can move elsewhere as it is.
const website = "../website"

func siteFiles(t *testing.T) map[string]string {
	t.Helper()
	if !fileExists(website) {
		t.Skip("the site is not here")
	}
	all := map[string]string{}
	for _, pattern := range []string{"*.*", "art/*.*"} {
		found, _ := filepath.Glob(filepath.Join(website, pattern))
		for _, f := range found {
			rel, _ := filepath.Rel(website, f)
			all[filepath.ToSlash(rel)] = readText(f)
		}
	}
	return all
}

func TestWebsiteArtIsTheLaunchers(t *testing.T) {
	for f, text := range siteFiles(t) {
		if filepath.Dir(f) == "art" && text != readText(filepath.Join("assets/ui", filepath.Base(f))) {
			t.Errorf("%s is not the launcher's: copy it from assets/ui again", f)
		}
	}
	if readText(filepath.Join(website, "licenses.txt")) != readText("licenses/READ-ME.txt") {
		t.Error("licenses.txt is not licenses/READ-ME.txt")
	}
}

// TestWebsiteWords: what must not be on the site, and what has to be.
func TestWebsiteWords(t *testing.T) {
	never := regexp.MustCompile(`(?i)everything here is alive|most of it is hungry|everything it needs is on|\b\d{1,3}(\.\d{1,3}){3}\b|server address|join (the|our) server|localStorage|analytics|https?://[^"' )]*\.(js|css|woff2?)\b`)
	for f, text := range siteFiles(t) {
		if filepath.Ext(f) == ".md" || f == "config.js" || filepath.Dir(f) == "art" {
			continue
		}
		if m := never.FindString(text); m != "" && !regexp.MustCompile(`^\d+\.\d+\.\d+\.\d+$`).MatchString(m) {
			t.Errorf("%s has %q", f, m)
		}
	}
	guide, page := readText(filepath.Join(website, "guide.js")), readText(filepath.Join(website, "index.html"))
	has(t, guide, "by EminGT, unmodified", "https://www.complementary.dev/", "ComplementaryReimagined/blob/main/License.txt", "Please report it to us, not to EminGT.", "not an official Minecraft product")
	has(t, page, "Not an official Minecraft product.", "Microsoft account that has Minecraft: Java Edition")
	config, _ := os.ReadFile(filepath.Join(website, "config.js"))
	if n := len(regexp.MustCompile(`"sha256": "[0-9a-f]{64}"`).FindAll(config, -1)); n != 3 {
		t.Errorf("config.js has %d checksums", n)
	}
}
