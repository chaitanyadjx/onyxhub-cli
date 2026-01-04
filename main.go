package main

import (
	"embed"
	"encoding/json"
	"fmt"
	"log"
	"net/http"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
)

//go:embed index.html
var uiFS embed.FS

var projectDir string

func main() {
	// 1. Get Project Directory from CLI Args
	if len(os.Args) > 1 {
		projectDir = os.Args[1]
	} else {
		projectDir, _ = os.Getwd()
	}

	// 2. API Routes
	http.HandleFunc("/api/list", listFiles)
	http.HandleFunc("/api/read", readFile)
	http.HandleFunc("/api/save", saveFile)

	// 3. Serve the Embedded UI
	http.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		data, _ := uiFS.ReadFile("index.html")
		w.Header().Set("Content-Type", "text/html")
		w.Write(data)
	})

	// 4. Launch
	url := "http://localhost:8080"
	fmt.Printf("\n-----------------------------------\n")
	fmt.Printf("ONYX CLI // ACTIVE\n")
	fmt.Printf("URL: http://localhost:8080\n")
	fmt.Printf("TARGET: %s\n", projectDir)
	fmt.Printf("-----------------------------------\n\n")

	openBrowser(url)
	log.Fatal(http.ListenAndServe(":8080", nil))
}

// --- Handlers ---

func listFiles(w http.ResponseWriter, r *http.Request) {
	files, _ := filepath.Glob(filepath.Join(projectDir, "*.html"))
	var names []string
	for _, f := range files {
		names = append(names, filepath.Base(f))
	}
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(names)
}

func readFile(w http.ResponseWriter, r *http.Request) {
	name := r.URL.Query().Get("name")
	path := filepath.Join(projectDir, name)
	content, err := os.ReadFile(path)
	if err != nil {
		http.Error(w, "File not found", 404)
		return
	}
	w.Write(content)
}

func saveFile(w http.ResponseWriter, r *http.Request) {
	var body struct {
		Name    string `json:"name"`
		Content string `json:"content"`
	}
	if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
		http.Error(w, err.Error(), 400)
		return
	}
	path := filepath.Join(projectDir, body.Name)
	os.WriteFile(path, []byte(body.Content), 0644)
	fmt.Printf(" [SAVE] %s\n", body.Name)
	w.Write([]byte("OK"))
}

func openBrowser(url string) {
	var err error
	switch runtime.GOOS {
	case "linux":
		err = exec.Command("xdg-open", url).Start()
	case "windows":
		err = exec.Command("rundll32", "url.dll,FileProtocolHandler", url).Start()
	case "darwin":
		err = exec.Command("open", url).Start()
	}
	if err != nil {
		log.Printf("Manual access: %s", url)
	}
}
