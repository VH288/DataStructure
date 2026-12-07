# Latihan 02 — Jarak terpendek

Tingkat: **Menengah**

[Kembali ke materi BFS](../../README.md) · [Peta belajar](../../../../README.md)

## Soal

Cari jumlah edge minimum yang harus dilalui dari sumber ke target. Cukup kembalikan jaraknya, bukan urutan vertex pada jalur.

```go
func ShortestDistance(adj [][]int, start, target int) int
```

- Graph tak berbobot dengan paling banyak 10.000 vertex, berlabel `0..len(adj)-1`. Semua entri tetangga adalah indeks valid; edge hanya bisa dilalui menurut arah yang tercantum.
- Untuk sumber dan target valid yang sama, hasilnya `0`. Graph kosong, salah satu indeks di luar rentang, atau target tidak terjangkau menghasilkan `-1`.
- Jangan ubah `adj`.

**Contoh:** `adj = [[1,2],[0,3],[0],[1]], start = 0, target = 3 → 2`. Pada `adj = [[1],[]]`, jarak `0 → 1` adalah `1`, tetapi `1 → 0` menghasilkan `-1`.

**Target kompleksitas:** `O(V + E)` waktu dan `O(V)` ruang tambahan, dengan `V` jumlah vertex dan `E` jumlah edge.

## Petunjuk

1. Periksa kedua indeks sebelum menyimpulkan jaraknya nol.
2. Pilih penanda belum ditemukan yang tidak bertabrakan dengan jarak valid. Lihat [contoh jarak](../../README.md#02--jarak-tak-berbobot).
3. Pikirkan kapan jarak target sudah pasti sehingga antrean boleh berhenti diproses.

## Mengerjakan dan menguji

Isi hanya [`jawaban.go`](jawaban.go): ganti `panic("belum dikerjakan")` dan tulis analisis waktu serta ruang. Jalankan dari root proyek:

```sh
go run ./level-2/unit-04-bfs/latihan/02-jarak-terpendek
go test ./level-2/unit-04-bfs/latihan/02-jarak-terpendek -v
```

Setelah jawaban benar, demo mencetak `2`. Sebelum diisi, demo sengaja panic dan tes sengaja FAIL dengan `jawaban panic: belum dikerjakan`. Tes memeriksa perilaku, bukan membuktikan kompleksitas.
