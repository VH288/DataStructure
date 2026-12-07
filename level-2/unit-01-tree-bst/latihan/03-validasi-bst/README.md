# 03 — Validasi BST

**Tingkat: Sulit.**

Periksa apakah sebuah binary tree memenuhi aturan BST sebelum mengandalkan urutannya untuk pencarian.

```go
func IsValidBST(root *Node) bool
```

## Kontrak

- Kembalikan `true` jika, untuk setiap node, **semua** nilai di subtree kirinya lebih kecil dan **semua** nilai di subtree kanannya lebih besar. Perbandingan ketat: nilai duplikat membuat tree tidak valid.
- Tree kosong (`root == nil`) valid. Tree valid tidak harus seimbang.
- Input adalah binary tree asiklik, belum tentu BST, dengan maksimal 10.000 node dan nilai dari −1.000 sampai 1.000. Tipe `Node` tersedia di template. Jangan ubah nilai atau link.

## Contoh

| Input | Hasil |
| --- | --- |
| `nil` | `true` |
| Root `5`, anak kiri `3`, anak kanan `7` | `true` |
| Root `5`, anak kanannya `7`, dan anak kiri dari node `7` bernilai `4` | `false` |
| Root `5` dengan anak kiri bernilai `5` | `false` |
| Rantai kanan `1 → 2 → 3` | `true` |

Demo memakai baris pertama dan mencetak `true` setelah jawaban benar.

## Sasaran dan petunjuk

Target: `O(n)` waktu dan `O(h)` ruang tambahan, dengan `n` jumlah node dan `h` tinggi tree. Tidak perlu menyimpan semua nilai atau mengurutkannya.

1. Mulai dari [jejak batas leluhur](../../README.md#batas-leluhur-bst). Mengapa kondisi `4 < 7` belum cukup?
2. Pikirkan rentang yang boleh diisi sebuah subtree. Saat turun satu link, batas mana yang diperketat dan mana yang masih harus dipertahankan?
3. Uji penalaranmu pada nilai yang sama dengan salah satu batas, dan pada root yang belum mewarisi batas dari leluhur mana pun.

Ubah hanya `jawaban.go`, termasuk komentar kompleksitas waktu dan ruang. Tes memeriksa perilaku, bukan membuktikan Big O. Jalankan dari [root proyek](../../../../README.md):

```sh
go run ./level-2/unit-01-tree-bst/latihan/03-validasi-bst
go test ./level-2/unit-01-tree-bst/latihan/03-validasi-bst -v
```

Sebelum jawaban diisi, demo sengaja panic dan tes sengaja FAIL dengan `jawaban panic: belum dikerjakan`. Kembali ke [materi unit](../../README.md).
