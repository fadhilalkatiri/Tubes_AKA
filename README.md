# Perbandingan Algoritma Iteratif dan Rekursif pada LCS (Go)

Tugas Besar Analisis Kompleksitas Algoritma, Semester Ganjil 2026/2027.

Studi kasus: mengukur kemiripan judul berita dengan Longest Common Subsequence (LCS)
(Indonesian News Title Dataset, Kaggle).

## Anggota Kelompok
- [Nama 1] ([NIM])
- [Nama 2] ([NIM])
- [Nama 3] ([NIM])

## Algoritma
| Algoritma | Kompleksitas |
|---|---|
| Iteratif (Dynamic Programming) | O(n·m) |
| Rekursif naif | O(2^(n+m)) kasus terburuk, O(n) kasus terbaik |
| Rekursif + memoization | O(n·m) |

## Isi Repository
- `lcs.go` : tiga algoritma LCS, pengukur waktu, dan pembuat data uji
- `main.go` : server web (net/http), API benchmark, dan mode terminal
- `index.html` : antarmuka web (tabel dan grafik)
- `go.mod` : modul Go

## Cara Menjalankan
Butuh Go 1.21 atau lebih baru (https://go.dev/dl/).

Website:
```
go run .
```
Lalu buka http://localhost:8080 di browser.

Benchmark di terminal (tanpa website):
```
go run . bench
```

## Fitur Aplikasi
1. Antarmuka utama
2. Pilihan algoritma (iteratif, rekursif naif, rekursif memoization)
3. Input ukuran n bebas
4. Tabel perbandingan running time
5. Grafik running time (Chart.js, memerlukan internet untuk memuat library grafik)
