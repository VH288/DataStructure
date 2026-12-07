# Latihan 03 — Segmentasi kata

Tingkat: **Sulit**

[Kembali ke materi Trie](../../README.md) · [Peta belajar](../../../../README.md)

## Soal

Tentukan apakah seluruh teks dapat disusun dari kata-kata kamus yang disambungkan tanpa spasi atau celah. Gunakan trie untuk menelusuri kandidat kata dan dynamic programming (DP) untuk mencatat batas segmentasi.

```go
type WordNode struct {
    children map[rune]*WordNode
    terminal bool
}

func CanSegment(s string, dictionary []string) bool
```

- Kata kamus selalu nonkosong. Duplikat diperbolehkan dan kata yang sama boleh dipakai berulang kali. Potongan harus sama dengan sebuah kata utuh, bukan sekadar awalannya.
- `s == ""` selalu menghasilkan `true`; teks nonkosong dengan kamus kosong menghasilkan `false`. Slice kamus nil dianggap kosong.
- Jangan mengubah `dictionary`. Maksimal 10.000 kata; panjang teks dan tiap kata maksimal 1.000 rune. Pencocokan per rune, peka huruf besar-kecil, tanpa normalisasi Unicode.

| `s` | `dictionary` | Hasil |
| --- | --- | --- |
| `"leetcode"` | `["leet","code"]` | `true` |
| `"catsandog"` | `["cats","dog","sand","and","cat"]` | `false` |
| `"aaaaab"` | `["aaaa","aaa","aab"]` | `true` (`"aaa" + "aab"`) |
| `"你好你好"` | `["你好"]` | `true` |
| `""` | `[]` | `true` |

**Target kompleksitas:** `O(D+r·L)` waktu rata-rata untuk kamus nonkosong dan `O(1+D+r)` ruang, dengan `D` total rune kamus, `r` panjang teks dalam rune, dan `L` panjang kata terpanjang. Tangani teks kosong atau kamus kosong langsung. Hindari rekursi eksponensial yang menelusuri ulang batas yang sama.

## Petunjuk

1. Baca [jejak batas segmentasi](../../README.md#hitungan-prefix-dan-batas-segmentasi) dan [teori state DP](../../../unit-01-dynamic-programming/README.md#dari-pertanyaan-ke-state). Apa arti sebuah batas rune yang sudah bisa dicapai? Batas mana yang pasti dapat dicapai sebelum memilih kata?
2. Dari batas yang sudah dicapai, mulai penelusuran di root. Bedakan anak tidak ada, node nonterminal yang mungkin masih punya kelanjutan, dan node terminal yang membentuk satu potongan sah.
3. Periksa `aaaaab` secara manual. Mengapa menyimpan hanya kandidat terpanjang dapat membuang batas yang diperlukan untuk mencapai akhir teks?

## Mengerjakan dan menguji

Isi hanya [`jawaban.go`](jawaban.go): ganti `panic("belum dikerjakan")` dan jelaskan kompleksitas waktu serta ruang di komentar. Jalankan dari root proyek:

```sh
go run ./level-3/unit-06-trie/latihan/03-segmentasi-kata
go test ./level-3/unit-06-trie/latihan/03-segmentasi-kata -v
```

Setelah jawaban benar, demo mencetak `true`. Sebelum diisi, demo sengaja panic dan tes sengaja FAIL dengan `jawaban panic: belum dikerjakan`. Tes memeriksa perilaku, bukan membuktikan kompleksitas.
