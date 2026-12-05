package main

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

const sampleVDF = `"libraryfolders"
{
	"0"
	{
		"path"		"C:\\Program Files (x86)\\Steam"
		"label"		""
		"apps"
		{
			"228980"		"0"
		}
	}
	"1"
	{
		"path"		"D:\\SteamLibrary"
		"apps"
		{
			"221100"		"15821034290"
		}
	}
}
`

func TestLibraryPaths(t *testing.T) {
	got := libraryPaths(sampleVDF)
	if len(got) != 2 || got[0] != `C:\Program Files (x86)\Steam` || got[1] != `D:\SteamLibrary` {
		t.Fatalf("paths %q", got)
	}
}

// TestFindGameInOtherLibrary: Steam on one drive, DayZ in a library it lists on another.
func TestFindGameInOtherLibrary(t *testing.T) {
	steam, lib := t.TempDir(), t.TempDir()
	os.MkdirAll(filepath.Join(steam, "steamapps"), 0o755)
	vdf := "\"libraryfolders\"\n{\n\t\"0\" { \"path\" \"" + steam + "\" }\n\t\"1\" { \"path\" \"" + lib + "\" }\n}\n"
	os.WriteFile(filepath.Join(steam, "steamapps", "libraryfolders.vdf"), []byte(vdf), 0o644)
	want := filepath.Join(lib, "steamapps", "common", "DayZ")
	os.MkdirAll(want, 0o755)
	got, err := findGame([]string{steam})
	if err != nil || got != want {
		t.Fatalf("got %q, %v; want %q", got, err, want)
	}
	if _, err := findGame([]string{t.TempDir()}); err == nil {
		t.Fatal("found DayZ where there is none")
	}
}

func TestFindGameFallsBackToServer(t *testing.T) {
	steam := t.TempDir()
	want := filepath.Join(steam, "steamapps", "common", "DayZServer")
	os.MkdirAll(want, 0o755)
	if got, err := findGame([]string{steam}); err != nil || got != want {
		t.Fatalf("got %q, %v", got, err)
	}
}

func TestAskWorld(t *testing.T) {
	layers := map[string]*layer{
		"b": {dir: "dz/worlds/enoch/data/layers"},
		"a": {dir: "dz/worlds/chernarusplus/data/layers"},
	}
	var out strings.Builder
	l, name, err := askWorld(layers, strings.NewReader("9\nfoo\n2\n"), &out)
	if err != nil || name != "enoch" || l != layers["b"] {
		t.Fatalf("got %q, %v", name, err)
	}
	if !strings.Contains(out.String(), "1) chernarusplus") || !strings.Contains(out.String(), "2) enoch") || strings.Count(out.String(), "Which map") != 3 {
		t.Fatalf("prompt:\n%s", out.String())
	}
	if _, _, err := askWorld(layers, strings.NewReader(""), &out); err == nil {
		t.Fatal("no answer accepted")
	}
}

func TestSatelliteOnly(t *testing.T) {
	layers := map[string]*layer{
		"1": {dir: "dz/worlds/enoch/data/layers"},
		"2": {dir: "dz/worlds/enoch/data/usermap"},
		"3": {dir: "dz/gear/navigation/data/usermap"},
		"4": {dir: "dz/worlds/sakhal/data/layers"},
	}
	got := satelliteOnly(layers)
	if len(got) != 2 || got["1"] == nil || got["4"] == nil {
		t.Fatalf("kept %v", got)
	}
	// A folder of extracted tiles (no layers folder) is kept as it is.
	plain := map[string]*layer{"x": {dir: "C:/tiles"}}
	if len(satelliteOnly(plain)) != 1 {
		t.Fatal("dropped extracted tiles")
	}
}
