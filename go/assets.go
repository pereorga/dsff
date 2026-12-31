package main

import (
	"bytes"
	"crypto/sha256"
	"encoding/hex"
	"net/http"
	"os"
	"strconv"
	"strings"
	"time"
)

// Snapshot the small bundles and their compressed variants together at startup.
// The version used in HTML always refers to the same bytes served by this process.
type asset struct {
	contentType string
	version     string
	plain       []byte
	brotli      []byte
	gzip        []byte
}

func loadAsset(path, contentType string) asset {
	plain, err := os.ReadFile(path)
	if err != nil {
		return asset{}
	}
	hash := sha256.Sum256(plain)
	br, _ := os.ReadFile(path + ".br")
	gz, _ := os.ReadFile(path + ".gz")
	return asset{contentType: contentType, version: hex.EncodeToString(hash[:6]), plain: plain, brotli: br, gzip: gz}
}

// Prefer Brotli on equal quality, and don't serve an explicitly disabled encoding.
func (a asset) representation(header string) ([]byte, string) {
	var br, gz float64
	for item := range strings.SplitSeq(header, ",") {
		name, param, _ := strings.Cut(item, ";")
		q := 1.0
		if value, ok := strings.CutPrefix(strings.TrimSpace(param), "q="); ok {
			q, _ = strconv.ParseFloat(value, 64)
		}
		switch strings.ToLower(strings.TrimSpace(name)) {
		case "br":
			br = q
		case "gzip":
			gz = q
		}
	}
	if a.brotli != nil && br > 0 && (br >= gz || a.gzip == nil) {
		return a.brotli, "br"
	}
	if a.gzip != nil && gz > 0 {
		return a.gzip, "gzip"
	}
	return a.plain, ""
}

func (a asset) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	if a.plain == nil {
		http.NotFound(w, r)
		return
	}
	if r.URL.Query().Get("v") == a.version {
		w.Header().Set("Cache-Control", "public, max-age=31536000, immutable")
	} else {
		w.Header().Set("Cache-Control", "no-cache")
	}
	data, encoding := a.representation(r.Header.Get("Accept-Encoding"))
	w.Header().Set("Content-Type", a.contentType)
	w.Header().Set("Vary", "Accept-Encoding")
	w.Header().Set("ETag", `"`+a.version+encoding+`"`)
	if encoding != "" {
		w.Header().Set("Content-Encoding", encoding)
	}
	http.ServeContent(w, r, r.URL.Path, time.Time{}, bytes.NewReader(data))
}
