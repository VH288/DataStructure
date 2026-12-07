# Latihan 03 — Pulau terbesar

Tingkat: **Sulit**

[Kembali ke materi Union-Find](../../README.md) · [Peta belajar](../../../../README.md)

## Soal

Sebuah grid persegi panjang berisi `1` untuk daratan dan `0` untuk air. Sel daratan yang bertetangga secara horizontal atau vertikal termasuk pulau yang sama; diagonal tidak terhubung. Tentukan ukuran pulau terbesar setelah secara konseptual mengubah paling banyak satu sel air menjadi daratan.

```go
func LargestIsland(grid [][]int) int
```

- Kembalikan jumlah sel pada pulau terbesar. Grid kosong, termasuk `nil`, atau grid dengan baris berpanjang nol menghasilkan `0`.
- Semua baris memiliki panjang yang sama dan hanya berisi `0` atau `1`. Grid nonkosong yang seluruhnya air menghasilkan `1`; jika seluruhnya daratan, hasilnya jumlah semua sel.
- Jangan mengubah `grid` maupun isi barisnya. Maksimal ada 10.000 sel.

| Grid | Hasil |
| --- | --- |
| `[[1,0],[0,1]]` | `3` |
| `[[1,1],[1,1]]` | `4` |
| `[[0,0],[0,0]]` | `1` |
| `[[1,1],[1,0]]` | `4` |
| `[[1,0,1],[1,0,1]]` | `5` |
| `[]` | `0` |

**Target kompleksitas:** `O(RC·alpha(RC))` waktu amortisasi dan `O(RC)` ruang, dengan `R` jumlah baris, `C` jumlah kolom, dan `alpha` fungsi inverse Ackermann. Tes memeriksa perilaku, bukan membuktikan kompleksitas.

## Petunjuk

1. Representasikan setiap sel daratan dalam disjoint set dan gabungkan sel daratan yang bertetangga. Bagaimana mengubah koordinat baris dan kolom menjadi indeks satu dimensi?
2. Untuk setiap sel air, pertimbangkan ukuran komponen daratan di empat arah serta sel yang diubah. Baca [jejak representative tetangga unik](../../README.md#representative-tetangga-unik): mengapa representative yang sama hanya boleh dihitung sekali?
3. Perhatikan grid tanpa sel air serta grid kosong. Perubahan sel air hanya konseptual; jangan menulis ke input.

## Mengerjakan dan menguji

Isi hanya [`jawaban.go`](jawaban.go): ganti `panic("belum dikerjakan")` dan jelaskan kompleksitas waktu serta ruang di komentar. Jalankan dari root proyek:

```sh
go run ./level-3/unit-07-union-find/latihan/03-pulau-terbesar
go test ./level-3/unit-07-union-find/latihan/03-pulau-terbesar -v
```

Setelah jawaban benar, demo mencetak `3`. Sebelum diisi, demo sengaja panic dan tes sengaja FAIL dengan `jawaban panic: belum dikerjakan`.
