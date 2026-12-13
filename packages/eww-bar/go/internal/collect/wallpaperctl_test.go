package collect

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// TestListDirFollowsSymlinks pins the bug the shadow-daemon comparison found.
//
// No fixture-driven test can cover this: InstallFixture replaces ListDir
// wholesale, so the real implementation -- where the lstat-versus-stat choice
// lives -- is only exercised against a real filesystem. This repo deploys its
// seed wallpaper as a Home Manager store symlink, so an lstat here silently
// removes a wallpaper from the picker.
func TestListDirFollowsSymlinks(t *testing.T) {
	dir := t.TempDir()
	target := filepath.Join(t.TempDir(), "real.png")
	if err := os.WriteFile(target, []byte("x"), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(dir, "plain.png"), []byte("y"), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := os.Symlink(target, filepath.Join(dir, "linked.png")); err != nil {
		t.Fatal(err)
	}
	if err := os.Symlink(filepath.Join(dir, "gone.png"), filepath.Join(dir, "broken.png")); err != nil {
		t.Fatal(err)
	}
	if err := os.Mkdir(filepath.Join(dir, "sub.png"), 0o755); err != nil {
		t.Fatal(err)
	}

	files := ScanWallpaperFiles(dir)
	got := map[string]bool{}
	for _, path := range files {
		got[filepath.Base(path)] = true
	}

	if !got["linked.png"] {
		t.Error("a symlinked wallpaper was dropped; ListDir is lstat-ing")
	}
	if !got["plain.png"] {
		t.Error("a plain file was dropped")
	}
	if got["broken.png"] {
		t.Error("a broken symlink was listed; is_file() is False for one")
	}
	if got["sub.png"] {
		t.Error("a directory was listed as a wallpaper")
	}
	if len(files) != 2 {
		t.Errorf("expected exactly plain.png and linked.png, got %v", files)
	}
}

// TestPersistCurrentWallpaper pins the collect half of the login-reveal
// contract: awww-daemon runs with --no-cache, so this state file is the only
// thing that carries a wallpaper across logins. The write goes through the
// WriteTextFile seam (fixtures intercept it) and ends in a newline so
// $(cat ...) in awww-init strips it cleanly; an empty current -- awww query
// gave nothing back -- must not clobber a previous pick.
func TestPersistCurrentWallpaper(t *testing.T) {
	prevWrite := WriteTextFile
	t.Cleanup(func() { WriteTextFile = prevWrite })
	writes := map[string]string{}
	WriteTextFile = func(path, text string) error {
		writes[path] = text
		return nil
	}

	PersistCurrentWallpaper("/w/a.png")
	want := expandUser("~/.local/state/awww/current-wallpaper")
	if got := writes[want]; got != "/w/a.png\n" {
		t.Errorf("persisted %q at %q, want the path plus newline", got, want)
	}

	writes = map[string]string{}
	PersistCurrentWallpaper("")
	if len(writes) != 0 {
		t.Errorf("an empty current was persisted: %v", writes)
	}
}

// TestIsAnimatedImage pins the picker's badge to what awww will animate, which it
// decides by content: an extension says nothing about a WebP or PNG.
func TestIsAnimatedImage(t *testing.T) {
	chunk := func(kind string, size int) string {
		return string([]byte{0, 0, 0, byte(size)}) + kind + strings.Repeat("\x00", size+4)
	}
	webp := func(kind string, flags byte) string {
		return "RIFF\x00\x00\x00\x00WEBP" + kind + "\x0a\x00\x00\x00" + string([]byte{flags}) + strings.Repeat("\x00", 9)
	}
	png := string(pngSignature) + chunk("IHDR", 13)

	cases := map[string]struct {
		content string
		want    bool
	}{
		"anim.gif":     {"GIF89a" + strings.Repeat("\x00", 10), true},
		"old.gif":      {"GIF87a" + strings.Repeat("\x00", 10), true},
		"anim.webp":    {webp("VP8X", 0x02), true},
		"alpha.webp":   {webp("VP8X", 0x10), false},
		"simple.webp":  {webp("VP8 ", 0x02), false},
		"misnamed.png": {webp("VP8X", 0x12), true},
		"anim.png":     {png + chunk("acTL", 8) + chunk("IDAT", 4), true},
		"still.png":    {png + chunk("IDAT", 4), false},
		"late.png":     {png + chunk("IDAT", 4) + chunk("acTL", 8), false},
		"cut.png":      {png + "\x00\x00", false},
		"photo.jpg":    {"\xff\xd8\xff\xe0" + strings.Repeat("\x00", 20), false},
		"empty.gif":    {"", false},
	}

	dir := t.TempDir()
	for name, tc := range cases {
		path := filepath.Join(dir, name)
		if err := os.WriteFile(path, []byte(tc.content), 0o644); err != nil {
			t.Fatal(err)
		}
		if got := IsAnimatedImage(path); got != tc.want {
			t.Errorf("%s: animated = %v, want %v", name, got, tc.want)
		}
	}
	if IsAnimatedImage(filepath.Join(dir, "missing.gif")) {
		t.Error("a missing file reported as animated")
	}
}
