package main

import (
	"bytes"
	"encoding/base64"
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"strings"
)

type packInfo struct{ Name, Version, Minecraft, Forge string }

// parsePackToml reads the few fields we need from packwiz's pack.toml.
func parsePackToml(b []byte) packInfo {
	var p packInfo
	section := ""
	kv := regexp.MustCompile("^\\s*([A-Za-z0-9_-]+)\\s*=\\s*\"([^\"]*)\"")
	for _, l := range strings.Split(string(b), "\n") {
		t := strings.TrimSpace(l)
		if strings.HasPrefix(t, "[") {
			section = strings.Trim(t, "[] ")
			continue
		}
		m := kv.FindStringSubmatch(l)
		if m == nil {
			continue
		}
		switch {
		case section == "" && m[1] == "name":
			p.Name = m[2]
		case section == "" && m[1] == "version":
			p.Version = m[2]
		case section == "versions" && m[1] == "minecraft":
			p.Minecraft = m[2]
		case section == "versions" && m[1] == "forge":
			p.Forge = m[2]
		}
	}
	return p
}

const mmcPackTemplate = "{\n    \"components\": [\n        { \"cachedName\": \"LWJGL 3\", \"cachedVersion\": \"3.3.1\", \"cachedVolatile\": true, \"dependencyOnly\": true, \"uid\": \"org.lwjgl3\", \"version\": \"3.3.1\" },\n        { \"cachedName\": \"Minecraft\", \"cachedRequires\": [ { \"suggests\": \"3.3.1\", \"uid\": \"org.lwjgl3\" } ], \"cachedVersion\": \"%[1]s\", \"important\": true, \"uid\": \"net.minecraft\", \"version\": \"%[1]s\" },\n        { \"cachedName\": \"Forge\", \"cachedRequires\": [ { \"equals\": \"%[1]s\", \"uid\": \"net.minecraft\" } ], \"cachedVersion\": \"%[2]s\", \"uid\": \"net.minecraftforge\", \"version\": \"%[2]s\" }\n    ],\n    \"formatVersion\": 1\n}\n"

// instanceCfg returns instance.cfg with FleshCraft's settings applied and without any join-on-launch settings.
func instanceCfg(old string, ramMB int, packURL string) string {
	text := old
	pre := "\"$INST_JAVA\" -jar packwiz-installer-bootstrap.jar -g " + packURL
	if regexp.MustCompile("(?m)^ConfigVersion=").MatchString(text) {
		// Prism has saved this file before: it stores values with escaped quotes
		pre = strings.ReplaceAll(pre, "\"", "\\\"")
	}
	for _, kv := range [][2]string{
		{"InstanceType", "OneSix"}, {"name", instanceName}, {"iconKey", "fleshcraft"},
		{"notes", "Updates itself every time you press Launch. Just play."},
		{"OverrideCommands", "true"}, {"PreLaunchCommand", pre},
		{"OverrideMemory", "true"}, {"MinMemAlloc", "2048"}, {"MaxMemAlloc", fmt.Sprint(ramMB)}, {"LowMemWarning", "false"},
		{"AutomaticJava", "true"}, {"OverrideConsole", "true"}, {"ShowConsole", "false"}, {"AutoCloseConsole", "true"}, {"ShowConsoleOnError", "true"},
	} {
		text = setCfg(text, kv[0], kv[1])
	}
	text, _ = removeAutoJoin(text)
	return text
}

func makeInstance(st *state, lay layout, ramMB int) error {
	st.step(3, 5, "Getting the newest FleshCraft pack")
	if err := os.MkdirAll(lay.MC, 0o755); err != nil {
		return fmt.Errorf("couldn't create the FleshCraft folder (%v)", err)
	}
	pi := packInfo{Minecraft: "1.20.1", Forge: "47.4.26"}
	if b, err := get(packURL()); err == nil {
		got := parsePackToml(b)
		if got.Minecraft != "" && got.Forge != "" {
			pi = got
			st.say(fmt.Sprintf("   Newest pack: %s %s (Minecraft %s, Forge %s). It updates itself every time you play.", pi.Name, pi.Version, pi.Minecraft, pi.Forge))
		}
	} else {
		st.say("   (Couldn't read the pack right now; it will update itself the first time you play.)")
	}
	cfgPath := filepath.Join(lay.Inst, "instance.cfg")
	old := readText(cfgPath)
	if ramMB <= 0 {
		if v := getCfg(old, "MaxMemAlloc"); v != "" && old != "" {
			fmt.Sscan(v, &ramMB)
		}
		if ramMB <= 0 {
			ramMB = autoRAM(totalRAMMB())
		}
	}
	if err := os.WriteFile(cfgPath, []byte(instanceCfg(old, ramMB, packURL())), 0o644); err != nil {
		return fmt.Errorf("couldn't create the FleshCraft folder (%v)", err)
	}
	mmc := filepath.Join(lay.Inst, "mmc-pack.json")
	if pi.Minecraft != "" && pi.Forge != "" {
		if err := os.WriteFile(mmc, []byte(fmt.Sprintf(mmcPackTemplate, pi.Minecraft, pi.Forge)), 0o644); err != nil {
			return fmt.Errorf("couldn't create the FleshCraft folder (%v)", err)
		}
	}
	return nil
}

