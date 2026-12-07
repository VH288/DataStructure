# Latihan 01 — Urutan BFS

Tingkat: **Mudah**

[Kembali ke materi BFS](../../README.md) · [Peta belajar](../../../../README.md)

## Soal

Sebuah graph menyimpan daftar tetangga setiap vertex. Buat daftar kunjungan yang menuntaskan satu lapisan sebelum beralih ke lapisan berikutnya.

```go
func BFSOrder(adj [][]int, start int) []int
```

- Graph tak berbobot dengan paling banyak 10.000 vertex, berlabel `0..len(adj)-1`. Setiap entri tetangga adalah indeks valid; baris kosong berarti tidak ada edge keluar.
- Mulai dari `start` dan hanya keluarkan vertex yang dapat dicapai. Ikuti arah edge dan pertahankan urutan tetangga dari input, tanpa mengurutkannya.
- Setiap vertex muncul sekali meski ada cycle, self-loop, atau edge duplikat. Jika graph kosong atau indeks sumber tidak valid, hasilnya kosong; nil dan slice kosong setara.
- Jangan ubah `adj`.

**Contoh:** `adj = [[1,2],[0,3],[0],[1]], start = 0 → [0,1,2,3]`. Jika `adj = [[2,1],[],[]]` dan `start = 0`, hasilnya `[0,2,1]`.

**Target kompleksitas:** `O(V + E)` waktu dan `O(V)` ruang termasuk hasil; `V` adalah jumlah vertex dan `E` jumlah edge (entri balik pada graph tak berarah hanya menambah faktor konstan).

## Petunjuk

1. Pastikan indeks sumber valid sebelum mengakses slice.
2. Pakai queue FIFO dan pikirkan kapan vertex yang baru ditemukan harus ditandai supaya edge duplikat tidak menggandakan hasil.
3. Cocokkan urutan yang didapat dengan [jejak antrean](../../README.md#antrean-pada-empat-vertex).

## Mengerjakan dan menguji

Isi hanya [`jawaban.go`](jawaban.go): ganti `panic("belum dikerjakan")` dan tulis analisis waktu serta ruang. Jalankan dari root proyek:

```sh
go run ./level-2/unit-04-bfs/latihan/01-urutan-bfs
go test ./level-2/unit-04-bfs/latihan/01-urutan-bfs -v
```

Setelah jawaban benar, demo mencetak `[0 1 2 3]`. Sebelum diisi, demo sengaja panic dan tes sengaja FAIL dengan `jawaban panic: belum dikerjakan`. Tes memeriksa perilaku, bukan membuktikan kompleksitas.
