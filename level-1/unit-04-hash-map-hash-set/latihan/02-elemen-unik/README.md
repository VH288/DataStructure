# 02 — Elemen unik

**Menengah** · [Kembali ke Unit Hash Map & Hash Set](../../README.md#latihan)

Ringkas daftar dengan mempertahankan kemunculan pertama tiap nilai, seperti menyaring daftar ID agar setiap ID tampil sekali tanpa mengubah urutan.

## Kontrak

```go
func Unique(nums []int) []int
```

- `nums` berisi paling banyak 10.000 elemen, masing-masing di rentang −1.000 sampai 1.000.
- Kembalikan setiap nilai tepat sekali, dalam urutan kemunculan pertamanya. Jangan urutkan angka berdasarkan nilainya.
- Untuk input nil atau kosong, kembalikan hasil kosong; slice nil dan kosong setara.
- Jangan ubah `nums`.

| `nums` | Hasil |
| --- | --- |
| `[3, 1, 3, 2, 1]` | `[3, 1, 2]` |
| `[]` | `[]` |
| `[5, 5, 5]` | `[5]` |
| `[2, 0, -1]` | `[2, 0, -1]` |

## Sasaran dan petunjuk

Target: waktu `O(n)` rata-rata dan ruang `O(u)` untuk set serta hasil, dengan `n` jumlah elemen dan `u` jumlah nilai berbeda.

1. Baca [set dan urutan kemunculan](../../README.md#set-dan-urutan-kemunculan). Informasi apa yang perlu diingat saat menemukan suatu nilai untuk kedua kalinya?
2. Untuk `[2, 1, 2]`, kapan `2` dan `1` harus ditambahkan ke hasil? Apakah iterasi set di akhir bisa menjamin urutan itu?

## Mengerjakan dan memeriksa

Ubah hanya `jawaban.go` dan jelaskan biaya waktu dan ruang di komentar template. Dari [root proyek](../../../../README.md):

```sh
go run ./level-1/unit-04-hash-map-hash-set/latihan/02-elemen-unik
go test ./level-1/unit-04-hash-map-hash-set/latihan/02-elemen-unik -v
```

Demo memakai `[3, 1, 3, 2, 1]` dan mencetak `[3 1 2]` setelah dikerjakan. Sebelumnya, demo sengaja panic dan tes sengaja FAIL dengan `jawaban panic: belum dikerjakan`. Tes tidak mengukur kompleksitas.
