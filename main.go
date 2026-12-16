package main

import (
	"bytes"
	"embed"
	"encoding/csv"
	"encoding/json"
	"fmt"
	"io"
	"io/fs"
	"log"
	"net/http"
	"os"
	"time"
)

//go:embed web
var webFiles embed.FS

// Dataset ditanam ke binary agar selalu tersedia saat di-deploy.
//
//go:embed data/indonesian-news-title.csv
var dataset []byte

const (
	runs     = 20 // jumlah pengulangan untuk rata-rata waktu
	maxSizes = 15
)

type request struct {
	Term      string `json:"term"`
	Sizes     []int  `json:"sizes"`
	Iterative bool   `json:"iterative"`
	Recursive bool   `json:"recursive"`
}

type measurement struct {
	Count  int     `json:"count"`
	Micros float64 `json:"micros"`
}

type row struct {
	N         int          `json:"n"`
	Iterative *measurement `json:"iterative,omitempty"`
	Recursive *measurement `json:"recursive,omitempty"`
}

func loadTitles(src io.Reader) ([]string, error) {
	r := csv.NewReader(src)
	if _, err := r.Read(); err != nil { // lewati header
		return nil, err
	}
	var titles []string
	for {
		rec, err := r.Read()
		if err == io.EOF {
			return titles, nil
		}
		if err != nil {
			return nil, fmt.Errorf("membaca CSV: %w", err)
		}
		titles = append(titles, normalize(rec[2]))
	}
}

// measure menjalankan fn satu kali sebagai pemanasan, lalu merata-ratakan.
func measure(fn func() int) *measurement {
	count := fn()
	start := time.Now()
	for i := 0; i < runs; i++ {
		count = fn()
	}
	micros := float64(time.Since(start).Nanoseconds()) / runs / 1000
	return &measurement{count, micros}
}

func writeJSON(w http.ResponseWriter, status int, v any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	json.NewEncoder(w).Encode(v)
}

func compare(titles []string) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		fail := func(msg string) {
			writeJSON(w, http.StatusBadRequest, map[string]string{"error": msg})
		}
		if r.Method != http.MethodPost {
			fail("Gunakan metode POST.")
			return
		}
		var req request
		if err := json.NewDecoder(http.MaxBytesReader(w, r.Body, 4096)).Decode(&req); err != nil {
			fail("Data tidak valid.")
			return
		}
		term := normalize(req.Term)
		switch {
		case term == "":
			fail("Isi istilah atau tokoh yang dicari.")
			return
		case !req.Iterative && !req.Recursive:
			fail("Pilih minimal satu algoritma.")
			return
		case len(req.Sizes) == 0 || len(req.Sizes) > maxSizes:
			fail(fmt.Sprintf("Masukkan 1 sampai %d input size.", maxSizes))
			return
		}
		for _, n := range req.Sizes {
			if n < 1 || n > len(titles) {
				fail(fmt.Sprintf("Input size harus 1 sampai %d.", len(titles)))
				return
			}
		}
		rows := make([]row, 0, len(req.Sizes))
		for _, n := range req.Sizes {
			data := titles[:n]
			res := row{N: n}
			if req.Iterative {
				res.Iterative = measure(func() int { return countIterative(data, term) })
			}
			if req.Recursive {
				res.Recursive = measure(func() int { return countRecursive(data, term, len(data)) })
			}
			rows = append(rows, res)
		}
		writeJSON(w, http.StatusOK, rows)
	}
}

func main() {
	titles, err := loadTitles(bytes.NewReader(dataset))
	if err != nil {
		log.Fatal(err)
	}
	static, err := fs.Sub(webFiles, "web")
	if err != nil {
		log.Fatal(err)
	}
	http.Handle("/", http.FileServer(http.FS(static)))
	http.HandleFunc("/api/compare", compare(titles))
	http.HandleFunc("/api/info", func(w http.ResponseWriter, _ *http.Request) {
		writeJSON(w, http.StatusOK, map[string]int{"total": len(titles)})
	})
	// Vercel memberi port lewat variabel PORT; di lokal dipakai 8080.
	addr := "127.0.0.1:8080"
	if port := os.Getenv("PORT"); port != "" {
		addr = ":" + port
	}
	log.Printf("%d judul dimuat, mendengarkan di %s", len(titles), addr)
	log.Fatal(http.ListenAndServe(addr, nil))
}
