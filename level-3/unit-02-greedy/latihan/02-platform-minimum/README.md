# Latihan 02 — Platform minimum

Tingkat: **Menengah**

[Kembali ke materi Greedy Algorithm](../../README.md) · [Peta belajar](../../../../README.md)

## Soal

Sebuah stasiun harus melayani semua kereta sesuai jadwal. Setiap kereta memakai satu platform sejak kedatangannya hingga keberangkatannya. Tentukan jumlah platform terkecil yang dibutuhkan.

```go
func MinPlatforms(arrivals, departures []int) int
```

- Kedua slice sama panjang, maksimal 10.000. Kereta `i` memakai interval `[arrivals[i], departures[i])` dengan `arrivals[i] < departures[i]`. Waktu berupa bilangan bulat dari −1.000 sampai 1.000 dan kedua daftar tidak harus terurut. Input di luar batas bukan bagian kontrak.
- Kedatangan tepat pada waktu keberangkatan boleh memakai platform yang baru bebas. Beberapa kereta boleh memiliki waktu kedatangan atau keberangkatan yang sama.
- Kembalikan jumlah platform, bukan pembagian kereta ke platform. Jika tidak ada kereta, hasilnya `0`; slice nil diperlakukan sebagai kosong.
- Jangan ubah isi kedua argumen.

| `arrivals` | `departures` | Hasil |
| --- | --- | --- |
| `[1,2,5]` | `[4,3,6]` | `2` |
| `[]` | `[]` | `0` |
| `[1,4,7]` | `[3,6,9]` | `1` |
| `[3,1,2]` | `[6,5,4]` | `3` |
| `[1,3]` | `[3,4]` | `1` |
| `[1,1,3,3]` | `[3,3,5,5]` | `2` |

**Target kompleksitas:** `O(n log n)` waktu dan `O(n)` ruang untuk salinan, dengan `n` jumlah kereta. Gunakan pengurutan dan two pointers.

## Petunjuk

1. Lihat [jejak platform half-open](../../README.md#platform-half-open). Apa hubungan jumlah platform yang dibutuhkan dengan puncak jumlah kereta aktif?
2. Setelah menyalin dan mengurutkan kedua daftar, tentukan bagaimana dua indeks dapat memilih kejadian berikutnya tanpa membuat daftar kejadian ketiga.
3. Telusuri kasus dengan beberapa waktu seri. Kejadian mana yang mengurangi jumlah platform terpakai sebelum yang lain menambahnya?

## Mengerjakan dan menguji

Isi hanya [`jawaban.go`](jawaban.go): ganti `panic("belum dikerjakan")` dan jelaskan kompleksitas waktu dan ruang dalam komentar. Jalankan dari root proyek:

```sh
go run ./level-3/unit-02-greedy/latihan/02-platform-minimum
go test ./level-3/unit-02-greedy/latihan/02-platform-minimum -v
```

Setelah jawaban benar, demo mencetak `2`. Sebelum diisi, demo sengaja panic dan tes sengaja FAIL dengan `jawaban panic: belum dikerjakan`. Tes memeriksa perilaku, bukan membuktikan kompleksitas.
