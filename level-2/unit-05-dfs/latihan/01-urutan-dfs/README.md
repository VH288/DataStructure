# Latihan 01 — Urutan DFS

Tingkat: **Mudah**

[Kembali ke materi DFS](../../README.md) · [Peta belajar](../../../../README.md)

## Soal

Buat daftar kunjungan dari sebuah sumber. Tuntaskan satu cabang sebelum kembali untuk memeriksa tetangga berikutnya.

```go
func DFSOrder(adj [][]int, start int) []int
```

- `adj` adalah adjacency list berarah dengan paling banyak 10.000 vertex, berlabel `0..len(adj)-1`. Setiap entri tetangga adalah indeks valid; baris kosong berarti tidak ada edge keluar.
- Catat vertex saat pertama masuk (**preorder**) dan periksa tetangganya dalam urutan yang diberikan. Jangan mengurutkan `adj`. Hanya keluarkan vertex yang bisa dicapai dari `start`, masing-masing tepat sekali, termasuk jika ada siklus, self-loop, atau edge duplikat.
- Jika `adj` kosong atau `start` di luar rentang, kembalikan hasil kosong; nil dan slice kosong setara. Sumber terisolasi yang valid tetap muncul sendiri.
- Jangan ubah `adj`.

**Contoh:** `adj = [[1,2],[3],[],[]], start = 0 → [0,1,3,2]`. Untuk `[[1,2,3],[3],[],[]]` dari `0`, hasilnya tetap `[0,1,3,2]`.

**Target kompleksitas:** `O(V + E)` waktu dan `O(V)` ruang termasuk hasil, dengan `V` jumlah vertex dan `E` jumlah entri tetangga.

## Petunjuk

1. Periksa batas indeks sumber sebelum mengakses `adj`.
2. Pikirkan kapan mencatat dan menandai vertex agar edge yang kembali ke sana tidak membuat kunjungan kedua.
3. Cocokkan urutanmu dengan [jejak preorder](../../README.md#frame-preorder-dan-status-aktif). Jika memakai stack eksplisit, perhatikan informasi yang harus tersimpan saat berhenti di tengah daftar tetangga.

## Mengerjakan dan menguji

Isi hanya [`jawaban.go`](jawaban.go): ganti `panic("belum dikerjakan")` dan tulis analisis waktu serta ruang. Jalankan dari root proyek:

```sh
go run ./level-2/unit-05-dfs/latihan/01-urutan-dfs
go test ./level-2/unit-05-dfs/latihan/01-urutan-dfs -v
```

Setelah jawaban benar, demo mencetak `[0 1 3 2]`. Sebelum diisi, demo sengaja panic dan tes sengaja FAIL dengan `jawaban panic: belum dikerjakan`. Tes memeriksa perilaku, bukan membuktikan kompleksitas.
