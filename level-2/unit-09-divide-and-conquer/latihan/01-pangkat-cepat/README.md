# Latihan 01 — Pangkat cepat

Tingkat: **Mudah**

[Kembali ke materi Divide and Conquer](../../README.md) · [Peta belajar](../../../../README.md)

## Soal

Hitung pangkat bilangan bulat tanpa mengalikan basis satu per satu sebanyak eksponen.

```go
func Power(base int64, exp int) int64
```

- `exp` adalah bilangan bulat nonnegatif. Hasil dan nilai perantara yang diperlukan muat dalam `int64`; penanganan overflow bukan bagian soal.
- `base` boleh negatif, nol, atau positif. Untuk `exp == 0`, kembalikan `1`, termasuk ketika `base == 0`.
- Gunakan rekursi dengan membagi eksponen, bukan `math.Pow` (yang bekerja dengan bilangan pecahan) atau perkalian linear berulang.

**Contoh:**

| `base` | `exp` | Hasil |
| --- | --- | --- |
| `2` | `10` | `1024` |
| `7` | `0` | `1` |
| `0` | `0` | `1` |
| `-2` | `3` | `-8` |
| `-2` | `4` | `16` |
| `0` | `5` | `0` |

**Target kompleksitas:** `O(log(exp+1))` waktu dan ruang stack untuk eksponen positif. Untuk eksponen nol, waktu dan ruang konstan.

## Petunjuk

1. Lihat [contoh pangkat cepat](../../README.md#02--pangkat-cepat). Berapa hasil jika tidak ada faktor yang harus dikalikan?
2. Untuk eksponen genap, berapa kali hasil submasalah dengan setengah eksponen harus dipakai? Bisakah cukup satu panggilan rekursif?
3. Jika eksponen ganjil, faktor mana yang belum dihitung oleh perkalian hasil setengah eksponen?

## Mengerjakan dan menguji

Isi hanya [`jawaban.go`](jawaban.go): ganti `panic("belum dikerjakan")` dan tulis analisis waktu serta ruang. Jalankan dari root proyek:

```sh
go run ./level-2/unit-09-divide-and-conquer/latihan/01-pangkat-cepat
go test ./level-2/unit-09-divide-and-conquer/latihan/01-pangkat-cepat -v
```

Setelah jawaban benar, demo mencetak `1024`. Sebelum diisi, demo sengaja panic dan tes sengaja FAIL dengan `jawaban panic: belum dikerjakan`. Tes memeriksa perilaku, bukan membuktikan kompleksitas.
