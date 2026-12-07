# 02 — Periksa edge

**Tingkat: Menengah.**

Periksa apakah ada hubungan langsung dari vertex asal ke vertex tujuan pada adjacency list.

```go
func HasEdge(adj [][]int, u, v int) bool
```

## Kontrak

- Vertex yang valid memiliki indeks `0..len(adj)-1`. Ada paling banyak 10.000 baris dan paling banyak 10.000 entri per baris; setiap entri adalah indeks vertex yang valid.
- Kembalikan `true` jika kedua indeks valid dan `v` tercantum pada baris `u`. Edge balik tidak dianggap sama, dan jalur lewat vertex lain bukan edge langsung.
- Graph `nil` atau kosong, indeks negatif atau di luar rentang, serta baris asal tanpa tetangga menghasilkan `false`. Self-loop menghasilkan `true` hanya jika tercantum. Jangan ubah `adj` atau isinya.

## Contoh

| `adj` | `u, v` | Hasil |
| --- | --- | --- |
| `[[1],[]]` | `0, 1` | `true` |
| `[[1],[]]` | `1, 0` | `false` |
| `[[1],[2],[]]` | `0, 2` | `false` |
| `[[0]]` | `0, 0` | `true` |
| `[[0]]` | `0, -1` | `false` |
| `[]` | `0, 0` | `false` |

Demo memakai baris pertama dan mencetak `true` setelah jawaban benar.

## Sasaran dan petunjuk

Target: `O(deg(u))` waktu untuk memindai baris asal, ditambah cek indeks konstan, dan `O(1)` ruang tambahan.

1. Bandingkan [graph directed dan undirected](../../README.md#02--directed-dan-undirected). Baris mana menyimpan edge keluar dari `u`?
2. Tentukan kapan pengecekan bisa berhenti sebelum mengakses baris asal. Periksa kedua indeks.
3. Coba target yang hanya muncul di baris lain, lalu coba target yang berada di ujung baris asal.

Ubah hanya `jawaban.go`, termasuk komentar kompleksitas waktu dan ruang. Tes memeriksa perilaku, bukan membuktikan Big O. Jalankan dari [root proyek](../../../../README.md):

```sh
go run ./level-2/unit-03-graph/latihan/02-periksa-edge
go test ./level-2/unit-03-graph/latihan/02-periksa-edge -v
```

Sebelum jawaban diisi, demo sengaja panic dan tes sengaja FAIL dengan `jawaban panic: belum dikerjakan`. Kembali ke [materi unit](../../README.md).
