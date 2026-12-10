// Учебный статический сервер для лабораторной 1. Запуск: go run .   (откройте http://localhost:3000)
package main

import (
	"compress/gzip"
	"io"
	"log"
	"net/http"
	"path/filepath"
	"strings"
	"time"
)

type gzipResponseWriter struct {
	io.Writer
	http.ResponseWriter
}

func (w gzipResponseWriter) Write(b []byte) (int, error) {
	return w.Writer.Write(b)
}

func isTextCompressible(ext string) bool {
	switch ext {
	case ".html", ".css", ".js", ".svg", ".json":
		return true
	default:
		return false
	}
}

func main() {
	files := http.FileServer(http.Dir("public"))

	handler := http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		// Имитация медленного внешнего сервиса аналитики.
		if strings.HasPrefix(r.URL.Path, "/thirdparty/") {
			time.Sleep(1 * time.Second)
		}

		ext := strings.ToLower(filepath.Ext(r.URL.Path))

		// 1. Заголовки кеширования: no-cache для HTML и immutable на 1 год для остальной статики.
		if r.URL.Path == "/" || ext == ".html" {
			w.Header().Set("Cache-Control", "no-cache")
		} else {
			w.Header().Set("Cache-Control", "public, max-age=31536000, immutable")
		}

		// 2. Заголовок Vary для корректной работы кеша со сжатыми ответами.
		w.Header().Add("Vary", "Accept-Encoding")

		// 3. Сжатие gzip только для текстовых файлов (WebP и JPEG пропускаем).
		if isTextCompressible(ext) && strings.Contains(r.Header.Get("Accept-Encoding"), "gzip") {
			w.Header().Set("Content-Encoding", "gzip")
			w.Header().Del("Content-Length")

			gz, err := gzip.NewWriterLevel(w, gzip.DefaultCompression)
			if err != nil {
				files.ServeHTTP(w, r)
				return
			}
			defer gz.Close()

			gzw := gzipResponseWriter{Writer: gz, ResponseWriter: w}
			files.ServeHTTP(gzw, r)
			return
		}

		files.ServeHTTP(w, r)
	})

	log.Println("сайт: http://localhost:3000")
	log.Fatal(http.ListenAndServe(":3000", handler))
}
