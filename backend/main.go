// This is an EXAMPLE backend written in Go. The plugin backend is
// language-agnostic — you can replace this entire directory with any HTTP
// server (Python, Node.js, Rust, Java, etc.) as long as it:
//
//  1. Serves GET /main.js        → returns the frontend bundle
//  2. Serves GET /healthz        → returns 200 OK
//  3. Handles your API routes    → under /api/...
//  4. Reads the OpenEverest-Delegated-Token header → a token to call the
//     OpenEverest API as the signed-in user
//
// core.go shows how to find OpenEverest (OPENEVEREST_URL,
// OPENEVEREST_NAMESPACE) and read the delegated user token.
package main

import (
	"crypto/sha256"
	"embed"
	"encoding/hex"
	"encoding/json"
	"log"
	"net/http"
	"os"
	"sync"
)

// dist/main.js is copied from the frontend build during the Docker build.
//
//go:embed dist/main.js
var distFS embed.FS

//go:embed dist/icon.png
var iconData []byte

// ---------------------------------------------------------------------------
// Configuration
// ---------------------------------------------------------------------------

// core is where OpenEverest is, set once at startup (see core.go).
var core coreLocation

func listenPort() string {
	if p := os.Getenv("PORT"); p != "" {
		return p
	}
	return "8080"
}

// ---------------------------------------------------------------------------
// Helpers
// ---------------------------------------------------------------------------

func writeJSON(w http.ResponseWriter, v any) {
	w.Header().Set("Content-Type", "application/json")
	if err := json.NewEncoder(w).Encode(v); err != nil {
		log.Printf("writeJSON error: %v", err)
	}
}

func apiError(w http.ResponseWriter, status int, msg string) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(map[string]string{"error": msg})
}

// ---------------------------------------------------------------------------
// Handlers
// ---------------------------------------------------------------------------

// GET /api/hello — example endpoint.
func handleHello(w http.ResponseWriter, r *http.Request) {
	// userToken is the delegated user token core's plugin proxy forwards.
	// Call the OpenEverest API at core.URL with it, as a bearer token, to act
	// for the signed-in user; the Plugin's spec.access.delegated.permissions
	// bound what it may do. When a call fails to connect, add core.urlHint()
	// to the error so it says what to set.
	_ = userToken(r)

	writeJSON(w, map[string]string{
		"message": "Hello from my-plugin backend!",
	})
}

// GET /healthz — liveness/readiness probe.
func handleHealthz(w http.ResponseWriter, _ *http.Request) {
	w.WriteHeader(http.StatusOK)
	_, _ = w.Write([]byte("ok"))
}

// bundleData and bundleETag are computed once: the frontend is embedded, so it
// never changes for the lifetime of the process (a new release ships a new
// image, hence a new process with a new ETag).
var (
	bundleData    []byte
	bundleDataErr error
	bundleETag    string
	bundleOnce    sync.Once
)

func loadBundle() {
	bundleData, bundleDataErr = distFS.ReadFile("dist/main.js")
	if bundleDataErr == nil {
		sum := sha256.Sum256(bundleData)
		bundleETag = `"` + hex.EncodeToString(sum[:]) + `"`
	}
}

// GET /main.js — serves the frontend bundle.
//
// The URL is stable (`main.js`), so we can't rely on a hashed filename to bust
// the browser cache on release. Instead we serve a content-addressed ETag with
// `no-cache`: the browser revalidates on every load and gets a cheap 304 when
// the bundle is unchanged, but picks up a new release immediately.
func handleBundle(w http.ResponseWriter, r *http.Request) {
	bundleOnce.Do(loadBundle)
	if bundleDataErr != nil {
		http.Error(w, "bundle not found", http.StatusNotFound)
		return
	}
	w.Header().Set("Content-Type", "application/javascript")
	w.Header().Set("Cache-Control", "no-cache")
	w.Header().Set("ETag", bundleETag)
	if r.Header.Get("If-None-Match") == bundleETag {
		w.WriteHeader(http.StatusNotModified)
		return
	}
	_, _ = w.Write(bundleData)
}

// GET /icon.png — serves the plugin icon.
func handleIcon(w http.ResponseWriter, _ *http.Request) {
	w.Header().Set("Content-Type", "image/png")
	w.Header().Set("Cache-Control", "public, max-age=86400")
	_, _ = w.Write(iconData)
}

// ---------------------------------------------------------------------------
// Main
// ---------------------------------------------------------------------------

func main() {
	var err error
	if core, err = locateCore(os.Getenv); err != nil {
		log.Fatal(err)
	}

	mux := http.NewServeMux()

	// Frontend bundle.
	mux.HandleFunc("GET /main.js", handleBundle)

	// Plugin icon.
	mux.HandleFunc("GET /icon.png", handleIcon)

	// Health check.
	mux.HandleFunc("GET /healthz", handleHealthz)

	// Plugin API routes — add your handlers here.
	mux.HandleFunc("GET /api/hello", handleHello)

	port := listenPort()
	log.Printf("my-plugin backend listening on :%s (OpenEverest API: %s, namespace %s)", port, core.URL, core.Namespace)
	if err := http.ListenAndServe(":"+port, mux); err != nil {
		log.Fatalf("server error: %v", err)
	}
}
