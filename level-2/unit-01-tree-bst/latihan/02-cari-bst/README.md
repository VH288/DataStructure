# 02 — Cari pada BST

**Tingkat: Menengah.**

Periksa apakah sebuah nilai tersimpan dalam BST tanpa memeriksa struktur yang tidak mungkin memuat target itu.

```go
func ContainsBST(root *Node, target int) bool
```

## Kontrak

- Kembalikan `true` jika ada node dengan `Value == target`; jika tidak ada, termasuk saat `root == nil`, kembalikan `false`.
- Input sudah berupa BST strict: semua nilai subtree kiri lebih kecil daripada node, semua nilai subtree kanan lebih besar, dan tidak ada duplikat. Tree asiklik, belum tentu seimbang, dan memiliki maksimal 10.000 node.
- Nilai node dan `target` berada di rentang −1.000 sampai 1.000. Tipe `Node` tersedia di template. Jangan ubah nilai atau link.

## Contoh

| Tree | Target | Hasil |
| --- | --- | --- |
| Root `5`, anak kiri `3`, anak kanan `7` | `7` | `true` |
| Root `5`, anak kiri `3`, anak kanan `7` | `4` | `false` |
| `nil` | `5` | `false` |
| Root `-4`, anak kiri `-7` | `-4` | `true` |

Demo memakai baris pertama dan mencetak `true` setelah jawaban benar.

## Sasaran dan petunjuk

Target: `O(h)` waktu dan `O(1)` ruang tambahan dengan pencarian iteratif, dengan `h` tinggi tree.

1. Baca [aturan BST dan pencarian](../../README.md#aturan-bst-dan-pencarian); tentukan apa arti perbandingan target terhadap node aktif.
2. Telusuri `4` pada tree contoh dengan tangan. Mengapa beralih ke subtree kanan root tidak akan membantu?
3. Pertahankan satu pointer aktif. Tentukan dua kondisi berhenti: target ditemukan atau tidak ada lagi node untuk dibandingkan.

Ubah hanya `jawaban.go`, termasuk komentar kompleksitas waktu dan ruang. Tes memeriksa perilaku, bukan membuktikan Big O. Jalankan dari [root proyek](../../../../README.md):

```sh
go run ./level-2/unit-01-tree-bst/latihan/02-cari-bst
go test ./level-2/unit-01-tree-bst/latihan/02-cari-bst -v
```

Sebelum jawaban diisi, demo sengaja panic dan tes sengaja FAIL dengan `jawaban panic: belum dikerjakan`. Kembali ke [materi unit](../../README.md).
