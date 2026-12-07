# 01 — Faktorial

**Tingkat: Mudah.**

Hitung banyaknya cara menyusun `n` benda berbeda. Untuk lima benda, banyaknya susunan adalah `5 × 4 × 3 × 2 × 1 = 120`. Untuk nol benda, ada satu susunan: susunan kosong.

```go
func Factorial(n int) int64
```

## Kontrak

- `n` adalah bilangan bulat dari `0` sampai `20`, inklusif. Nilai di luar rentang bukan bagian soal.
- Kembalikan `n!` sebagai `int64`, termasuk `0! = 1`. Gunakan rekursi.

## Contoh

| Input `n` | Hasil |
| --- | --- |
| `5` | `120` |
| `0` | `1` |
| `1` | `1` |
| `20` | `2432902008176640000` |

Demo memakai baris pertama dan mencetak `120` setelah jawaban benar.

## Sasaran dan petunjuk

Target: `O(n)` waktu dan `O(n)` stack rekursif (biaya konstan untuk `n = 0`).

1. Ikuti [jejak faktorial](../../README.md#turun-dan-kembali-dari-faktorial) untuk melihat nilai yang sudah diketahui tanpa panggilan baru.
2. Setelah submasalah selesai, tentukan operasi yang menggabungkan hasilnya dengan nilai `n` saat ini.
3. `int64` cukup untuk batas input soal. Pastikan perkalian dilakukan dalam `int64`, bukan dikonversi setelah perkalian berpotensi meluap.

Ubah hanya `jawaban.go`, termasuk komentar kompleksitas waktu dan ruang. Tes memeriksa perilaku, bukan membuktikan Big O. Jalankan dari [root proyek](../../../../README.md):

```sh
go run ./level-1/unit-07-recursion/latihan/01-faktorial
go test ./level-1/unit-07-recursion/latihan/01-faktorial -v
```

Sebelum jawaban diisi, demo sengaja panic dan tes sengaja FAIL dengan `jawaban panic: belum dikerjakan`. Kembali ke [materi unit](../../README.md).
