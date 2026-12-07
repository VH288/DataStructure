# Latihan 03 — Jalur grid

Tingkat: **Sulit**

[Kembali ke materi BFS](../../README.md) · [Peta belajar](../../../../README.md)

## Soal

Cari jumlah langkah minimum pada peta berbentuk grid. Dinding memaksa rute memutar atau bisa memisahkan sumber dari target.

```go
func GridDistance(grid [][]int, start, target [2]int) int
```

- `grid` persegi panjang (semua baris sama panjang); panjang setiap dimensi paling banyak 10.000. Nilai `0` adalah jalan dan `1` adalah dinding. Baris dengan panjang berbeda di luar kontrak.
- Pasangan koordinat berbentuk `[baris, kolom]` berbasis nol. Satu langkah bergerak ke sel jalan di atas, bawah, kiri, atau kanan. Gerak diagonal tidak sah.
- Kembalikan `-1` jika grid tidak memiliki sel, salah satu titik di luar batas atau pada dinding, atau target tidak dapat dicapai. Start yang sama dengan target pada sel jalan menghasilkan `0`.
- Jangan ubah `grid` atau salin untuk membangun representasi graph lain. Cukup simpan state penelusuran terpisah.

**Contoh:** `grid = [[0,0,1],[1,0,0]], start = (0,0), target = (1,2) → 3`. Pada `[[0,1],[1,0]]`, dari `(0,0)` ke `(1,1)` hasilnya `-1`: kedua jalan hanya bersentuhan diagonal.

**Target kompleksitas:** `O(RC)` waktu dan ruang untuk grid bersel, dengan `R` jumlah baris dan `C` jumlah kolom.

## Petunjuk

1. Validasi grid dan kedua koordinat sebelum membaca nilai sel; pastikan keduanya jalan.
2. Gunakan [jejak grid](../../README.md#grid-sebagai-implicit-graph) untuk memeriksa empat kandidat tanpa adjacency list.
3. Catat penemuan dan jarak terpisah dari grid. Coba pikirkan mengapa panjang jalan memutar bisa melebihi selisih koordinat.

## Mengerjakan dan menguji

Isi hanya [`jawaban.go`](jawaban.go): ganti `panic("belum dikerjakan")` dan tulis analisis waktu serta ruang. Jalankan dari root proyek:

```sh
go run ./level-2/unit-04-bfs/latihan/03-jalur-grid
go test ./level-2/unit-04-bfs/latihan/03-jalur-grid -v
```

Setelah jawaban benar, demo mencetak `3`. Sebelum diisi, demo sengaja panic dan tes sengaja FAIL dengan `jawaban panic: belum dikerjakan`. Tes memeriksa perilaku, bukan membuktikan kompleksitas.
