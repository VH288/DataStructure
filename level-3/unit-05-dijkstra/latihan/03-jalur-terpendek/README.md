# Latihan 03 — Jalur terpendek

Tingkat: **Sulit**

[Kembali ke materi Dijkstra](../../README.md) · [Peta belajar](../../../../README.md)

## Soal

Temukan jalur berbiaya minimum dari `source` ke `target` pada graf berarah berbobot nonnegatif. Kembalikan urutan vertex beserta total biayanya.

```go
func ShortestPath(n int, edges [][3]int, source, target int) ([]int, int)
```

- Vertex bernomor `0` sampai `n-1`, dengan `0 <= n <= 1.000`. Setiap edge `[from, to, weight]` hanya bisa dilalui dari `from` ke `to`.
- Ada paling banyak 10.000 edge; endpoint setiap edge valid dan bobotnya `0..1.000`. Edge paralel dan self-loop diperbolehkan. Jangan ubah `edges`.
- Jika kedua endpoint valid dan target terjangkau, kembalikan jalur dari source hingga target dan biaya minimumnya. Bila ada beberapa jalur optimum, salah satu boleh dikembalikan.
- Jalur menyebut vertex, bukan ID edge. Jika ada beberapa edge dari `u` ke `v`, biaya langkah `u → v` dihitung dengan bobot terkecil di antara edge searah itu.
- Jika source atau target tidak valid, termasuk saat `n == 0`, atau target tidak terjangkau, kembalikan `(nil, -1)`; slice kosong juga diterima sebagai isi jalur kosong.
- Jika source dan target sama dan valid, kembalikan `([]int{source}, 0)`.

| Input | Salah satu hasil |
| --- | --- |
| `n=4`, `edges=[[0,1,4],[0,2,1],[2,1,2],[1,3,1],[2,3,5]]`, `source=0`, `target=3` | `([0,2,1,3], 4)` |
| `n=4`, `edges=[[0,1,2],[1,3,3],[0,2,2],[2,3,3]]`, `source=0`, `target=3` | `([0,1,3], 5)` atau `([0,2,3], 5)` |
| `n=3`, `edges=[[0,1,2]]`, `source=0`, `target=2` | `(nil, -1)` |
| `n=2`, `edges=[[0,1,0]]`, `source=1`, `target=1` | `([1], 0)` |

**Target kompleksitas:** `O((V+E) log(V+E) + L)` waktu dan `O(V+E+L)` ruang, dengan `V` jumlah vertex, `E` jumlah edge, dan `L` panjang jalur keluaran. Ini menggunakan heap dengan entri duplikat lazy.

## Petunjuk

1. Ikuti [relaksasi dan entri kedaluwarsa](../../README.md#relaksasi-dan-entri-kedaluwarsa) dan [jejak dari sumber 0](../../README.md#jejak-dari-sumber-0). Bagaimana mengenali jarak yang sudah tidak terbaru? Jangan menjumlahkan sentinel jarak tak terhingga.
2. Simpan asal setiap perbaikan jarak. Baca [parent hanya saat jarak membaik](../../README.md#parent-hanya-saat-jarak-membaik): apa yang dapat terjadi jika parent ditimpa saat jarak seri pada siklus berbobot nol?
3. Kapan jarak target sudah final, bukan sekadar ditemukan? Pada saat itu, telusuri parent dari target. Apa yang perlu dilakukan agar hasil terbaca dari source? Jangan mulai rekonstruksi jika target tak terjangkau.

## Mengerjakan dan menguji

Isi hanya [`jawaban.go`](jawaban.go): ganti `panic("belum dikerjakan")` dan jelaskan kompleksitas waktu dan ruang dalam komentar. Jalankan dari root proyek:

```sh
go run ./level-3/unit-05-dijkstra/latihan/03-jalur-terpendek
go test ./level-3/unit-05-dijkstra/latihan/03-jalur-terpendek -v
```

Setelah jawaban benar, demo mencetak `[0 2 1 3] 4`. Sebelum diisi, demo sengaja panic dan tes sengaja FAIL dengan `jawaban panic: belum dikerjakan`. Tes memeriksa perilaku, bukan membuktikan kompleksitas.
