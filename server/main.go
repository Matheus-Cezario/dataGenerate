package main

import (
	"flag"
	"fmt"
	"mime"
	"net/http"
	"os"
	"path/filepath"
)

func main() {
	port := flag.Int("port", 9090, "HTTP server port")
	assetsDir := flag.String("dir", "assets", "Path to web assets directory")
	flag.Parse()

	// Ensure .wasm MIME type is properly registered
	_ = mime.AddExtensionType(".wasm", "application/wasm")
	_ = mime.AddExtensionType(".js", "application/javascript")
	_ = mime.AddExtensionType(".html", "text/html")
	_ = mime.AddExtensionType(".json", "application/json")
	_ = mime.AddExtensionType(".css", "text/css")

	// Resolve absolute path or verify folder exists
	resolvedDir := *assetsDir
	if _, err := os.Stat(resolvedDir); os.IsNotExist(err) {
		// Try relative to current executable or fallback
		if _, err := os.Stat(filepath.Join("server", "assets")); err == nil {
			resolvedDir = filepath.Join("server", "assets")
		}
	}

	addr := fmt.Sprintf(":%d", *port)
	fileServer := http.FileServer(http.Dir(resolvedDir))

	fmt.Println("==================================================")
	fmt.Printf("🚀 dataGenerate WebAssembly Server\n")
	fmt.Printf("📂 Serving directory: %s\n", resolvedDir)
	fmt.Printf("🌐 Local URL:         http://localhost:%d\n", *port)
	fmt.Println("==================================================")

	err := http.ListenAndServe(addr, fileServer)
	if err != nil {
		fmt.Fprintf(os.Stderr, "Failed to start server: %v\n", err)
		os.Exit(1)
	}
}
