# Latihan 02 — Hitung prefix

Tingkat: **Menengah**

[Kembali ke materi Trie](../../README.md) · [Peta belajar](../../../../README.md)

## Soal

Hitung berapa entri kamus yang dimulai dengan awalan tertentu. Bangun trie hitungan di dalam fungsi dengan tipe yang disediakan.

```go
type PrefixNode struct {
    children map[rune]*PrefixNode
    count    int
}

func CountWithPrefix(words []string, prefix string) int
```

- Hitung setiap kemunculan; dua kata identik menyumbang dua hitungan. Kata yang persis sama dengan `prefix` juga dihitung.
- `prefix == ""` menghasilkan `len(words)`, termasuk entri `""`. Awalan tak ditemukan atau daftar kosong menghasilkan `0`; slice nil dianggap kosong.
- Jangan mengubah `words`. Maksimal 10.000 kata, masing-masing paling banyak 1.000 rune; batas panjang yang sama berlaku untuk prefix. Pencocokan per rune, peka huruf besar-kecil, tanpa normalisasi Unicode.

| `words` | `prefix` | Hasil |
| --- | --- | --- |
| `["go","golang","gone","java"]` | `"go"` | 3 |
| `["go","go","gone"]` | `"go"` | 3 |
| `["","go",""]` | `""` | 3 |
| `["😊a","😊猫","猫"]` | `"😊"` | 2 |

**Target kompleksitas:** `O(1+w+T+k)` waktu rata-rata dan `O(1+T)` ruang, dengan `w` jumlah kata, `T` total rune kata, dan `k` panjang prefix dalam rune. Untuk kata nonkosong, `w <= T` sehingga batas waktu biasa ditulis `O(T+k)`; suku `w` memperhitungkan entri kosong.

## Petunjuk

1. Baca [jejak hitungan prefix](../../README.md#hitungan-prefix-dan-batas-segmentasi). Apa arti `count` pada node yang mewakili `go`, dibandingkan dengan flag terminal?
2. Bayangkan memasukkan kata sama dua kali. Apakah penghitung ikut berubah saat jalurnya sudah ada?
3. Pertimbangkan node yang mewakili `""`, dan apa yang harus dikembalikan jika penelusuran prefix tidak menemukan child.

## Mengerjakan dan menguji

Isi hanya [`jawaban.go`](jawaban.go): ganti `panic("belum dikerjakan")` dan jelaskan kompleksitas waktu serta ruang di komentar. Jalankan dari root proyek:

```sh
go run ./level-3/unit-06-trie/latihan/02-hitung-prefix
go test ./level-3/unit-06-trie/latihan/02-hitung-prefix -v
```

Setelah jawaban benar, demo mencetak `3`. Sebelum diisi, demo sengaja panic dan tes sengaja FAIL dengan `jawaban panic: belum dikerjakan`. Tes memeriksa perilaku, bukan membuktikan kompleksitas.
