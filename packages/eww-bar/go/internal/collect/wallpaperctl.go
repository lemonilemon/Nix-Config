package collect

import (
	"bufio"
	"bytes"
	"crypto/sha1"
	"encoding/binary"
	"encoding/hex"
	"io"
	"os"
	"path/filepath"
	"sort"
	"strconv"
	"strings"
	"time"
)

// The impure half of the wallpaper picker: scanning the directory, building
// thumbnails, and asking awww to change the wallpaper.

// wallpaperExtensions is awww-decodable only, and notably does NOT include
// .jxl. Adding one it cannot decode puts a broken tile in the picker.
var wallpaperExtensions = map[string]bool{
	".jpg": true, ".jpeg": true, ".png": true, ".gif": true,
	".webp": true, ".bmp": true, ".tiff": true,
}

// awwwTransition are calibration values: grow-from-top-right matches where the
// picker popup sits, so the new wallpaper appears to expand out of it.
var awwwTransition = []string{
	"--transition-type", "grow",
	"--transition-pos", "top-right",
	"--transition-duration", "0.8",
	"--transition-fps", "60",
}

// Covers awww caching every frame of a large animation the first time it is set.
const awwwTimeout = 2 * time.Minute

// magickTimeout is per IMAGE, and a cold cache pays it once per wallpaper.
const magickTimeout = 15 * time.Second

func wallpaperDir() string { return expandUser("~/Pictures/wallpapers") }
func thumbDir() string     { return expandUser("~/.cache/eww-bar/wallpaper-thumbs") }

// DirEntryInfo is the part of a directory listing these collectors use.
type DirEntryInfo struct {
	Path    string
	IsFile  bool
	MtimeNS int64
	Size    int64
}

// The remaining filesystem seams. ListDir and ResolvePath are separate from
// ReadTextFile because the picker needs metadata and symlink resolution.
var (
	ListDir = func(dir string) ([]DirEntryInfo, bool) {
		entries, err := os.ReadDir(dir)
		if err != nil {
			return nil, false
		}
		listing := make([]DirEntryInfo, 0, len(entries))
		for _, entry := range entries {
			full := filepath.Join(dir, entry.Name())
			// os.Stat, NOT entry.Info(): Info is an lstat, so a symlink reports as
			// not-a-regular-file and drops out of the picker. pathlib's is_file() and
			// stat() both FOLLOW links, and the seed wallpaper this repo deploys is a
			// Home Manager store symlink. No unit test could see this -- the fixture
			// stubs ListDir.
			info, err := os.Stat(full)
			if err != nil {
				// A broken symlink, excluded in Python too.
				continue
			}
			listing = append(listing, DirEntryInfo{
				Path:    full,
				IsFile:  info.Mode().IsRegular(),
				MtimeNS: info.ModTime().UnixNano(),
				Size:    info.Size(),
			})
		}
		return listing, true
	}

	ResolvePath = func(path string) (string, bool) {
		resolved, err := filepath.EvalSymlinks(path)
		if err != nil {
			return "", false
		}
		absolute, err := filepath.Abs(resolved)
		if err != nil {
			return "", false
		}
		return absolute, true
	}

	FileExists = func(path string) bool {
		_, err := os.Stat(path)
		return err == nil
	}
)

// ScanWallpaperFiles sorts, because Path.iterdir does not and the picker grid would
// otherwise reshuffle on every rescan. The sort is on the full path.
func ScanWallpaperFiles(dir string) []string {
	if dir == "" {
		dir = wallpaperDir()
	}
	entries, ok := ListDir(dir)
	if !ok {
		return []string{}
	}
	sort.Slice(entries, func(a, b int) bool { return entries[a].Path < entries[b].Path })

	files := []string{}
	for _, entry := range entries {
		if !entry.IsFile {
			continue
		}
		if wallpaperExtensions[strings.ToLower(filepath.Ext(entry.Path))] {
			files = append(files, entry.Path)
		}
	}
	return files
}

// ThumbCachePath's digest input is EXACTLY "<path>:<mtime_ns>:<size>". Getting any
// part wrong -- the separator, the field order, nanoseconds versus seconds --
// invalidates every cached thumbnail at once, at up to 15 s each to rebuild.
func ThumbCachePath(path string, mtimeNS, size int64) string {
	digest := sha1.Sum([]byte(
		path + ":" + strconv.FormatInt(mtimeNS, 10) + ":" + strconv.FormatInt(size, 10)))
	return filepath.Join(thumbDir(), hex.EncodeToString(digest[:])+".png")
}

// EnsureThumbnail returns "" on any failure, so the picker renders a tile with no
// image rather than breaking.
func EnsureThumbnail(path string) string {
	info, ok := statFor(path)
	if !ok {
		return ""
	}
	thumb := ThumbCachePath(path, info.MtimeNS, info.Size)
	if FileExists(thumb) {
		return thumb
	}

	// "[0]" takes the first frame, which is what makes an animated GIF produce
	// a still rather than a multi-frame PNG.
	source := path + "[0]"
	if webpFirstFrameIsFull(path) {
		frame := thumb + ".frame.webp"
		defer RemoveFile(frame)
		if RunStatus(magickTimeout, "webpmux", "-get", "frame", "1", path, "-o", frame) == 0 {
			source = frame
		}
	}
	RunStatus(magickTimeout, "magick", source,
		"-thumbnail", "320x200^", "-gravity", "center", "-extent", "320x200", thumb)

	if !FileExists(thumb) {
		return ""
	}
	return thumb
}

