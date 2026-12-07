# Latihan 02 — Waktu jaringan

Tingkat: **Menengah**

[Kembali ke materi Dijkstra](../../README.md) · [Peta belajar](../../../../README.md)

## Soal

Sebuah sinyal dikirim dari satu vertex. Cari waktu paling awal ketika sinyal telah tiba di seluruh vertex.

```go
func NetworkDelay(n int, edges [][3]int, source int) int
```

- Vertex bernomor `0..n-1`, dengan `0 <= n <= 1.000`. Ada paling banyak 10.000 edge; setiap `[from,to,weight]` berarti perjalanan satu arah dari `from` ke `to` yang memakan waktu `weight`.
- Endpoint selalu valid dan bobot berada pada `0..1.000`. Edge paralel dan self-loop diperbolehkan; slice edge nil dianggap kosong. Bobot negatif di luar kontrak.
- Kembalikan nilai maksimum dari jarak terpendek final sumber ke setiap vertex. Jika ada vertex tak terjangkau, sumber invalid, atau `n = 0`, kembalikan `-1`. Nilai `-1` bukan waktu kedatangan yang valid.
- Untuk satu vertex dengan sumber valid, hasilnya `0`. Jangan mengubah `edges`.

| `n` | `edges` | `source` | Hasil |
| --- | --- | --- | --- |
| 3 | `[(0,1,1),(1,2,2)]` | 0 | `3` |
| 3 | `[(0,1,0),(1,2,0)]` | 0 | `0` |
| 2 | `[(1,0,1)]` | 0 | `-1` |
| 1 | `[]` | 0 | `0` |

**Target kompleksitas:** `O((V+E) log(V+E))` waktu dan `O(V+E)` ruang menggunakan heap dengan entri duplikat lazy; `V` adalah jumlah vertex dan `E` jumlah edge. Graf kosong ditangani dalam waktu konstan. Fungsi harus mandiri, bukan mengimpor jawaban latihan lain.

## Petunjuk

1. Tinjau [relaksasi dan entri kedaluwarsa](../../README.md#relaksasi-dan-entri-kedaluwarsa): bagaimana memperoleh jarak terbaik meski kandidat lama masih berada di heap?
2. Ikuti [dari jarak ke waktu jaringan](../../README.md#dari-jarak-ke-waktu-jaringan). Waktu akhir ditentukan oleh jarak terpendek terbesar, bukan edge terakhir yang diproses.
3. Bedakan jarak nol dan vertex tak terjangkau. Jangan menjumlahkan bobot dengan sentinel tak hingga.

## Mengerjakan dan menguji

Isi hanya [`jawaban.go`](jawaban.go): ganti `panic("belum dikerjakan")` dan jelaskan kompleksitas waktu dan ruang dalam komentar. Jalankan dari root proyek:

```sh
go run ./level-3/unit-05-dijkstra/latihan/02-network-delay
go test ./level-3/unit-05-dijkstra/latihan/02-network-delay -v
```

Setelah jawaban benar, demo mencetak `3`. Sebelum diisi, demo sengaja panic dan tes sengaja FAIL dengan `jawaban panic: belum dikerjakan`. Tes memeriksa perilaku, bukan membuktikan kompleksitas.
