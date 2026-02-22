package main

import (
	"crypto/sha1"
	_ "embed"
	"encoding/hex"
	"fmt"
	"io"
	"log"
	"mime/multipart"
	"net/http"
	"os"
	"path"
	"path/filepath"
)

// TODO make configurable
const dumpDir = "/tmp/shifty-uploads"

func storeDump(dumpName string, numBytes int64, content multipart.File) (string, error) {
	if _, err := os.Stat(dumpDir); os.IsNotExist(err) {
		os.Mkdir(dumpDir, 0755)
	}

	hasher := sha1.New()
	copied, err := io.Copy(hasher, content)
	if err != nil {
		return "", err
	}
	if copied != numBytes {
		return "", fmt.Errorf("could not calculate checksum (hashed %n of %n)", copied, numBytes)
	}

	content.Seek(0, io.SeekStart)
	checkSum := hex.EncodeToString(hasher.Sum(nil))
	filename := checkSum + "-" + dumpName

	dest, err := os.Create(filepath.Join(dumpDir, filename))
	if err != nil {
		return "", err
	}
	defer dest.Close()

	n, err := dest.ReadFrom(content)
	if err != nil {
		return "", err
	}
	if n != numBytes {
		return "", fmt.Errorf("could not dump all bytes (got %n of %n)", n, numBytes)
	}

	return filename, nil
}

func dumpHandler(w http.ResponseWriter, r *http.Request) {
	err := r.ParseMultipartForm(10 * 1024 * 1024)
	if err != nil {
		http.Error(w, "Upload too big", http.StatusBadRequest)
		return
	}

	file, header, err := r.FormFile("load")
	if err != nil {
		http.Error(w, "Error reading file upload", http.StatusInternalServerError)
		return
	}
	defer file.Close()

	cleanPath := path.Clean(header.Filename)
	dir, filename := path.Split(cleanPath)
	if dir != "" {
		http.Error(w, "Invalid filename", http.StatusBadRequest)
		return
	}

	storedName, err := storeDump(filename, header.Size, file)
	if err != nil {
		http.Error(w, "Error accepting your dump", http.StatusInternalServerError)
		return
	}

	fmt.Printf("Accepted dump: %s\n", storedName)
	fmt.Printf("File type: %v\n", header.Header)
	fmt.Printf("File size: %d\n", header.Size)

	fmt.Fprintf(w, "<html><p>Thank you! <a href=\"/\">back to upload</a></p>")

	return
}

//go:embed index.html
var indexHTML string

func main() {
	http.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) { fmt.Fprint(w, indexHTML) })
	http.HandleFunc("/dump", dumpHandler)

	fmt.Println("Server running on :8000")
	log.Fatal(http.ListenAndServe(":8000", nil))
}
