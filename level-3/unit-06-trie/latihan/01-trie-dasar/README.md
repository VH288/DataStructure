# Latihan 01 — Trie dasar

Tingkat: **Mudah**

[Kembali ke materi Trie](../../README.md) · [Peta belajar](../../../../README.md)

## Soal

Buat kamus yang bisa menyimpan kata, mengecek kata utuh, dan mengecek apakah ada jalur untuk sebuah awalan.

```go
type Trie struct {
    children map[rune]*Trie
    terminal bool
}

func NewTrie() *Trie
func (t *Trie) Insert(word string)
func (t *Trie) Search(word string) bool
func (t *Trie) StartsWith(prefix string) bool
```

- Panggil `NewTrie` untuk memperoleh trie kosong; zero value `Trie` tidak diwajibkan siap pakai. Setiap trie mempunyai state sendiri.
- `Insert` menyimpan kata tanpa menghapus kata lain. Penyisipan duplikat tidak mengubah hasil pencarian.
- `Search` bernilai `true` hanya untuk kata yang disisipkan persis. `Search("")` baru bernilai `true` setelah `Insert("")`.
- `StartsWith` bernilai `true` untuk setiap awalan kata yang tersimpan, termasuk kata utuh. `StartsWith("")` selalu `true`, termasuk pada trie baru.
- Maksimal 10.000 penyisipan per trie; setiap string paling banyak 1.000 rune. Pencocokan per rune, peka huruf besar-kecil, tanpa normalisasi Unicode.

Contoh urutan pada trie baru:

| Operasi | Hasil |
| --- | --- |
| `Insert("go")`, `Insert("golang")` | Menyimpan keduanya |
| `Search("go")` | `true` |
| `Search("gol")` | `false` |
| `StartsWith("gol")` | `true` |

Jika hanya `😊猫` yang disimpan, `Search("😊")` bernilai `false`, tetapi `StartsWith("😊")` bernilai `true`.

**Target kompleksitas:** constructor `O(1)`; tiap operasi string `O(1+k)` waktu rata-rata dengan `k` panjang input dalam rune. Ruang trie `O(1+U)` untuk `U` node awalan unik di luar root.

## Petunjuk

1. Baca [prefix tree dan node terminal](../../README.md#prefix-tree-dan-node-terminal). Apa yang diwakili root ketika input berisi nol rune?
2. Ikuti rune dari root. Apa perlakuan untuk edge yang belum ada saat `Insert`, dan saat hanya membaca?
3. Bandingkan syarat akhir `Search` dan `StartsWith` pada node yang sama. Mana yang memerlukan flag terminal?

## Mengerjakan dan menguji

Isi hanya [`jawaban.go`](jawaban.go): ganti `panic("belum dikerjakan")` dan jelaskan kompleksitas waktu serta ruang di komentar. Jalankan dari root proyek:

```sh
go run ./level-3/unit-06-trie/latihan/01-trie-dasar
go test ./level-3/unit-06-trie/latihan/01-trie-dasar -v
```

Setelah jawaban benar, demo mencetak `true`, `false`, dan `true` pada tiga baris. Sebelum diisi, demo sengaja panic dan tes sengaja FAIL dengan `jawaban panic: belum dikerjakan`. Tes memeriksa perilaku, bukan membuktikan kompleksitas.
