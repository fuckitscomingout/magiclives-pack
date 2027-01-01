package main

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"runtime"
	"strings"
)

// The offline profile is a second data folder for Prism, <Root>/offline. The game is started with it when there is no
// internet, or Microsoft does not answer. Otherwise it starts with the player's own profile, which can sign in.
//
//   - Its network settings point at a dead end. Whatever Prism tries on its own (translations, account refresh, file
//     lists) stops there and never leaves the computer.
//   - Its big folders are links to the ones the game already has, so nothing is stored twice and the worlds are the same.
//   - It knows who the player is, but not the keys to the account.
//
// The player's normal Prism profile is only read. Because the links lead to the player's worlds, this folder must never
// be deleted with os.RemoveAll; linkTo below takes away links one at a time.

func offlineDir(lay layout) string  { return filepath.Join(lay.Root, "offline") }
func offlineInst(lay layout) string { return filepath.Join(offlineDir(lay), "instances", instanceName) }
func prismLog(data string) string   { return filepath.Join(data, "logs", "PrismLauncher-0.log") }
func gameLog(lay layout) string     { return filepath.Join(lay.MC, "logs", "latest.log") }

func writeOfflineProfile(lay layout, memMB int) error {
	dir, inst := offlineDir(lay), offlineInst(lay)
	for _, d := range []string{filepath.Join(inst, "patches"), filepath.Join(dir, "icons")} {
		if err := os.MkdirAll(d, 0o755); err != nil {
			return err
		}
	}
	links := [][2]string{{lay.MC, filepath.Join(inst, ".minecraft")}}
	for _, d := range []string{"libraries", "assets", "meta"} {
		links = append(links, [2]string{filepath.Join(lay.Data, d), filepath.Join(dir, d)})
	}
	for _, l := range links {
		if err := linkTo(l[0], l[1]); err != nil {
			return fmt.Errorf("could not link %s: %w", l[1], err)
		}
	}

	// which Minecraft and Forge
	if err := copyFile(filepath.Join(lay.Inst, "mmc-pack.json"), filepath.Join(inst, "mmc-pack.json")); err != nil {
		return err
	}
	old, _ := filepath.Glob(filepath.Join(inst, "patches", "*.json"))
	for _, p := range old {
		os.Remove(p)
	}
	patches, _ := filepath.Glob(filepath.Join(lay.Inst, "patches", "*.json"))
	for _, p := range patches {
		if err := copyFile(p, filepath.Join(inst, "patches", filepath.Base(p))); err != nil {
			return err
		}
	}
	copyFile(filepath.Join(lay.Data, "metacache"), filepath.Join(dir, "metacache"))

	// Prism's list of its languages. Without it, Prism asks the internet for the list again and again while the game runs.
	words, theirs := filepath.Join(dir, "translations"), filepath.Join(lay.Data, "translations")
	os.MkdirAll(words, 0o755)
	old, _ = filepath.Glob(filepath.Join(words, "index_v2.json*")) // the list, and what broken-off tries left behind
	for _, p := range old {
		os.Remove(p)
	}
	if copyFile(filepath.Join(theirs, "index_v2.json"), filepath.Join(words, "index_v2.json")) != nil {
		os.WriteFile(filepath.Join(words, "index_v2.json"), []byte(`{"file_type": "MMC-TRANSLATION-INDEX", "version": 2, "languages": {}}`), 0o644)
	}
	inUse := "mmc_" + getCfg(readText(filepath.Join(lay.Data, "prismlauncher.cfg")), "Language") + ".qm"
	copyFile(filepath.Join(theirs, inUse), filepath.Join(words, inUse))

	accounts, err := offlineAccounts(readText(filepath.Join(lay.Data, "accounts.json")))
	if err != nil {
		return err
	}
	cfg := instanceCfg(readText(filepath.Join(lay.Inst, "instance.cfg")), memMB, findJava(lay))
	cfg = setCfg(cfg, "UseAccountForInstance", "false")
	prism := filepath.Join(dir, "prismlauncher.cfg")
	for p, b := range map[string][]byte{
		filepath.Join(dir, "accounts.json"):           accounts,
		filepath.Join(inst, "instance.cfg"):           []byte(cfg),
		prism:                                         []byte(offlineSettings(readText(prism), readText(filepath.Join(lay.Data, "prismlauncher.cfg")))),
		filepath.Join(dir, "icons", "fleshcraft.png"): prismIconPNG,
	} {
		if err := os.WriteFile(p, b, 0o600); err != nil {
			return err
		}
	}
	return nil
}

