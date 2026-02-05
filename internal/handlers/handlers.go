package handlers

import (
	"io"
	"log"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"time"

	"Final-6/final-6/internal/service"
)

var logger = log.New(os.Stdout, "HANDLER: ", log.LstdFlags)

func HomeHandler(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}

	if r.URL.Path != "/" {
		http.NotFound(w, r)
		return
	}

	http.ServeFile(w, r, "index.html")
}

func UploadHandler(w http.ResponseWriter, r *http.Request) {

	err := r.ParseMultipartForm(10 << 20)
	if err != nil {
		logger.Printf("Error parsing form: %v", err)
		http.Error(w, "Unable to parse form", http.StatusInternalServerError)
		return
	}

	file, header, err := r.FormFile("myFile")
	if err != nil {
		logger.Printf("Error getting file from form: %v", err)
		http.Error(w, "Unable to get file from form", http.StatusInternalServerError)
		return
	}
	defer file.Close()

	logger.Printf("Processing file: %s (Size: %d bytes)", header.Filename, header.Size)

	fileBytes, err := io.ReadAll(file)
	if err != nil {
		logger.Printf("Error reading file: %v", err)
		http.Error(w, "Unable to read file", http.StatusInternalServerError)
		return
	}

	content := strings.TrimSpace(string(fileBytes))
	if content == "" {
		http.Error(w, "File is empty", http.StatusInternalServerError)
		return
	}

	logger.Printf("File content length: %d characters", len(content))
	logger.Printf("First 100 chars: %s", string(content[:min(100, len(content))]))

	result, err := service.Convert(content)
	if err != nil {
		logger.Printf("Error converting: %v", err)
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	logger.Printf("Conversion successful. Result length: %d characters", len(result))

	timestamp := time.Now().UTC().Format("2006.01.02_15:04:05")
	ext := filepath.Ext(header.Filename)
	if ext == "" {
		ext = ".txt"
	}

	newFilename := "converted_" + timestamp + ext
	newFile, err := os.Create(newFilename)
	if err != nil {
		logger.Printf("Error creating result file: %v", err)
		http.Error(w, "Unable to create result file", http.StatusInternalServerError)
		return
	}
	defer newFile.Close()

	_, err = newFile.WriteString(result)
	if err != nil {
		logger.Printf("Error writing to result file: %v", err)
		http.Error(w, "Unable to write result to file", http.StatusInternalServerError)
		return
	}

	logger.Printf("Result saved to file: %s", newFilename)

	w.Header().Set("Content-Type", "text/plain; charset=utf-8")
	w.WriteHeader(http.StatusOK)
	w.Write([]byte(result))
}

func min(a, b int) int {
	if a < b {
		return a
	}
	return b
}
