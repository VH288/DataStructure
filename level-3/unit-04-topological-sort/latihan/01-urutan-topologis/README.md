# Latihan 01 — Urutan topologis

Tingkat: **Mudah**

[Kembali ke materi Topological Sort](../../README.md) · [Peta belajar](../../../../README.md)

## Soal

Susun urutan pekerjaan dengan mengikuti semua ketergantungan. Bila beberapa pekerjaan siap pada langkah yang sama, pilih nomor terkecil.

```go
func TopologicalOrder(n int, edges [][2]int) ([]int, bool)
```

- Ada `0..10.000` vertex bernomor `0..n-1` dan paling banyak 10.000 edge. Setiap pasangan `[from, to]` berarti `from → to`. Endpoint valid adalah prasyarat; edge duplikat dan self-loop diperbolehkan. Slice nil dianggap kosong.
- Jika graf tidak bersiklus, kembalikan semua vertex tepat sekali dan `true`. Pada **setiap** langkah, pilih vertex siap terkecil, termasuk vertex terisolasi. Jika `n = 0`, kembalikan urutan kosong dan `true`.
- Jika graf bersiklus, kembalikan `(nil, false)`, bukan urutan parsial. Tes membandingkan isi slice, jadi slice nil dan kosong setara.
- Jangan ubah `edges`.

| `n` | `edges` | Hasil |
| --- | --- | --- |
| 4 | `[(0,2),(1,2),(2,3)]` | `([0,1,2,3], true)` |
| 3 | `[(0,1)]` | `([0,1,2], true)` |
| 3 | `[(1,2),(1,2)]` | `([0,1,2], true)` |
| 3 | `[(1,2),(2,1)]` | `(nil, false)` |
| 1 | `[(0,0)]` | `(nil, false)` |
| 0 | `[]` | `([], true)` |

**Target kompleksitas:** `O((V+E)·log(V+1))` waktu untuk graf nonkosong dan `O(V+E)` ruang, dengan `V` jumlah vertex dan `E` jumlah edge. Graf kosong cukup ditangani dalam waktu konstan. Gunakan priority queue.

## Petunjuk

1. Ikuti [jejak Kahn](../../README.md#jejak-kahn). Data apa yang memungkinkanmu mengetahui kapan suatu vertex siap tanpa memindai ulang semua edge?
2. Perhatikan [contoh min-heap](../../README.md#01--kahn). Kandidat yang baru siap bisa lebih kecil daripada kandidat yang sudah menunggu.
3. Saat kandidat habis, bagaimana panjang hasil membedakan graf yang sudah selesai dari graf dengan siklus di komponen lain?

## Mengerjakan dan menguji

Isi hanya [`jawaban.go`](jawaban.go): ganti `panic("belum dikerjakan")` dan jelaskan kompleksitas waktu dan ruang dalam komentar. Jalankan dari root proyek:

```sh
go run ./level-3/unit-04-topological-sort/latihan/01-urutan-topologis
go test ./level-3/unit-04-topological-sort/latihan/01-urutan-topologis -v
```

Setelah jawaban benar, demo mencetak `[0 1 2 3] true`. Sebelum diisi, demo sengaja panic dan tes sengaja FAIL dengan `jawaban panic: belum dikerjakan`. Tes memeriksa perilaku, bukan membuktikan kompleksitas.
