# Latihan 03 — Window minimum

Tingkat: **Sulit**

[Kembali ke materi Sliding Window](../../README.md) · [Peta belajar](../../../../README.md)

## Soal

Cari potongan terpendek dari teks sumber yang berisi semua rune yang diminta oleh target. Jika target meminta dua `a`, satu `a` tidak cukup.

```go
func MinWindow(s, target string) string
```

- `s` dan `target` masing-masing berisi paling banyak 1.000 rune. Perbandingan peka huruf besar-kecil, tanpa normalisasi Unicode. Panjang diukur dalam rune, bukan byte; satu rune belum tentu satu karakter visual.
- Potongan harus kontigu dan berupa substring dari `s`. Untuk setiap rune, frekuensinya di window harus **setidaknya** frekuensinya di `target`. Urutan dalam target tidak wajib diikuti; rune berlebih boleh ada.
- Bila beberapa potongan memiliki panjang minimum yang sama, pilih yang mulai paling kiri di `s`.
- Kembalikan `""` jika target kosong atau tidak ada potongan yang mencukupi.

**Contoh:**

| `s` | `target` | Hasil |
| --- | --- | --- |
| `"ADOBECODEBANC"` | `"ABC"` | `"BANC"` |
| `"aaab"` | `"aab"` | `"aab"` |
| `"baxab"` | `"ab"` | `"ba"` (seri dengan `"ab"`, tetapi mulai lebih kiri) |
| `"😊a界😊"` | `"界😊"` | `"界😊"` |
| `"ab"` | `"aa"` | `""` |

**Target kompleksitas:** `O(r+t)` waktu dan `O(r+t)` ruang, termasuk representasi rune dan map. `r` adalah jumlah rune `s`, `t` adalah jumlah rune `target`; asumsi akses map rata-rata `O(1)`.

## Petunjuk

1. Lihat [contoh frekuensi kebutuhan](../../README.md#03--frekuensi-kebutuhan). Kapan penambahan atau pelepasan satu rune benar-benar mengubah status suatu kebutuhan?
2. Selama jendela masih valid, bandingkan kandidat sebelum membuang rune paling kiri. Apa yang harus terjadi pada kandidat bila panjangnya seri?
3. Simpan batas kandidat terbaik. Kapan cukup mengubah batas, dan kapan perlu membentuk string hasil?

## Mengerjakan dan menguji

Isi hanya [`jawaban.go`](jawaban.go): ganti `panic("belum dikerjakan")` dan tulis analisis waktu serta ruang. Jalankan dari root proyek:

```sh
go run ./level-2/unit-07-sliding-window/latihan/03-window-minimum
go test ./level-2/unit-07-sliding-window/latihan/03-window-minimum -v
```

Setelah jawaban benar, demo mencetak `BANC`. Sebelum diisi, demo sengaja panic dan tes sengaja FAIL dengan `jawaban panic: belum dikerjakan`. Tes memeriksa perilaku, bukan membuktikan kompleksitas.
