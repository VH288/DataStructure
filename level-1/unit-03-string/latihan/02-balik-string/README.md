# 02 — Balik string

**Menengah** · [Kembali ke Unit String](../../README.md#latihan)

Buat efek teks terbalik dengan membalik urutan rune, tanpa merusak encoding emoji atau huruf multibyte.

## Kontrak

```go
func Reverse(s string) string
```

- `s` adalah string UTF-8 valid berisi paling banyak 1.000 rune.
- Kembalikan string dengan urutan rune terbalik. Pertahankan semua rune, termasuk spasi, kapitalisasi, dan tanda gabungan. Jangan menormalisasi atau mengelompokkan rune menjadi karakter visual.
- String kosong tetap kosong.

| `s` | Hasil |
| --- | --- |
| `"Go😊"` | `"😊oG"` |
| `""` | `""` |
| `"界"` | `"界"` |
| `" ab "` | `" ba "` |
| `"你好"` | `"好你"` |
| `"e\u0301"` | `"\u0301e"` |

## Sasaran dan petunjuk

Target: waktu `O(r)` dan ruang `O(r)` untuk `r` rune, termasuk representasi dan keluaran.

1. Baca [konversi slice rune](../../README.md#slice-rune-dan-stringsbuilder). Representasi mana yang bisa diubah berdasarkan indeks rune?
2. Telusuri tiga rune di kertas. Posisi mana yang saling bertukar, dan kapan dua ujung bertemu atau bersilangan?
3. Apa yang perlu dikonversi kembali setelah urutan rune benar?

## Mengerjakan dan memeriksa

Ubah hanya `jawaban.go` dan jelaskan biaya waktu dan ruang di komentar template. Dari [root proyek](../../../../README.md):

```sh
go run ./level-1/unit-03-string/latihan/02-balik-string
go test ./level-1/unit-03-string/latihan/02-balik-string -v
```

Demo memakai `"Go😊"` dan mencetak `😊oG` setelah dikerjakan. Sebelumnya, demo sengaja panic dan tes sengaja FAIL dengan `jawaban panic: belum dikerjakan`. Tes tidak mengukur kompleksitas.
