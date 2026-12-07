# 01 — Jumlah linear

**Mudah** · [Kembali ke Unit Big O](../../README.md#latihan)

Kamu menerima daftar perubahan saldo: angka positif menambah saldo dan angka negatif menguranginya. Hitung perubahan bersih.

## Kontrak

```go
func Sum(nums []int) int
```

- `nums` berisi paling banyak 10.000 bilangan bulat, masing-masing dari −1.000 sampai 1.000.
- Kembalikan jumlah semua elemen. Slice `nil` (tidak merujuk ke data) dan slice kosong sama-sama menghasilkan `0`.
- Jangan mengubah `nums`.

| `nums` | Hasil |
| --- | ---: |
| `[2, -1, 4]` | 5 |
| `nil` | 0 |
| `[]` | 0 |
| `[-2, -3, -4]` | -9 |
| `[7]` | 7 |

## Sasaran dan petunjuk

Target: waktu `O(n)` untuk `n = len(nums)` dan ruang tambahan `O(1)`.

1. Apa jumlah yang benar sebelum kamu membaca satu pun elemen?
2. Setelah membaca sebagian elemen, informasi apa yang perlu kamu ingat agar bisa melanjutkan tanpa membaca ulang?

Baca [contoh linear dan kuadratik](../../README.md#01--linear-dan-kuadratik) untuk membedakan satu pemindaian dari loop bersarang.

## Mengerjakan dan memeriksa

Ubah hanya `jawaban.go`. Jelaskan biaya waktu dan ruang pada komentar template. Dari direktori proyek, jalankan:

```sh
go run ./level-1/unit-01-big-o/latihan/01-jumlah-linear
go test ./level-1/unit-01-big-o/latihan/01-jumlah-linear -v
```

Demo memakai `[2, -1, 4]` dan seharusnya mencetak `5` setelah dikerjakan. Sebelum itu demo sengaja panic dan tes sengaja FAIL dengan `jawaban panic: belum dikerjakan`. Tes tidak mengukur kompleksitas.
