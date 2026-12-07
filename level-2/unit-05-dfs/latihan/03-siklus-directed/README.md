# Latihan 03 — Siklus berarah

Tingkat: **Sulit**

[Kembali ke materi DFS](../../README.md) · [Peta belajar](../../../../README.md)

## Soal

Tentukan apakah sebuah graph berarah memiliki siklus di bagian mana pun. Siklus kembali ke vertex asal dengan mengikuti setidaknya satu edge sesuai arahnya. Dua cabang yang hanya bertemu di satu tujuan tidak otomatis membentuk siklus.

```go
func HasDirectedCycle(adj [][]int) bool
```

- `adj` adalah adjacency list berarah dengan paling banyak 10.000 vertex, berlabel `0..len(adj)-1`. Setiap entri tetangga adalah indeks valid; baris kosong berarti tidak ada edge keluar.
- Kembalikan `true` jika ada siklus, termasuk self-loop dan siklus yang tidak bisa dicapai dari vertex `0`. Edge duplikat dengan arah sama tidak dengan sendirinya menjadi siklus.
- Kembalikan `false` untuk graph tanpa siklus, termasuk graph kosong.
- Gunakan DFS dengan tiga warna atau penanda stack aktif yang terpisah dari `visited`. Jangan ubah `adj`.

**Contoh:** `[[1],[2],[0]] → true` karena ada jalur `0→1→2→0`. Diamond `[[1,2],[3],[3],[]] → false`; dari `3` tidak ada edge kembali.

**Target kompleksitas:** `O(V + E)` waktu dan `O(V)` ruang, dengan `V` jumlah vertex dan `E` jumlah entri tetangga.

## Petunjuk

1. Tandai apakah sebuah vertex belum ditemukan, masih aktif, atau sudah selesai. Kapan vertex benar-benar selesai menurut [contoh stack frame](../../README.md#02--dfs-iteratif)?
2. Bandingkan edge `2→3` pada diamond dengan edge `2→0` pada siklus di [jejak status aktif](../../README.md#frame-preorder-dan-status-aktif). Status mana yang menyatakan bahwa edge itu menutup jalur aktif?
3. Jika penelusuran dari `0` selesai tanpa siklus, pikirkan vertex mana lagi yang perlu menjadi sumber dan mana yang tidak perlu dipindai ulang.

## Mengerjakan dan menguji

Isi hanya [`jawaban.go`](jawaban.go): ganti `panic("belum dikerjakan")` dan tulis analisis waktu serta ruang. Jalankan dari root proyek:

```sh
go run ./level-2/unit-05-dfs/latihan/03-siklus-directed
go test ./level-2/unit-05-dfs/latihan/03-siklus-directed -v
```

Setelah jawaban benar, demo mencetak `true`. Sebelum diisi, demo sengaja panic dan tes sengaja FAIL dengan `jawaban panic: belum dikerjakan`. Tes memeriksa perilaku, bukan membuktikan kompleksitas.