// deadEnd is where Prism's requests are sent. Nothing answers on port 9 of this computer, so they fail at once. Not on
// Windows: it tries a closed port again for four seconds, and the game waits for that. There, 0.0.0.0 fails at once.
func deadEnd() string {
	if runtime.GOOS == "windows" {
		return "0.0.0.0"
	}
	return "127.0.0.1"
}

// offlineSettings turns off everything in Prism that uses the network, and takes over the player's own game settings.
func offlineSettings(have, players string) string {
	text := have
	if strings.TrimSpace(text) == "" {
		text = "[General]\n"
	}
	for _, k := range []string{"Language", "ApplicationTheme", "IconTheme", "JvmArgs", "Env", "MinecraftWinWidth", "MinecraftWinHeight", "LaunchMaximized",
		"UseDiscreteGpu", "EnableFeralGamemode", "EnableMangoHud", "UseZink", "UseNativeGLFW", "CustomGLFWPath", "UseNativeOpenAL", "CustomOpenALPath"} {
		if v := getCfg(players, k); v != "" {
			text = setCfg(text, k, v)
		} else {
			text = delCfg(text, k)
		}
	}
	for _, kv := range [][2]string{
		{"ConfigVersion", "1.3"},
		{"ProxyType", "HTTP"}, {"ProxyAddr", deadEnd()}, {"ProxyPort", "9"},
		{"AutomaticJavaDownload", "false"}, {"AutomaticJavaSwitch", "false"}, {"UserAskedAboutAutomaticJavaDownload", "true"}, {"IgnoreJavaWizard", "true"},
		{"AutoUpdate", "false"}, {"Analytics", "false"}, {"AnalyticsSeen", "2"},
		{"ShowConsole", "false"}, {"AutoCloseConsole", "true"}, {"ShowConsoleOnError", "true"}, {"LowMemWarning", "false"},
		{"SelectedInstance", instanceName},
	} {
		text = setCfg(text, kv[0], kv[1])
	}
	for k, v := range map[string]string{"Language": "en_US", "ApplicationTheme": "dark", "IconTheme": "pe_colored"} {
		if getCfg(text, k) == "" {
			text = setCfg(text, k, v) // without these, Prism opens its first-run questions instead of the game
		}
	}
	return text
}

// offlineAccounts copies the signed-in player and leaves out every key (token) to the account. Prism only has to see
// that somebody who owns Minecraft signed in on this computer once.
func offlineAccounts(text string) ([]byte, error) {
	var all struct {
		Accounts []map[string]any `json:"accounts"`
	}
	json.Unmarshal([]byte(text), &all)
	var pick map[string]any
	for _, a := range all.Accounts {
		own, _ := a["entitlement"].(map[string]any)
		if active, _ := a["active"].(bool); a["type"] == "MSA" && own["ownsMinecraft"] == true && (pick == nil || active) {
			pick = a
		}
	}
	if pick == nil {
		return nil, fmt.Errorf("nobody has signed in yet")
	}
	pick["active"] = true
	for _, k := range []string{"msa", "utoken", "xrp-main", "xrp-mc", "ygg"} {
		t, ok := pick[k].(map[string]any)
		if !ok {
			continue
		}
		delete(t, "extra")
		for _, secret := range []string{"token", "refresh_token"} {
			if t[secret] != nil {
				t[secret] = "offline"
			}
		}
	}
	return json.MarshalIndent(map[string]any{"formatVersion": 3, "accounts": []any{pick}}, "", "    ")
}

// linkTo makes "at" a second door into the folder "to". What it replaces can only be a link or an empty folder:
// os.Remove refuses a folder that holds anything.
func linkTo(to, at string) error {
	if now, err := os.Readlink(at); err == nil && samePath(now, to) {
		return nil
	}
	if _, err := os.Lstat(at); err == nil {
		if err := os.Remove(at); err != nil {
			return err
		}
	}
	return makeLink(to, at)
}

func samePath(a, b string) bool {
	a, b = filepath.Clean(strings.TrimPrefix(a, `\\?\`)), filepath.Clean(strings.TrimPrefix(b, `\\?\`))
	return a == b || runtime.GOOS == "windows" && strings.EqualFold(a, b)
}

func copyFile(from, to string) error {
	f, err := os.Open(from)
	if err != nil {
		return err
	}
	defer f.Close()
	return writeFrom(to, f, 0o644)
}
