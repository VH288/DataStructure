# 03 — Deteksi siklus

**Tingkat: Sulit.**

Periksa apakah sebuah rantai aman diikuti sampai `nil` atau link-nya akan berputar kembali ke node yang sama.

```go
func HasCycle(head *Node) bool
```

## Kontrak

- Kembalikan `true` jika mengikuti `Next` dari head akan mengunjungi node yang sama lagi; jika rantai mencapai `nil`, kembalikan `false`.
- Head nil menghasilkan `false`. Dua node dengan nilai sama tidak otomatis membentuk siklus.
- Jangan ubah nilai atau link node. Maksimal 10.000 node berbeda dapat dijangkau, dengan nilai dari −1.000 sampai 1.000. Tipe `Node` sudah tersedia di template.

## Contoh

| Input | Hasil |
| --- | --- |
| `1 → 2 → 3 → 4 → 2` (kembali ke node kedua) | `true` |
| `1 → 2 → 3 → 4 → nil` | `false` |
| Satu node dengan `Next` menunjuk dirinya sendiri | `true` |
| `nil` | `false` |

Demo memakai baris pertama dan mencetak `true` setelah jawaban benar.

## Sasaran dan petunjuk

Target: `O(n)` waktu dan `O(1)` ruang tambahan dengan metode dua kecepatan (Floyd), untuk `n` node berbeda yang terjangkau. Menyimpan semua pointer yang telah dikunjungi bisa menjawab soal, tetapi menggunakan `O(n)` ruang tambahan.

1. Bandingkan jejak siklik dan asiklik pada [contoh dua kecepatan](../../README.md#03--dua-kecepatan).
2. Pikirkan apa yang harus diperiksa sebelum maju dua link, termasuk pada list dengan nol, satu, atau dua node.
3. Kedua pointer mulai di posisi yang sama. Kapan pertemuan merupakan bukti siklus, dan apa yang harus dibandingkan?

Ubah hanya `jawaban.go`, termasuk komentar kompleksitas waktu dan ruang. Tes memeriksa perilaku, bukan membuktikan Big O. Jalankan dari [root proyek](../../../../README.md):

```sh
go run ./level-1/unit-06-linked-list/latihan/03-deteksi-siklus
go test ./level-1/unit-06-linked-list/latihan/03-deteksi-siklus -v
```

Sebelum jawaban diisi, demo sengaja panic dan tes sengaja FAIL dengan `jawaban panic: belum dikerjakan`. Kembali ke [materi unit](../../README.md).
