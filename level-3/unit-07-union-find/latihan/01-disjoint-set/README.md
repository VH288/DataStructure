# Latihan 01 — Disjoint set

Tingkat: **Mudah**

[Kembali ke materi Union Find](../../README.md) · [Peta belajar](../../../../README.md)

## Soal

Buat struktur disjoint set untuk melacak kelompok elemen yang saling terhubung. Awalnya setiap elemen berada dalam himpunan tersendiri.

```go
type DisjointSet struct {
    parent     []int
    size       []int
    components int
}

func NewDisjointSet(n int) *DisjointSet
func (d *DisjointSet) Find(x int) int
func (d *DisjointSet) Union(a, b int) bool
func (d *DisjointSet) Connected(a, b int) bool
func (d *DisjointSet) Components() int
```

- `n >= 0`, paling banyak 10.000; elemen bernomor `0` sampai `n-1`. Semua indeks yang diberikan valid. Untuk `n == 0`, jangan panggil operasi yang membutuhkan indeks.
- `NewDisjointSet` membuat state baru dengan `n` komponen; setiap instance independen.
- `Find` mengembalikan representative suatu himpunan: elemen satu himpunan mempunyai representative sama, sedangkan elemen dari himpunan berbeda mempunyai representative berbeda. ID representative tertentu tidak dijanjikan dan dapat berubah setelah penggabungan.
- `Union` menggabungkan himpunan dua elemen dan mengembalikan `true` hanya jika sebelumnya berbeda. Union berulang atau dengan elemen itu sendiri mengembalikan `false` dan tidak mengurangi jumlah komponen.
- `Connected` memeriksa apakah dua elemen berada dalam himpunan yang sama; `Components` mengembalikan jumlah himpunan saat ini.

Contoh urutan pada `NewDisjointSet(5)`:

| Operasi | Hasil |
| --- | --- |
| `Union(0, 1)` | `true` |
| `Union(1, 2)` | `true` |
| `Connected(0, 2)` | `true` |
| `Connected(0, 4)` | `false` |
| `Components()` | `3` |

**Target kompleksitas:** constructor `O(n)` waktu dan ruang; `Find`, `Union`, dan `Connected` amortized `O(alpha(n))` waktu; `Components` `O(1)` waktu. Struktur memakai `O(n)` ruang. Batas amortized bukan jaminan `O(1)` worst-case setiap operasi.

## Petunjuk

1. Baca [materi Union Find](../../README.md) tentang representative, path compression, dan union by size. Bagaimana keadaan awal setiap elemen?
2. Ikuti parent sampai representative, lalu pertimbangkan bagaimana mempersingkat jalur pencarian berikutnya.
3. Bandingkan representative sebelum menggabungkan; bagaimana ukuran dan jumlah komponen berubah jika keduanya berbeda?

## Mengerjakan dan menguji

Isi hanya [`jawaban.go`](jawaban.go): ganti setiap `panic("belum dikerjakan")` dan jelaskan kompleksitas waktu serta ruang di komentar. Jalankan dari root proyek:

```sh
go run ./level-3/unit-07-union-find/latihan/01-disjoint-set
go test ./level-3/unit-07-union-find/latihan/01-disjoint-set -v
```

Setelah jawaban benar, demo mencetak `true`, `true`, `true`, `false`, dan `3` pada lima baris. Sebelum diisi, demo sengaja panic dan tes sengaja FAIL dengan `jawaban panic: belum dikerjakan`. Tes memeriksa perilaku, bukan membuktikan kompleksitas.