// IsAnimatedImage applies awww's rule, by content rather than extension: any GIF,
// a WebP whose VP8X flags set the animation bit, or a PNG with an acTL chunk
// before its first IDAT.
var IsAnimatedImage = func(path string) bool {
	file, err := os.Open(path)
	if err != nil {
		return false
	}
	defer file.Close()
	return isAnimatedImage(bufio.NewReader(file))
}

var pngSignature = []byte("\x89PNG\r\n\x1a\n")

func isAnimatedImage(r *bufio.Reader) bool {
	header, _ := r.Peek(21)
	switch {
	case bytes.HasPrefix(header, []byte("GIF87a")), bytes.HasPrefix(header, []byte("GIF89a")):
		return true
	case len(header) == 21 && string(header[0:4]) == "RIFF" &&
		string(header[8:12]) == "WEBP" && string(header[12:16]) == "VP8X":
		return header[20]&0x02 != 0
	case bytes.HasPrefix(header, pngSignature):
		return pngHasAnimationControl(r)
	}
	return false
}

func pngHasAnimationControl(r *bufio.Reader) bool {
	if _, err := r.Discard(len(pngSignature)); err != nil {
		return false
	}
	var chunk [8]byte
	for {
		if _, err := io.ReadFull(r, chunk[:]); err != nil {
			return false
		}
		switch string(chunk[4:8]) {
		case "acTL":
			return true
		case "IDAT", "IEND":
			return false
		}
		// Data length plus the 4-byte CRC.
		if _, err := r.Discard(int(binary.BigEndian.Uint32(chunk[0:4])) + 4); err != nil {
			return false
		}
	}
}

// webpFirstFrameIsFull reports whether path is an animated WebP whose first frame
// sits at the origin and spans the whole canvas, so that frame alone is the
// complete first picture.
func webpFirstFrameIsFull(path string) bool {
	file, err := os.Open(path)
	if err != nil {
		return false
	}
	defer file.Close()
	return firstWebPFrameIsFull(bufio.NewReader(file))
}

func firstWebPFrameIsFull(r *bufio.Reader) bool {
	var header [12]byte
	if _, err := io.ReadFull(r, header[:]); err != nil ||
		string(header[0:4]) != "RIFF" || string(header[8:12]) != "WEBP" {
		return false
	}
	var canvasWidth, canvasHeight uint32
	var chunk [8]byte
	for {
		if _, err := io.ReadFull(r, chunk[:]); err != nil {
			return false
		}
		kind, size := string(chunk[0:4]), binary.LittleEndian.Uint32(chunk[4:8])
		switch {
		case kind == "VP8X" && size == 10:
			var vp8x [10]byte
			if _, err := io.ReadFull(r, vp8x[:]); err != nil || vp8x[0]&0x02 == 0 {
				return false
			}
			canvasWidth, canvasHeight = uint24(vp8x[4:7])+1, uint24(vp8x[7:10])+1
			continue
		case canvasWidth == 0:
			return false
		case kind == "ANMF":
			var frame [12]byte
			if _, err := io.ReadFull(r, frame[:]); err != nil {
				return false
			}
			return uint24(frame[0:3]) == 0 && uint24(frame[3:6]) == 0 &&
				uint24(frame[6:9])+1 == canvasWidth && uint24(frame[9:12])+1 == canvasHeight
		}
		// Chunk payloads are padded to an even length.
		if _, err := r.Discard(int(size + size&1)); err != nil {
			return false
		}
	}
}

func uint24(b []byte) uint32 {
	return uint32(b[0]) | uint32(b[1])<<8 | uint32(b[2])<<16
}

func statFor(path string) (DirEntryInfo, bool) {
	entries, ok := ListDir(filepath.Dir(path))
	if !ok {
		return DirEntryInfo{}, false
	}
	for _, entry := range entries {
		if entry.Path == path {
			return entry, true
		}
	}
	return DirEntryInfo{}, false
}

// realPath is the resolved target, or "" for an empty input or an unresolvable
// path. The empty-string guard is redundant and kept: it states that "no current
// wallpaper" is not a path lookup, at the point it applies.
func realPath(path string) string {
	if path == "" {
		return ""
	}
	resolved, ok := ResolvePath(path)
	if !ok {
		return ""
	}
	return resolved
}

type Wallpaper struct {
	Current string            `json:"current"`
	Count   int               `json:"count"`
	Rows    [][]WallpaperItem `json:"rows"`
}

func CollectWallpaper() Wallpaper {
	current := ParseAwwwQuery(RunText(defaultTimeout, "awww", "query"))
	items := WallpaperItems(ScanWallpaperFiles(""), current, realPath, EnsureThumbnail, IsAnimatedImage)
	return Wallpaper{
		Current: current,
		Count:   len(items),
		Rows:    RowsFromItems(items, wallpaperColumns),
	}
}

// PersistCurrentWallpaper records the wallpaper now on screen for awww-init to
// redraw at the next login: awww-daemon runs with --no-cache, so this file, not the
// daemon's own cache, is what carries a pick across logins.
//
// Called from the control serve loop, NOT from SetWallpaper: the golden replay pins
// SetWallpaper's and ControlHandle's journals byte-for-byte.
func PersistCurrentWallpaper(current string) {
	if current == "" {
		return
	}
	// Trailing newline so $(cat ...) in awww-init strips it cleanly.
	_ = WriteTextFile(expandUser("~/.local/state/awww/current-wallpaper"), current+"\n")
}

// SetWallpaper swallows the awww failure: the picker re-reads the state afterwards
// either way, so a failed change shows as the old wallpaper still being active.
func SetWallpaper(path string) (Wallpaper, error) {
	if path == "" {
		return Wallpaper{}, errValue("wallpaper set requires a path")
	}
	RunStatus(awwwTimeout, "awww", append([]string{"img", path}, awwwTransition...)...)
	return CollectWallpaper(), nil
}
