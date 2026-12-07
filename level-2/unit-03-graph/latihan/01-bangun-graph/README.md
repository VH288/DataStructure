# 01 — Bangun graph

**Tingkat: Mudah.**

Ubah daftar jalur dua arah menjadi daftar tetangga untuk setiap vertex.

```go
func BuildUndirected(n int, edges [][2]int) [][]int
```

## Kontrak

- Ada `0 <= n <= 10.000` vertex dan paling banyak 10.000 edge. Kedua endpoint setiap edge harus berada di `0..n-1`. Daftar edge `nil` setara dengan daftar kosong.
- Hasil mempunyai tepat `n` baris; baris `u` berisi tetangga vertex `u` sesuai urutan kemunculannya pada `edges`. Vertex terisolasi tetap punya baris; baris `nil` dan kosong setara.
- Pertahankan parallel edge. Self-loop menambahkan dua entri pada baris yang sama. Jangan ubah `edges`.

## Contoh

| `n` | `edges` | Hasil |
| --- | --- | --- |
| 3 | `[(0,1),(1,2)]` | `[[1],[0,2],[1]]` |
| 4 | `[(2,0)]` | `[[2],[],[0],[]]` |
| 3 | `[(0,2),(1,0),(0,2)]` | `[[2,1,2],[0],[0,0]]` |
| 2 | `[(1,1)]` | `[[],[1,1]]` |
| 0 | `[]` | `[]` |

Demo memakai baris pertama dan mencetak `[[1] [0 2] [1]]` setelah jawaban benar.

## Sasaran dan petunjuk

Target: `O(V + E)` waktu dan ruang, termasuk hasil, dengan `V = n` dan `E = len(edges)`.

1. Lihat [bentuk adjacency list](../../README.md#adjacency-list-dan-matrix). Tentukan panjang slice luar sebelum menyentuh daftar edge.
2. Telusuri contoh parallel edge dari kiri ke kanan. Baris mana saja yang berubah pada setiap langkah?
3. Ulangi untuk self-loop: dua endpoint sama, tetapi berapa entri yang diminta kontrak?

Ubah hanya `jawaban.go`, termasuk komentar kompleksitas waktu dan ruang. Tes memeriksa perilaku, bukan membuktikan Big O. Jalankan dari [root proyek](../../../../README.md):

```sh
go run ./level-2/unit-03-graph/latihan/01-bangun-graph
go test ./level-2/unit-03-graph/latihan/01-bangun-graph -v
```

Sebelum jawaban diisi, demo sengaja panic dan tes sengaja FAIL dengan `jawaban panic: belum dikerjakan`. Kembali ke [materi unit](../../README.md).
