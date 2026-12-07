# 01 — Dari slice

**Tingkat: Mudah.**

Ubah urutan nilai yang tersimpan dalam slice menjadi rantai node, misalnya saat hendak menambahkan atau melepas node dengan mengubah link.

```go
func FromSlice(values []int) *Node
```

## Kontrak

- Kembalikan head dengan satu node per elemen, dalam urutan input. Pertahankan setiap duplikat sebagai elemen tersendiri.
- Node terakhir menunjuk `nil`. Input nil atau berpanjang nol menghasilkan pointer `nil`.
- Jangan ubah `values`. Panjang input maksimal 10.000, dengan nilai dari −1.000 sampai 1.000. Tipe `Node` sudah tersedia di template.

## Contoh

| Input | Rantai hasil |
| --- | --- |
| `[1,2,3]` | `1 → 2 → 3 → nil` |
| `[]` | `nil` |
| `[-4]` | `-4 → nil` |
| `[3,3,0]` | `3 → 3 → 0 → nil` |

Demo memakai baris pertama dan mencetak `[1 2 3]` setelah jawaban benar.

## Sasaran dan petunjuk

Target: `O(n)` waktu dan `O(n)` ruang untuk node hasil, dengan `O(1)` ruang tambahan di luar hasil.

1. Lihat cara membuat dan menyambung node pada [contoh traversal](../../README.md#01--bangun-dan-traversal).
2. Pisahkan kebutuhan menyimpan node pertama dari kebutuhan menemukan tempat menambahkan node berikutnya.
3. Apa yang terjadi pada biaya total jika setiap penambahan mencari ujung dari head?

Ubah hanya `jawaban.go`, termasuk komentar kompleksitas waktu dan ruang. Tes memeriksa perilaku, bukan membuktikan Big O. Jalankan dari [root proyek](../../../../README.md):

```sh
go run ./level-1/unit-06-linked-list/latihan/01-dari-slice
go test ./level-1/unit-06-linked-list/latihan/01-dari-slice -v
```

Sebelum jawaban diisi, demo sengaja panic dan tes sengaja FAIL dengan `jawaban panic: belum dikerjakan`. Kembali ke [materi unit](../../README.md).
