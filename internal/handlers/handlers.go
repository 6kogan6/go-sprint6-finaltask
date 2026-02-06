package handlers

import (
	"io"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"time"

	"github.com/Yandex-Practicum/go1fl-sprint6-final/internal/service"
)

func GetMain(w http.ResponseWriter, r *http.Request) {
	_, err := os.Stat("index.html")
	if err != nil {
		http.Error(w, "internal server error", http.StatusInternalServerError)
		return
	}

	http.ServeFile(w, r, "index.html")

}

func PostUpload(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		w.WriteHeader(http.StatusMethodNotAllowed)
		return
	}

	if err := r.ParseMultipartForm(10 << 20); err != nil {
		http.Error(w, "internal server error", http.StatusInternalServerError)
		return
	}

	file, header, err := r.FormFile("myFile")
	if err != nil {
		http.Error(w, "internal server error", http.StatusInternalServerError)
		return
	}

	defer file.Close()

	data, err := io.ReadAll(file)
	if (err != nil) || (len(data) == 0) {
		http.Error(w, "internal server error", http.StatusInternalServerError)
		return
	}

	input := string(data)
	result, err := service.CheckStr(input)
	if err != nil {
		http.Error(w, "internal server error", http.StatusInternalServerError)
		return
	}

	ext := filepath.Ext(header.Filename)
	t := time.Now().UTC().String()
	t = strings.ReplaceAll(t, ":", "-")
	t = strings.ReplaceAll(t, " ", "_")

	name := t + ext

	if err := os.WriteFile(name, []byte(result), 0644); err != nil {
		http.Error(w, "internal server error", http.StatusInternalServerError)
		return
	}

	w.Write([]byte(result))

}
