# 01 — Tinggi tree

**Tingkat: Mudah.**

Ukur kedalaman maksimum sebuah binary tree, misalnya untuk mengetahui berapa banyak tingkat yang diperlukan untuk menggambarnya.

```go
func Height(root *Node) int
```

## Kontrak

- Kembalikan jumlah node pada jalur terpanjang dari root ke leaf. Hitung root dan leaf, bukan jumlah edge.
- Tree kosong (`root == nil`) bertinggi `0`. Tree tidak harus terurut atau seimbang; nilai node tidak memengaruhi tinggi.
- Input adalah binary tree asiklik dengan maksimal 10.000 node; nilai `Value` dari −1.000 sampai 1.000. Tipe `Node` tersedia di template. Jangan ubah nilai atau link.

## Contoh

| Input | Hasil |
| --- | --- |
| Root `2` dengan anak kiri `1` dan anak kanan `3` | `2` |
| `nil` | `0` |
| Satu node | `1` |
| Rantai tiga node, masing-masing memiliki paling banyak satu anak | `3` |

Demo memakai baris pertama dan mencetak `2` setelah jawaban benar.

## Sasaran dan petunjuk

Target: `O(n)` waktu untuk `n` node dan `O(h)` ruang tambahan untuk call stack, dengan `h` tinggi tree.

1. Mulai dari definisi [tinggi tree](../../README.md#node-dan-tinggi-tree). Apa yang bisa langsung dikembalikan saat pointer `nil`?
2. Anggap setiap anak adalah root dari tree yang lebih kecil. Jika kedua cabang berbeda tinggi, cabang mana yang menentukan jalur terpanjang?
3. Coba hitung manual satu node: apakah langkahmu menghitung node itu, walaupun kedua link-nya `nil`?

Ubah hanya `jawaban.go`, termasuk komentar kompleksitas waktu dan ruang. Tes memeriksa perilaku, bukan membuktikan Big O. Jalankan dari [root proyek](../../../../README.md):

```sh
go run ./level-2/unit-01-tree-bst/latihan/01-tinggi-tree
go test ./level-2/unit-01-tree-bst/latihan/01-tinggi-tree -v
```

Sebelum jawaban diisi, demo sengaja panic dan tes sengaja FAIL dengan `jawaban panic: belum dikerjakan`. Kembali ke [materi unit](../../README.md).
