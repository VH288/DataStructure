# Latihan 02 — Keterjangkauan

Tingkat: **Menengah**

[Kembali ke materi DFS](../../README.md) · [Peta belajar](../../../../README.md)

## Soal

Dalam graph berarah, mengetahui bahwa satu vertex dapat mencapai vertex lain tidak berarti arah sebaliknya juga mungkin. Tentukan apakah target bisa dicapai dari sumber dengan DFS; tidak perlu mengembalikan jalur atau jarak.

```go
func HasPath(adj [][]int, start, target int) bool
```

- `adj` adalah adjacency list berarah dengan paling banyak 10.000 vertex, berlabel `0..len(adj)-1`. Setiap entri tetangga adalah indeks valid; baris kosong berarti tidak ada edge keluar.
- Kembalikan `true` jika ada jalur dari `start` ke `target` dengan mengikuti edge keluar. Jika keduanya adalah vertex valid yang sama, jalur dengan nol edge cukup, termasuk untuk vertex terisolasi.
- Kembalikan `false` jika target tidak terjangkau, graph kosong, atau salah satu indeks di luar rentang. Graph boleh memuat siklus, self-loop, dan edge duplikat.
- Jangan ubah `adj`.

**Contoh:** pada `adj = [[1,2],[3],[],[]]`, `start = 0, target = 3 → true`, sedangkan `start = 2, target = 3 → false`.

**Target kompleksitas:** `O(V + E)` waktu worst-case dan `O(V)` ruang, dengan `V` jumlah vertex dan `E` jumlah entri tetangga.

## Petunjuk

1. Periksa kedua indeks sebelum memutuskan bahwa `start == target` berhasil.
2. Gunakan penanda permanen seperti di [teori DFS](../../README.md#masuk-turun-dan-kembali) agar siklus tidak mengulang penelusuran.
3. Kamu tidak perlu menyimpan preorder. Pikirkan cara hasil dari cabang yang menemukan target diteruskan ke pemanggil, dan apa yang terjadi bila cabang pertama tidak menemukannya.

## Mengerjakan dan menguji

Isi hanya [`jawaban.go`](jawaban.go): ganti `panic("belum dikerjakan")` dan tulis analisis waktu serta ruang. Jalankan dari root proyek:

```sh
go run ./level-2/unit-05-dfs/latihan/02-keterjangkauan
go test ./level-2/unit-05-dfs/latihan/02-keterjangkauan -v
```

Setelah jawaban benar, demo mencetak `true`. Sebelum diisi, demo sengaja panic dan tes sengaja FAIL dengan `jawaban panic: belum dikerjakan`. Tes memeriksa perilaku, bukan membuktikan kompleksitas.
