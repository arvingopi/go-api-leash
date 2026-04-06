package main

import (
	"encoding/json"
	"fmt"
	"net/http"
	"os"
)

func main() {
	port := os.Getenv("PORT")
	if port == "" {
		port = "3000"
	}

	http.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "text/html")
		fmt.Fprintf(w, `<html>
		<head><title>Go API - un.leash'd</title>
		<style>body{font-family:system-ui;max-width:600px;margin:50px auto;padding:20px;}</style>
		</head>
		<body>
			<h1>Go API</h1>
			<p>Built with Claude Code. Deployed with Leash. Running Go.</p>
			<p><a href="/api/info">API Info</a> | <a href="/health">Health</a></p>
		</body>
		</html>`)
	})

	http.HandleFunc("/api/info", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(map[string]string{
			"language": "go",
			"message":  "Hello from Go on Leash",
		})
	})

	http.HandleFunc("/health", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(map[string]string{
			"status":  "healthy",
			"runtime": "go",
		})
	})

	fmt.Printf("Listening on :%s\n", port)
	http.ListenAndServe(":"+port, nil)
}
