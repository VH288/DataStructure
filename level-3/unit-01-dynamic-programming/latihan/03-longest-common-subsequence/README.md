# Latihan 03 — Longest Common Subsequence

Tingkat: **Sulit**

[Kembali ke materi Dynamic Programming](../../README.md) · [Peta belajar](../../../../README.md)

## Soal

Cari panjang subsequence bersama terpanjang dari dua string.

```go
func LCSLength(a, b string) int
```

Subsequence diperoleh dengan menghapus nol atau lebih rune tanpa mengubah urutan rune yang tersisa. Rune yang dipilih tidak harus bersebelahan: `"ace"` adalah subsequence dari `"abcde"`, tetapi bukan substring-nya. Kembalikan panjangnya, bukan subsequence itu sendiri.

- Setiap string berisi paling banyak 200 rune; string kosong diperbolehkan.
- Bandingkan rune secara case-sensitive tanpa normalisasi Unicode. Satu rune belum tentu satu karakter visual (grapheme).
- Rune yang berulang boleh dipilih sesuai jumlah kemunculannya dan urutannya. Jika salah satu string kosong atau tidak ada rune yang cocok, hasilnya `0`.

**Contoh:**

| `a` | `b` | Hasil |
| --- | --- | --- |
| `"abcde"` | `"ace"` | `3` |
| `"😊a界"` | `"😊界"` | `2` |
| `"aab"` | `"aba"` | `2` |
| `"abc"` | `"XYZ"` | `0` |
| `""` | `"abc"` | `0` |
| `"aA"` | `"AA"` | `1` |

**Target kompleksitas:** untuk `m` dan `n` jumlah rune masing-masing string, `O(mn)` waktu dan `O(min(m,n))` ruang state DP. Konversi kedua string ke rune membutuhkan `O(m+n)` ruang tambahan secara terpisah; karena itu ruang tambahan totalnya `O(m+n)`, bukan `O(min(m,n))`.

## Petunjuk

1. Pelajari [jejak LCS prefix](../../README.md#state-amount-dan-lcs-prefix). Apa arti state untuk dua prefix, dan berapa nilainya jika salah satu prefix kosong?
2. Bandingkan rune terakhir kedua prefix. State mana yang sudah diketahui ketika keduanya cocok? Jika berbeda, prefix mana yang dapat dipendekkan untuk mencari pilihan terbaik?
3. Tentukan urutan pengisian agar state yang diperlukan sudah tersedia. Untuk menghemat ruang, pikirkan baris sebelumnya dan baris aktif, serta string mana yang sebaiknya menjadi lebar baris. Pastikan state lama tidak tertimpa sebelum digunakan.

## Mengerjakan dan menguji

Isi hanya [`jawaban.go`](jawaban.go): ganti `panic("belum dikerjakan")` dan tulis analisis waktu serta ruang, termasuk penyimpanan rune. Jalankan dari root proyek:

```sh
go run ./level-3/unit-01-dynamic-programming/latihan/03-longest-common-subsequence
go test ./level-3/unit-01-dynamic-programming/latihan/03-longest-common-subsequence -v
```

Setelah jawaban benar, demo mencetak `3`. Sebelum diisi, demo sengaja panic dan tes sengaja FAIL dengan `jawaban panic: belum dikerjakan`. Tes memeriksa perilaku, bukan membuktikan kompleksitas.
