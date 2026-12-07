# 02 — Hitung pembagian

**Menengah** · [Kembali ke Unit Big O](../../README.md#latihan)

Bayangkan kamu membagi setumpuk benda menjadi dua dan hanya membawa bagian yang lebih kecil untuk dibagi lagi. Berapa kali kamu membagi sampai tersisa paling banyak satu benda?

## Kontrak

```go
func HalvingSteps(n int) int
```

- `n` adalah bilangan bulat dari `0` sampai `1_000_000`, inklusif.
- Setiap langkah mengganti `n` dengan hasil pembagian integer `n / 2`. Untuk `n` ganjil, bulatkan ke bawah.
- Kembalikan jumlah pembagian yang dilakukan sampai `n <= 1`. Jika awalnya `0` atau `1`, hasilnya `0`.

| `n` | Hasil | Jejak |
| ---: | ---: | --- |
| 16 | 4 | `16 → 8 → 4 → 2 → 1` |
| 7 | 2 | `7 → 3 → 1` |
| 2 | 1 | `2 → 1` |
| 1 | 0 | Tidak dibagi |
| 0 | 0 | Tidak dibagi |
| 1.000.000 | 19 | Setelah 18 pembagian tersisa `3`, lalu menjadi `1`. |

## Sasaran dan petunjuk

Target: waktu `O(log n)` saat `n` membesar dan ruang tambahan `O(1)`; `0` dan `1` selesai dalam waktu konstan.

1. Periksa apakah pembagian diperlukan sebelum menghitung sebuah langkah. Apa yang membedakan kasus `2` dari `1`?
2. Apakah kamu perlu menyimpan seluruh jejak atau cukup informasi dari langkah saat ini?

Baca [contoh logaritmik dan ruang tambahan](../../README.md#02--logaritmik-dan-ruang-tambahan) untuk melihat pembagian integer di Go.

## Mengerjakan dan memeriksa

Ubah hanya `jawaban.go`. Jelaskan biaya waktu dan ruang pada komentar template. Dari direktori proyek, jalankan:

```sh
go run ./level-1/unit-01-big-o/latihan/02-hitung-pembagian
go test ./level-1/unit-01-big-o/latihan/02-hitung-pembagian -v
```

Demo memakai `16` dan seharusnya mencetak `4` setelah dikerjakan. Sebelum itu demo sengaja panic dan tes sengaja FAIL dengan `jawaban panic: belum dikerjakan`. Tes tidak mengukur kompleksitas.
