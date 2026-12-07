# Latihan 02 — Edge redundan

Tingkat: **Menengah**

[Kembali ke materi Union-Find](../../README.md) · [Peta belajar](../../../../README.md)

## Soal

Sebuah graph tak berarah memiliki `n` vertex bernomor `0` sampai `n-1`. Edge diberikan sesuai urutan penambahannya. Temukan edge pertama yang menutup cycle ketika ditambahkan ke graph dari edge-edge sebelumnya.

```go
func FirstRedundantEdge(n int, edges [][2]int) ([2]int, bool)
```

- Setiap endpoint valid; `n >= 0`. Slice `edges` nil dianggap kosong.
- Kembalikan edge pertama yang menutup cycle dan `true`, dengan urutan endpoint persis seperti dalam input. Jangan mencari cycle lain setelahnya.
- Self-loop langsung menutup cycle. Edge paralel, termasuk edge yang endpoint-nya terbalik, menutup cycle jika kedua vertex sudah terhubung.
- Jika tidak ada cycle, termasuk pada graph kosong atau forest, kembalikan `[2]int{0, 0}, false`.
- Jangan mengubah `edges`. Panjang slice paling banyak 10.000.

| `n` | `edges` | Hasil |
| --- | --- | --- |
| 3 | `[(0,1),(1,2),(2,0)]` | `([2,0], true)` |
| 2 | `[(0,1),(1,0)]` | `([1,0], true)` |
| 2 | `[(1,1)]` | `([1,1], true)` |
| 3 | `[(0,1)]` | `([0,0], false)` |

**Target kompleksitas:** `O((V+E) alpha(V))` waktu dan `O(V)` ruang, dengan `V = n`, `E = len(edges)`, dan `alpha` fungsi inverse Ackermann. Operasi Union-Find bersifat amortized, bukan `O(1)` worst-case.

## Petunjuk

1. Pelajari representative dan penggabungan himpunan pada [materi Union-Find](../../README.md).
2. Sebelum menambahkan sebuah edge, apa arti kedua endpoint yang sudah memiliki representative sama?
3. Jika belum terhubung, bagaimana keadaan himpunan berubah untuk edge berikutnya? Periksa juga self-loop dan edge paralel.

## Mengerjakan dan menguji

Isi hanya [`jawaban.go`](jawaban.go): ganti `panic("belum dikerjakan")` dan jelaskan kompleksitas waktu serta ruang di komentar. Jalankan dari root proyek:

```sh
go run ./level-3/unit-07-union-find/latihan/02-edge-redundan
go test ./level-3/unit-07-union-find/latihan/02-edge-redundan -v
```

Setelah jawaban benar, demo mencetak `[2 0] true`. Sebelum diisi, demo sengaja panic dan tes sengaja FAIL dengan `jawaban panic: belum dikerjakan`. Tes memeriksa perilaku, bukan membuktikan kompleksitas.
