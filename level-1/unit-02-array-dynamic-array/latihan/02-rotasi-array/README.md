# 02 — Rotasi array

**Menengah** · [Kembali ke Unit Array & Dynamic Array](../../README.md#latihan)

Daftar giliran dibaca melingkar. Untuk setiap langkah rotasi ke kanan, elemen terakhir pindah ke posisi pertama dan elemen lain bergeser satu posisi ke kanan.

## Kontrak

```go
func RotateRight(nums []int, k int) []int
```

- `nums` berisi paling banyak 10.000 bilangan bulat, masing-masing dari −1.000 sampai 1.000. `k` adalah `int` nonnegatif; boleh lebih besar dari panjang input.
- Kembalikan urutan setelah `k` rotasi ke kanan. Jangan mengubah `nums`.
- Input `nil` atau kosong menghasilkan hasil kosong; `nil` dan slice kosong sama-sama diterima sebagai hasil.

| `nums` | `k` | Hasil |
| --- | ---: | --- |
| `[1, 2, 3, 4, 5]` | 2 | `[4, 5, 1, 2, 3]` |
| `nil` | 2 | `[]` |
| `[]` | 0 | `[]` |
| `[3, 1, 2]` | 0 | `[3, 1, 2]` |
| `[1, 2, 3]` | 4 | `[3, 1, 2]` |
| `[4, 5, 6]` | 6 | `[4, 5, 6]` |
| `[7]` | 5 | `[7]` |

## Sasaran dan petunjuk

Target: waktu `O(n)` untuk `n = len(nums)` tanpa bergantung pada `k`; hasil berisi `n` elemen (`O(n)` ruang keluaran).

1. Tangani input kosong sebelum menghitung panjang satu siklus. Lihat [jejak rotasi](../../README.md#geser-resize-dan-rotasi).
2. Setelah membuang putaran penuh, tandai pada contoh utama bagian yang berpindah ke depan dan bagian yang menyusulnya.
3. Bagaimana membentuk urutan hasil tanpa menulis ulang elemen input? Lihat [Backing array dan salinan](../../README.md#backing-array-dan-salinan).

## Mengerjakan dan memeriksa

Ubah hanya `jawaban.go`. Jelaskan biaya waktu, ruang keluaran, dan ruang kerja di komentar template. Dari direktori proyek, jalankan:

```sh
go run ./level-1/unit-02-array-dynamic-array/latihan/02-rotasi-array
go test ./level-1/unit-02-array-dynamic-array/latihan/02-rotasi-array -v
```

Demo memakai `[1, 2, 3, 4, 5]` dan `k = 2`; setelah dikerjakan hasilnya `[4 5 1 2 3]`. Sebelumnya, demo sengaja panic dan tes sengaja FAIL dengan `jawaban panic: belum dikerjakan`. Tes tidak mengukur kompleksitas.
