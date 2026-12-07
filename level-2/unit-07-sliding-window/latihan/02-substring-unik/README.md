# Latihan 02 — Substring unik

Tingkat: **Menengah**

[Kembali ke materi Sliding Window](../../README.md) · [Peta belajar](../../../../README.md)

## Soal

Cari panjang potongan terpanjang dari sebuah teks yang tidak mengandung rune berulang. Kamu hanya perlu mengembalikan panjangnya.

```go
func LongestUniqueLength(s string) int
```

- `s` berisi paling banyak 1.000 rune. Substring harus kontigu; jangan mengambil rune sambil melompati posisi di tengah.
- Kembalikan panjang dalam **rune**, bukan byte UTF-8. Rune dibandingkan apa adanya, peka huruf besar-kecil dan tanpa normalisasi Unicode; satu rune belum tentu satu karakter visual.
- String kosong menghasilkan `0`.

**Contoh:** `"abcabcbb" → 3` (`"abc"`); `"😊a😊b" → 3` (`"a😊b"`); `"aaaa" → 1`.

**Target kompleksitas:** `O(r)` waktu dan `O(u)` ruang tambahan, dengan `r` jumlah rune dan `u` jumlah rune berbeda dalam `s`, dengan akses map rata-rata `O(1)`.

## Petunjuk

1. Setelah satu rune masuk, rune mana yang bisa membuat jendela tidak lagi unik? Lihat [jejak window unik](../../README.md#02--window-unik).
2. Untuk mencapai target ruang, informasi apa dari kemunculan terakhir yang cukup untuk menentukan apakah rune itu masih berada dalam jendela? Pikirkan `"abba"`: saat `a` terakhir masuk, kemunculan pertamanya sudah di luar jendela.
3. Saat memakai `range` pada string, bagaimana mencatat posisi rune tanpa memakai indeks byte yang disediakan Go?

## Mengerjakan dan menguji

Isi hanya [`jawaban.go`](jawaban.go): ganti `panic("belum dikerjakan")` dan tulis analisis waktu serta ruang. Jalankan dari root proyek:

```sh
go run ./level-2/unit-07-sliding-window/latihan/02-substring-unik
go test ./level-2/unit-07-sliding-window/latihan/02-substring-unik -v
```

Setelah jawaban benar, demo mencetak `3`. Sebelum diisi, demo sengaja panic dan tes sengaja FAIL dengan `jawaban panic: belum dikerjakan`. Tes memeriksa perilaku, bukan membuktikan kompleksitas.
