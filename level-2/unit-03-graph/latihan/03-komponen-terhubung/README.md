# 03 — Komponen terhubung

**Tingkat: Sulit.**

Beberapa stasiun terhubung oleh jalur dua arah. Hitung berapa kelompok terpisah yang terbentuk: dua stasiun masuk kelompok yang sama bila ada jalur yang menghubungkan keduanya, langsung ataupun lewat stasiun lain.

```go
func CountComponents(n int, edges [][2]int) int
```

## Kontrak

- Ada `0 <= n <= 10.000` vertex dan paling banyak 10.000 edge. Kedua endpoint setiap edge berada dalam `0..n-1`. Daftar edge `nil` setara dengan daftar kosong. Jangan ubah `edges`.
- Graph undirected. Hitung semua komponen, termasuk satu komponen untuk setiap vertex terisolasi. Graph tanpa vertex punya nol komponen.
- Cycle, parallel edge, dan self-loop diperbolehkan; hubungan yang berulang tidak menambah komponen.

## Contoh

| `n` | `edges` | Hasil |
| --- | --- | --- |
| 5 | `[(0,1),(1,2),(3,4)]` | `2` |
| 0 | `[]` | `0` |
| 3 | `[]` | `3` |
| 4 | `[(0,1),(1,2),(2,0),(3,3)]` | `2` |

Demo memakai baris pertama dan mencetak `2` setelah jawaban benar.

## Sasaran dan petunjuk

Target: `O(V + E)` waktu dan ruang, termasuk representasi graph, dengan `V = n` dan `E = len(edges)`.

1. Lanjutkan [jejak komponen dengan stack](../../README.md#komponen-dengan-stack). Bangun adjacency list lokal; soal ini tidak perlu mengimpor jawaban latihan lain.
2. Telusuri segitiga `0 — 1 — 2 — 0`. Tentukan kapan menandai vertex agar dua edge menuju vertex yang sama tidak memasukkannya dua kali.
3. Setelah stack habis, tentukan cara menemukan komponen berikutnya, termasuk vertex yang tidak muncul pada daftar edge.

Ubah hanya `jawaban.go`, termasuk komentar kompleksitas waktu dan ruang. Tes memeriksa perilaku, bukan membuktikan Big O. Jalankan dari [root proyek](../../../../README.md):

```sh
go run ./level-2/unit-03-graph/latihan/03-komponen-terhubung
go test ./level-2/unit-03-graph/latihan/03-komponen-terhubung -v
```

Sebelum jawaban diisi, demo sengaja panic dan tes sengaja FAIL dengan `jawaban panic: belum dikerjakan`. Kembali ke [materi unit](../../README.md).
