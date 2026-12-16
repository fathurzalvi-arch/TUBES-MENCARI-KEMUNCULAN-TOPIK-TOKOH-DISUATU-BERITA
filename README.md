# Frekuensi Istilah/Tokoh di Judul Berita: Iteratif vs Rekursif

Aplikasi web untuk tugas Analisis Kompleksitas Algoritma. Menghitung frekuensi kemunculan
istilah atau tokoh pada Indonesian News Title Dataset, lalu membandingkan running time
algoritma iteratif dan rekursif (tabel dan grafik).

## Menjalankan
Butuh Go 1.21 atau lebih baru. Jalankan dari folder proyek:

    go run .
    go test

Buka http://localhost:8080

## Struktur
    main.go            server, pembaca CSV, pengukuran waktu
    algorithm.go       algoritma iteratif dan rekursif
    algorithm_test.go  uji kebenaran hasil
    web/               antarmuka (HTML, CSS, JS)
    data/              dataset CSV

## Kompleksitas
| Algoritma | Waktu  | Ruang tambahan |
|-----------|--------|----------------|
| Iteratif  | O(n·L) | O(1)           |
| Rekursif  | O(n·L) | O(n) (stack)   |

n = jumlah judul, L = rata-rata panjang judul (istilah pencarian dianggap pendek).

## Catatan
- Pencocokan tidak membedakan huruf besar/kecil dan hanya menghitung kata utuh.
- Frekuensi adalah total kemunculan, bukan jumlah judul.
- Waktu adalah rata-rata 20 eksekusi dan bergantung pada perangkat.

## Deploy ke Vercel
1. Push proyek ini ke GitHub (`go.mod` dan `main.go` di root repository).
2. Di vercel.com pilih Add New > Project, lalu import repository.
3. Pastikan Framework Preset bernilai Go, lalu klik Deploy.

Runtime Go di Vercel masih berstatus Beta. Running time di server cloud dapat lebih
berfluktuasi, jadi gunakan hasil di komputer lokal untuk analisis laporan.