// servers.dat (uncompressed NBT) with one entry. The old file named the server "MagicLives".
const serversOldB64 = "CgAACQAHc2VydmVycwoAAAABCAACaXAAETE1LjIzNS40LjM3OjI1NjI4CAAEbmFtZQAKTWFnaWNMaXZlcwEADmFjY2VwdFRleHR1cmVzAQAA"
const serversNewB64 = "CgAACQAHc2VydmVycwoAAAABCAACaXAAETE1LjIzNS40LjM3OjI1NjI4CAAEbmFtZQAKRmxlc2hDcmFmdAEADmFjY2VwdFRleHR1cmVzAQAA"

// serversDat decides what servers.dat should hold. It only writes when the file is missing or is our old default,
// so a player's own server list is never touched.
func serversDat(existing []byte, exists bool) (out []byte, backup bool, write bool) {
	oldB, _ := base64.StdEncoding.DecodeString(serversOldB64)
	newB, _ := base64.StdEncoding.DecodeString(serversNewB64)
	if !exists || len(existing) == 0 {
		return newB, false, true
	}
	if bytes.Equal(existing, oldB) {
		return newB, true, true
	}
	return nil, false, false
}

const defaultOptions = "onboardAccessibility:false\nskipMultiplayerWarning:true\n"

func addServerListAndUpdater(st *state, lay layout) error {
	st.step(4, 5, "Adding the FleshCraft server to your Multiplayer list")
	sp := filepath.Join(lay.MC, "servers.dat")
	cur, err := os.ReadFile(sp)
	if out, backup, write := serversDat(cur, err == nil); write {
		if backup {
			os.WriteFile(sp+".before-fleshcraft", cur, 0o644)
		}
		os.WriteFile(sp, out, 0o644)
		st.say("   Added the FleshCraft server (" + serverAddr + ") to your Multiplayer list.")
	} else {
		st.say("   Your server list is kept.")
	}
	op := filepath.Join(lay.MC, "options.txt")
	if !fileExists(op) {
		os.WriteFile(op, []byte(defaultOptions), 0o644)
	}
	bs := filepath.Join(lay.MC, "packwiz-installer-bootstrap.jar")
	if !isZip(bs) {
		if err := download(st, bootstrapLatest, bs, "", nil); err != nil || !isZip(bs) {
			if err := download(st, bootstrapPinned, bs, bootstrapSHA256, nil); err != nil {
				return fmt.Errorf("couldn't download the pack updater (%v)", err)
			}
		}
	}
	st.setPercent(70)
	pi := filepath.Join(lay.MC, "packwiz-installer.jar")
	if !isZip(pi) {
		if err := download(st, installerLatest, pi, "", nil); err != nil || !isZip(pi) {
			os.Remove(pi) // the bootstrap fetches it by itself
		}
	}
	return nil
}

// stripAutoJoin removes join-on-launch settings from an existing install. Runs on every start.
func stripAutoJoin(st *state, lay layout) {
	p := filepath.Join(lay.Inst, "instance.cfg")
	text := readText(p)
	if text == "" {
		return
	}
	if out, changed := removeAutoJoin(text); changed {
		if err := os.WriteFile(p, []byte(out), 0o644); err == nil {
			st.say("   FleshCraft now opens to the main menu (the server stays in your Multiplayer list).")
		}
	}
}

func hasAccount(lay layout) bool {
	b, err := os.ReadFile(filepath.Join(lay.Data, "accounts.json"))
	return err == nil && bytes.Contains(b, []byte("\"type\""))
}
