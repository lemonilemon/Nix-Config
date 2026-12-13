package collect

import (
	"bufio"
	"encoding/binary"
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

// TestFirstWebPFrameIsFull pins when the picker may thumbnail frame 1 alone: only
// when that frame is the whole first picture, not a patch over a smaller area.
func TestFirstWebPFrameIsFull(t *testing.T) {
	u24 := func(n int) string { return string([]byte{byte(n), byte(n >> 8), byte(n >> 16)}) }
	chunk := func(kind, payload string) string {
		size := string(binary.LittleEndian.AppendUint32(nil, uint32(len(payload))))
		return kind + size + payload + strings.Repeat("\x00", len(payload)%2)
	}
	riff := func(chunks ...string) string {
		body := "WEBP" + strings.Join(chunks, "")
		return "RIFF" + string(binary.LittleEndian.AppendUint32(nil, uint32(len(body)))) + body
	}
	vp8x := func(flags byte) string { return chunk("VP8X", string([]byte{flags, 0, 0, 0})+u24(39)+u24(29)) }
	anim := chunk("ANIM", strings.Repeat("\x00", 6))
	anmf := func(x, y, w, h int) string {
		return chunk("ANMF", u24(x/2)+u24(y/2)+u24(w-1)+u24(h-1)+u24(50)+"\x00"+chunk("VP8 ", "data"))
	}
	full := riff(vp8x(0x02), anim, anmf(0, 0, 40, 30))

	cases := map[string]struct {
		content string
		want    bool
	}{
		"full first frame":       {full, true},
		"odd-sized ICCP first":   {riff(vp8x(0x22), chunk("ICCP", "abc"), anim, anmf(0, 0, 40, 30)), true},
		"offset first frame":     {riff(vp8x(0x02), anim, anmf(2, 0, 38, 30)), false},
		"smaller first frame":    {riff(vp8x(0x02), anim, anmf(0, 0, 40, 20)), false},
		"still VP8X image":       {riff(vp8x(0x10), chunk("VP8 ", "data")), false},
		"simple WebP":            {riff(chunk("VP8 ", "data")), false},
		"cut inside first frame": {full[:len(full)-20], false},
		"PNG":                    {string(pngSignature) + strings.Repeat("\x00", 30), false},
	}
	for name, tc := range cases {
		if got := firstWebPFrameIsFull(bufio.NewReader(strings.NewReader(tc.content))); got != tc.want {
			t.Errorf("%s: got %v, want %v", name, got, tc.want)
		}
	}
	if webpFirstFrameIsFull(filepath.Join(t.TempDir(), "missing.webp")) {
		t.Error("a missing file was reported as an animated WebP")
	}
}
