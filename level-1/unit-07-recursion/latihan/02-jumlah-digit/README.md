# 02 — Jumlah digit

**Tingkat: Menengah.**

Jumlahkan digit desimal sebuah bilangan. Sebagai contoh, `1203` memiliki jumlah digit `1 + 2 + 0 + 3 = 6`.

```go
func DigitSum(n int) int
```

## Kontrak

- `n` adalah bilangan bulat dari `0` sampai `1.000.000`, inklusif. Nilai di luar rentang bukan bagian soal.
- Kembalikan jumlah seluruh digit desimal, termasuk `0` untuk input `0`. Nol di tengah atau di akhir tidak menghentikan proses. Gunakan rekursi.

## Contoh

| Input `n` | Hasil |
| --- | --- |
| `1203` | `6` |
| `0` | `0` |
| `7` | `7` |
| `1200` | `3` |
| `1000000` | `1` |

Demo memakai baris pertama dan mencetak `6` setelah jawaban benar.

## Sasaran dan petunjuk

Target: `O(d)` waktu dan `O(d)` stack untuk `d` digit, yaitu `O(log n)` untuk `n ≥ 2`. Input nol atau satu digit selesai dengan biaya konstan.

1. Lihat [jejak mengecilkan sisa pekerjaan](../../README.md#mengecilkan-sisa-pekerjaan) untuk memisahkan digit terakhir dari bilangan sisanya.
2. Tentukan kapan hasil sudah diketahui. Bandingkan input `0`, input satu digit, dan input beberapa digit yang kebetulan berakhir dengan `0`.
3. Pastikan argumen panggilan berikutnya punya lebih sedikit digit dan pikirkan kapan kontribusi digit yang dipisahkan ditambahkan.

Ubah hanya `jawaban.go`, termasuk komentar kompleksitas waktu dan ruang. Tes memeriksa perilaku, bukan membuktikan Big O. Jalankan dari [root proyek](../../../../README.md):

```sh
go run ./level-1/unit-07-recursion/latihan/02-jumlah-digit
go test ./level-1/unit-07-recursion/latihan/02-jumlah-digit -v
```

Sebelum jawaban diisi, demo sengaja panic dan tes sengaja FAIL dengan `jawaban panic: belum dikerjakan`. Kembali ke [materi unit](../../README.md).
