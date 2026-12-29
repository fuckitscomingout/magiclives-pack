package main

import (
	"crypto/sha512"
	"encoding/hex"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"testing"
	"time"
)

func TestShaderDownload(t *testing.T) {
	const original = "the original shader"
	sum := sha512.Sum512([]byte(original))
	asked, answer := 0, func(w http.ResponseWriter) { w.Write([]byte(original)) }
	other := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) { w.Write([]byte(original)) }))
	defer other.Close()
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) { asked++; answer(w) }))
	defer srv.Close()
	host, wait := modrinth, fetchTime
	defer func() { modrinth, fetchTime = host, wait }()
	modrinth, fetchTime = srv.URL+"/", time.Second

	const on = "shaderPack=C.zip\nenableShaders=true\n"
	install := func(l *launcher, url string) string {
		t.Helper()
		dir := filepath.Join(t.TempDir(), "kit")
		makeTestKit(t, dir, "1", map[string]string{"pack/mods/a.jar": "a", "pack/config/oculus.properties": on})
		var list map[string]any
		json.Unmarshal([]byte(readText(filepath.Join(dir, kitListFile))), &list)
		list["keep"] = []string{"config/oculus.properties"}
		list["downloads"] = []download{{"shaderpacks/C.zip", "Shader", url, hex.EncodeToString(sum[:])}}
		b, _ := json.Marshal(list)
		os.WriteFile(filepath.Join(dir, kitListFile), b, 0o644)
		var err error
		if l.kit, err = readKit(dir); err != nil {
			t.Fatal(err)
		}
		if err := l.install(); err != nil {
			t.Fatalf("a shader that cannot be had must not stop the install: %v", err)
		}
		if readText(filepath.Join(l.lay.MC, "mods", "a.jar")) != "a" || fileExists(filepath.Join(l.lay.MC, "shaderpacks", "C.zip.new")) {
			t.Error("the install is not complete, or left half a file")
		}
		return readText(filepath.Join(l.lay.MC, "shaderpacks", "C.zip"))
	}
	good := srv.URL + "/C.zip"

	l := home(t)
	if got := install(l, good); got != original || readText(filepath.Join(l.lay.MC, "config", "oculus.properties")) != on {
		t.Errorf("a new install has no shader: %q", got)
	}
	if install(l, good); asked != 1 {
		t.Errorf("asked %d times for a file that is there", asked)
	}

	// whatever goes wrong, the install is complete without the shader, and the next one with the internet brings it
	for what, bad := range map[string]func(http.ResponseWriter){
		"damaged":   func(w http.ResponseWriter) { w.Write([]byte("something else")) },
		"not there": func(w http.ResponseWriter) { w.WriteHeader(404) },
		"too slow":  func(w http.ResponseWriter) { time.Sleep(1300 * time.Millisecond) },
		"cut off":   func(w http.ResponseWriter) { w.Header().Set("Content-Length", "19"); w.Write([]byte("the")) },
		"sent away": func(w http.ResponseWriter) { w.Header().Set("Location", other.URL); w.WriteHeader(302) },
	} {
		good200 := answer
		answer = bad
		l := home(t)
		if got := install(l, good); got != "" {
			t.Errorf("%s: got %q", what, got)
		}
		answer = good200
		if got := install(l, good); got != original {
			t.Errorf("after %s, a repair did not bring the shader: %q", what, got)
		}
	}
	if got := install(home(t), other.URL+"/C.zip"); got != "" {
		t.Error("downloaded from somewhere else than Modrinth")
	}

	// a player's own choice stays, and so does a file with the shader's name
	l = home(t)
	const own = "shaderPack=Spook.zip\nenableShaders=false\n"
	put(t, own, l.lay.MC, "config", "oculus.properties")
	put(t, "mine", l.lay.MC, "shaderpacks", "C.zip")
	if got := install(l, good); got != "mine" || readText(filepath.Join(l.lay.MC, "config", "oculus.properties")) != own {
		t.Errorf("an update changed the player's shader or settings: %q", got)
	}
}
