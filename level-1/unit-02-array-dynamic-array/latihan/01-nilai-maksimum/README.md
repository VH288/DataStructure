# 01 — Nilai maksimum

**Mudah** · [Kembali ke Unit Array & Dynamic Array](../../README.md#latihan)

Cari suhu tertinggi dari daftar pengukuran. Suhu bisa di bawah nol, dan kadang belum ada pengukuran.

## Kontrak

```go
func Max(nums []int) (int, bool)
```

- `nums` berisi paling banyak 10.000 bilangan bulat, masing-masing dari −1.000 sampai 1.000.
- Jika ada elemen, kembalikan nilai terbesar dan `true`. Nilai terbesar boleh muncul lebih dari sekali.
- Untuk slice `nil` atau kosong, kembalikan `(0, false)`. Jika maksimum benar-benar `0`, kembalikan `(0, true)`.
- Jangan mengubah `nums`.

| `nums` | Hasil |
| --- | --- |
| `[3, -2, 7]` | `(7, true)` |
| `nil` atau `[]` | `(0, false)` |
| `[-7, -2, -5]` | `(-2, true)` |
| `[9, 2, 9, 4]` | `(9, true)` |
| `[0]` | `(0, true)` |

## Sasaran dan petunjuk

Target: waktu `O(n)` untuk `n = len(nums)` dan ruang kerja `O(1)`.

1. Gunakan [panjang slice](../../README.md#array-dan-slice) untuk membedakan tidak ada pengukuran dari pengukuran bernilai nol.
2. Untuk input yang seluruhnya negatif, mengapa nol bukan kandidat awal yang aman?
3. Saat membaca satu nilai baru, informasi apa yang cukup untuk memutuskan apakah kandidat terbaik perlu berubah?

## Mengerjakan dan memeriksa

Ubah hanya `jawaban.go`. Jelaskan biaya waktu dan ruang di komentar template. Dari direktori proyek, jalankan:

```sh
go run ./level-1/unit-02-array-dynamic-array/latihan/01-nilai-maksimum
go test ./level-1/unit-02-array-dynamic-array/latihan/01-nilai-maksimum -v
```

Demo memakai `[3, -2, 7]` dan mencetak `7 true` setelah dikerjakan. Sebelumnya, demo sengaja panic dan tes sengaja FAIL dengan `jawaban panic: belum dikerjakan`. Tes tidak mengukur kompleksitas.
