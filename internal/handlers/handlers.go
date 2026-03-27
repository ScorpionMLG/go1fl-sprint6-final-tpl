package handlers

import (
	"fmt"
	"net/http"
	"os"
	"time"

	"github.com/Yandex-Practicum/go1fl-sprint6-final/internal/service"
)

// IndexHandler serves index.html for root path "/".
func IndexHandler(w http.ResponseWriter, r *http.Request) {
	http.ServeFile(w, r, "../index.html")
}

// UploadHandler processes file upload, converts Morse code to text or text to Morse code, and saves result to file with .txt extension.
func UploadHandler(w http.ResponseWriter, r *http.Request) {
	if err := r.ParseForm(); err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	uploadedFile, _, err := r.FormFile("myFile")
	if err != nil {
		http.Error(w, "файл не найден", http.StatusInternalServerError)
		return
	}
	defer uploadedFile.Close()
	b := make([]byte, 64)
	n, err := uploadedFile.Read(b)
	if err != nil {
		http.Error(w, "ошибка чтения файла", http.StatusInternalServerError)
		return
	}
	sentence := service.MorzeConverter(string(b[:n]))
	file, err := os.Create(fmt.Sprintf("%s.txt", time.Now().UTC().Format("2006-01-02_15-04-05")))
	if err != nil {
		http.Error(w, "ошибка создания файла", http.StatusInternalServerError)
		return
	}
	defer file.Close()
	file.WriteString(sentence)
	w.Header().Set("Content-Type", "text/plain; charset=utf-8")
	w.Write([]byte(sentence))
}
