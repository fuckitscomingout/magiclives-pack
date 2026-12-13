package main

import (
	"regexp"
	"strings"
)

// setCfg sets key=value in an INI-style Prism config (instance.cfg / prismlauncher.cfg).
// Keys live in the [General] section (or at the top when the file has no sections yet).
func setCfg(text, key, value string) string {
	nl := "\n"
	if strings.Contains(text, "\r\n") {
		nl = "\r\n"
	}
	lines := strings.Split(strings.ReplaceAll(text, "\r\n", "\n"), "\n")
	if len(lines) > 0 && lines[len(lines)-1] == "" {
		lines = lines[:len(lines)-1]
	}
	section := ""
	insertAt := -1
	for i, l := range lines {
		t := strings.TrimSpace(l)
		if strings.HasPrefix(t, "[") && strings.HasSuffix(t, "]") {
			if (section == "" || section == "[General]") && insertAt < 0 && i > 0 {
				insertAt = i
			}
			section = t
			continue
		}
		if section != "" && section != "[General]" {
			continue
		}
		if strings.HasPrefix(l, key+"=") {
			lines[i] = key + "=" + value
			return strings.Join(lines, nl) + nl
		}
	}
	kv := key + "=" + value
	if insertAt < 0 {
		lines = append(lines, kv)
	} else {
		// keep it before the blank line that separates sections
		at := insertAt
		for at > 0 && strings.TrimSpace(lines[at-1]) == "" {
			at--
		}
		lines = append(lines[:at], append([]string{kv}, lines[at:]...)...)
	}
	return strings.Join(lines, nl) + nl
}

// delCfg removes key=... lines from the [General] part of a Prism config.
func delCfg(text, key string) string {
	nl := "\n"
	if strings.Contains(text, "\r\n") {
		nl = "\r\n"
	}
	lines := strings.Split(strings.ReplaceAll(text, "\r\n", "\n"), "\n")
	out := lines[:0]
	section := ""
	for _, l := range lines {
		t := strings.TrimSpace(l)
		if strings.HasPrefix(t, "[") && strings.HasSuffix(t, "]") {
			section = t
		}
		if (section == "" || section == "[General]") && strings.HasPrefix(l, key+"=") {
			continue
		}
		out = append(out, l)
	}
	return strings.Join(out, nl)
}

func getCfg(text, key string) string {
	m := regexp.MustCompile("(?m)^" + regexp.QuoteMeta(key) + "=(.*?)\r?$").FindStringSubmatch(text)
	if m == nil {
		return ""
	}
	return m[1]
}

// removeAutoJoin strips Prism's "join a server on launch" settings so the game opens to the main menu.
func removeAutoJoin(text string) (string, bool) {
	out := text
	for _, k := range []string{"JoinServerOnLaunch", "JoinServerOnLaunchAddress", "JoinWorldOnLaunch"} {
		out = delCfg(out, k)
	}
	return out, out != text
}
