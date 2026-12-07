# Latihan 01 — Bangun prefix

Tingkat: **Mudah**

[Kembali ke materi Prefix Sum](../../README.md) · [Peta belajar](../../../../README.md)

## Soal

Buat daftar jumlah kumulatif agar jumlah sejumlah elemen pertama mudah diketahui.

```go
func PrefixSums(nums []int) []int
```

- Hasil memiliki panjang `len(nums)+1`, dengan elemen pertama `0`. Pada indeks `i`, hasil berisi jumlah `i` elemen pertama `nums`.
- Input nil dan kosong diperlakukan sama dan menghasilkan `[0]`; jangan ubah `nums`.
- `nums` berisi paling banyak 10.000 bilangan, masing-masing dari -1.000 sampai 1.000.

**Contoh:** `[2,-1,3] → [0,2,1,4]`; `[5] → [0,5]`; `[] → [0]`.

**Target kompleksitas:** `O(n)` waktu dan `O(n)` ruang untuk output, dengan `n = len(nums)`.

## Petunjuk

1. Baca [sentinel dan batas range](../../README.md#sentinel-dan-batas-range). Apa arti jumlah nol elemen?
2. Tentukan hubungan antara jumlah `i` elemen dan jumlah `i+1` elemen.
3. Pastikan setiap posisi hasil terisi tanpa mengubah input.

## Mengerjakan dan menguji

Isi hanya [`jawaban.go`](jawaban.go): ganti `panic("belum dikerjakan")` dan jelaskan kompleksitas waktu serta ruang di komentar. Jalankan dari root proyek:

```sh
go run ./level-2/unit-08-prefix-sum/latihan/01-bangun-prefix
go test ./level-2/unit-08-prefix-sum/latihan/01-bangun-prefix -v
```

Setelah jawaban benar, demo mencetak `[0 2 1 4]`. Sebelum diisi, demo sengaja panic dan tes melaporkan `jawaban panic: belum dikerjakan`. Tes menilai perilaku, bukan membuktikan kompleksitas.
