package main

import (
	"errors"
	"os"
	"path/filepath"
	"regexp"
	"runtime"
	"strings"
)

// Finding DayZ without being told where it is: Steam lists its libraries
// (other drives included) in steamapps/libraryfolders.vdf, and DayZ is
// steamapps/common/DayZ in one of them.

// gameFolders are the Steam folders that hold the maps: the game, else the
// dedicated server.
var gameFolders = []string{"DayZ", "DayZServer"}

// vdfPath matches a library's "path" line in libraryfolders.vdf.
var vdfPath = regexp.MustCompile(`"path"\s+"((?:[^"\\]|\\.)*)"`)

// libraryPaths is every library folder libraryfolders.vdf lists, in order.
func libraryPaths(vdf string) []string {
	var paths []string
	for _, m := range vdfPath.FindAllStringSubmatch(vdf, -1) {
		paths = append(paths, strings.ReplaceAll(m[1], `\\`, `\`))
	}
	return paths
}

// steamRoots is where Steam itself is installed by default on this
// computer. Its libraryfolders.vdf lists the other libraries (games kept
// on another drive), so DayZ is found there too.
func steamRoots() []string {
	home, _ := os.UserHomeDir()
	switch runtime.GOOS {
	case "windows":
		var roots []string
		for _, env := range []string{"ProgramFiles(x86)", "ProgramFiles"} {
			if d := os.Getenv(env); d != "" {
				roots = append(roots, filepath.Join(d, "Steam"))
			}
		}
		return roots
	case "darwin":
		return []string{filepath.Join(home, "Library", "Application Support", "Steam")}
	default:
		return []string{filepath.Join(home, ".local", "share", "Steam"), filepath.Join(home, ".steam", "steam"),
			filepath.Join(home, ".var", "app", "com.valvesoftware.Steam", ".local", "share", "Steam")}
	}
}

// findGame is the DayZ folder in the first Steam library (of those the
// Steam installs in roots list, and the installs themselves) that has it.
func findGame(roots []string) (string, error) {
	seen := map[string]bool{}
	var libs []string
	add := func(p string) {
		k := strings.ToLower(filepath.Clean(p))
		if p != "" && !seen[k] {
			seen[k] = true
			libs = append(libs, p)
		}
	}
	for _, r := range roots {
		if b, err := os.ReadFile(filepath.Join(r, "steamapps", "libraryfolders.vdf")); err == nil {
			for _, p := range libraryPaths(string(b)) {
				add(p)
			}
		}
		add(r)
	}
	for _, game := range gameFolders {
		for _, lib := range libs {
			d := filepath.Join(lib, "steamapps", "common", game)
			if fi, err := os.Stat(d); err == nil && fi.IsDir() {
				return d, nil
			}
		}
	}
	return "", errors.New("couldn't find DayZ in any Steam library; give its folder: satmap \"<path to DayZ>\"")
}
