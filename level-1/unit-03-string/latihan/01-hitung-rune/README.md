# 01 — Hitung rune

**Mudah** · [Kembali ke Unit String](../../README.md#latihan)

Sebuah kolom teks menampilkan jumlah *code point* Unicode yang sudah diketik, bukan jumlah byte yang disimpan. Hitung jumlah tersebut.

## Kontrak

```go
func CountRunes(s string) int
```

- `s` adalah string UTF-8 valid berisi paling banyak 1.000 rune.
- Kembalikan jumlah rune; string kosong menghasilkan `0`.
- Jangan menggabungkan rune atau menormalisasi teks. `"e\u0301"` dihitung sebagai dua rune meskipun terlihat seperti satu karakter.

| `s` | Hasil |
| --- | --- |
| `"Go😊"` | `3` |
| `""` | `0` |
| `"Go"` | `2` |
| `"你好"` | `2` |
| `"e\u0301"` | `2` |

## Sasaran dan petunjuk

Target: waktu `O(b)` untuk `b` byte masukan dan ruang kerja `O(1)`.

1. Lihat [jejak UTF-8](../../README.md#penelusuran-manual). Apa yang dihitung `len(s)` pada contoh pertama?
2. Pilih cara membaca satu rune per langkah. Apakah menghitung saja perlu menyimpan semua rune?

## Mengerjakan dan memeriksa

Ubah hanya `jawaban.go` dan jelaskan biaya waktu dan ruang di komentar template. Dari [root proyek](../../../../README.md):

```sh
go run ./level-1/unit-03-string/latihan/01-hitung-rune
go test ./level-1/unit-03-string/latihan/01-hitung-rune -v
```

Demo memakai `"Go😊"` dan mencetak `3` setelah dikerjakan. Sebelumnya, demo sengaja panic dan tes sengaja FAIL dengan `jawaban panic: belum dikerjakan`. Tes tidak mengukur kompleksitas.
