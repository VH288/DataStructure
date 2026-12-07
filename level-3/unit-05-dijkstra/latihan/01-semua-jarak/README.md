# Latihan 01 — Semua jarak terpendek

Tingkat: **Mudah**

[Kembali ke materi Dijkstra](../../README.md) · [Peta belajar](../../../../README.md)

## Soal

Cari jarak terpendek dari satu sumber ke setiap vertex pada graf berbobot berarah.

```go
func ShortestDistances(n int, edges [][3]int, source int) []int
```

- Vertex bernomor `0..n-1`, dengan `0 <= n <= 1.000`. Ada paling banyak 10.000 edge; setiap `[from,to,weight]` hanya mengarah dari `from` ke `to`.
- Endpoint selalu valid dan bobot berada pada `0..1.000`. Edge paralel dan self-loop diperbolehkan; slice edge nil dianggap kosong. Bobot negatif di luar kontrak.
- Hasil berisi jarak minimum untuk setiap vertex sesuai nomor indeksnya. Vertex yang tidak terjangkau bernilai `-1`. Sumber valid memiliki jarak `0` ke dirinya sendiri.
- Jika sumber di luar `0..n-1`, hasil panjangnya `n` dan semua nilainya `-1`. Jika `n = 0`, hasil kosong; nil dan slice kosong setara.
- Jangan mengubah `edges`.

| `n` | `edges` | `source` | Hasil |
| --- | --- | --- | --- |
| 4 | `[(0,1,4),(0,2,1),(2,1,2),(1,3,1),(2,3,5)]` | 0 | `[0,3,1,4]` |
| 3 | `[(0,1,0)]` | 0 | `[0,0,-1]` |
| 2 | `[(1,0,2)]` | 0 | `[0,-1]` |

**Target kompleksitas:** `O((V+E) log(V+E))` waktu dan `O(V+E)` ruang menggunakan heap dengan entri duplikat lazy; `V` adalah jumlah vertex dan `E` jumlah edge. Graf kosong ditangani dalam waktu konstan.

## Petunjuk

1. Ikuti [jejak dari sumber 0](../../README.md#jejak-dari-sumber-0): bagaimana setiap edge dapat memperbaiki jarak?
2. Baca [relaksasi dan entri kedaluwarsa](../../README.md#relaksasi-dan-entri-kedaluwarsa). Simpan kandidat jarak terkecil di min-heap dan abaikan kandidat lama yang sudah tidak sesuai jarak terbaik.
3. Bedakan vertex yang belum terjangkau dari jarak nol. Jangan menjumlahkan bobot dengan sentinel tak hingga.

## Mengerjakan dan menguji

Isi hanya [`jawaban.go`](jawaban.go): ganti `panic("belum dikerjakan")` dan jelaskan kompleksitas waktu dan ruang dalam komentar. Jalankan dari root proyek:

```sh
go run ./level-3/unit-05-dijkstra/latihan/01-semua-jarak
go test ./level-3/unit-05-dijkstra/latihan/01-semua-jarak -v
```

Setelah jawaban benar, demo mencetak `[0 3 1 4]`. Sebelum diisi, demo sengaja panic dan tes sengaja FAIL dengan `jawaban panic: belum dikerjakan`. Tes memeriksa perilaku, bukan membuktikan kompleksitas.
