//    Shifty, web server to accept file uploads on your local network.
//    Copyright (C) 2026  Fabian Bergström
//
//    This program is free software: you can redistribute it and/or modify
//    it under the terms of the GNU Affero General Public License as published
//    by the Free Software Foundation, either version 3 of the License, or
//    (at your option) any later version.
//
//    This program is distributed in the hope that it will be useful,
//    but WITHOUT ANY WARRANTY; without even the implied warranty of
//    MERCHANTABILITY or FITNESS FOR A PARTICULAR PURPOSE.  See the
//    GNU Affero General Public License for more details.
//
//    You should have received a copy of the GNU Affero General Public License
//    along with this program.  If not, see <https://www.gnu.org/licenses/>.

package main

import (
	"crypto/sha1"
	_ "embed"
	"encoding/hex"
	"flag"
	"fmt"
	"io"
	"log"
	"mime/multipart"
	"net/http"
	"os"
	"path"
	"path/filepath"
	"strings"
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

	w.Header().Set("content-type", "text/html; charset=UTF-8")
	fmt.Fprintf(w, "<html><p>Thank you! <a href=\"/\">back to upload</a></p>")

	return
}

//go:embed index.html
var indexHTML string

//go:embed qrcode.js
var qrcodeJS string

//go:embed LICENSE.txt
var licenseTXT string

//go:embed shifty.go
var sourceCode string

func main() {
	iface := flag.String("iface", "", "interface to listen on")
	port := flag.Int("port", 8000, "port to listen on")
	flag.Parse()

	if *iface == "" {
		log.Fatalf("You must specify what interface to listen on.")
	}

	addr := fmt.Sprintf("%s:%d", *iface, *port)
	myURL := fmt.Sprintf("http://%s", addr)

	http.HandleFunc("/dump", dumpHandler)

	http.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("content-type", "text/html; charset=UTF-8")
		html := strings.ReplaceAll(indexHTML, "{{qrdata}}", myURL)
		fmt.Fprint(w, html)
	})
	http.HandleFunc("/qrcode.js", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("content-type", "text/javascript")
		fmt.Fprint(w, qrcodeJS)
	})

	http.HandleFunc("/source", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("content-type", "text/plain; charset=UTF-8")
		fmt.Fprint(w, sourceCode)
	})
	http.HandleFunc("/copyright", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("content-type", "text/plain; charset=UTF-8")
		fmt.Fprint(w, licenseTXT)
	})

	fmt.Printf("Server running on http://%s\n", addr)
	log.Fatal(http.ListenAndServe(addr, nil))
}
