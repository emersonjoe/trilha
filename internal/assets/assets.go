// Package assets is what the runtime and the CLI have to agree on about static
// files: the media type, the version, and the manifest of the files a binary
// does not carry (#346).
package assets

import (
	"fmt"
	"hash"
	"hash/fnv"
	"io"
	"strings"
)

// ManifestFile is the manifest, inside public/.
const ManifestFile = "assets.manifest.json"

// ExternalMark is the empty file that keeps a folder of public/ out of the
// binary.
const ExternalMark = ".external"

// Entry is one file of the manifest.
type Entry struct {
	V    string `json:"v"`
	Size int64  `json:"size"`
}

// Manifest maps a URL path ("/models/hero.glb") to its entry.
type Manifest map[string]Entry

// Hash is the digest a version is made of.
func Hash() hash.Hash64 { return fnv.New64a() }

// Version is the fingerprint in "?v=". Content identity, not a signature: 32
// bits are plenty to tell two versions of the same file apart, and short URLs
// read better.
func Version(h hash.Hash64) string { return fmt.Sprintf("%08x", uint32(h.Sum64())) }

// VersionOf reads r to the end.
func VersionOf(r io.Reader) (string, error) {
	h := Hash()
	if _, err := io.Copy(h, r); err != nil {
		return "", err
	}
	return Version(h), nil
}

// ByName says whether somebody asks for a file by its name: not what is only
// for the editor or the app, nor the compressed copy of a file that exists.
func ByName(urlPath string, exists func(string) bool) bool {
	for _, ext := range []string{".gz", ".br"} {
		if original, ok := strings.CutSuffix(urlPath, ext); ok && exists(original) {
			return false
		}
	}
	return !strings.HasSuffix(urlPath, ".d.ts") && urlPath != "/"+ManifestFile
}

// Types is the media type of each extension the framework knows.
var Types = map[string]string{
	".html": "text/html; charset=utf-8", ".htm": "text/html; charset=utf-8",
	".css": "text/css; charset=utf-8", ".txt": "text/plain; charset=utf-8",
	".js": "text/javascript; charset=utf-8", ".mjs": "text/javascript; charset=utf-8",
	".json": "application/json", ".map": "application/json",
	".webmanifest": "application/manifest+json", ".wasm": "application/wasm",
	".xml": "text/xml; charset=utf-8", ".pdf": "application/pdf",

	".svg": "image/svg+xml", ".png": "image/png", ".jpg": "image/jpeg", ".jpeg": "image/jpeg",
	".gif": "image/gif", ".webp": "image/webp", ".avif": "image/avif", ".ico": "image/x-icon",
	".woff2": "font/woff2", ".woff": "font/woff", ".ttf": "font/ttf", ".otf": "font/otf",

	".mp3": "audio/mpeg", ".m4a": "audio/mp4", ".aac": "audio/aac", ".ogg": "audio/ogg",
	".oga": "audio/ogg", ".opus": "audio/ogg", ".wav": "audio/wav", ".flac": "audio/flac",
	".weba": "audio/webm", ".webm": "video/webm", ".mp4": "video/mp4", ".ogv": "video/ogg",

	".gltf": "model/gltf+json", ".glb": "model/gltf-binary",
	".ktx2": "image/ktx2", ".ktx": "image/ktx", ".hdr": "image/vnd.radiance", ".exr": "image/x-exr",
	// No registered type: the loaders read the bytes and do not look at it.
	".bin": "application/octet-stream", ".drc": "application/octet-stream", ".basis": "application/octet-stream",
}
