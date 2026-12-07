# Latihan 02 — Jadwal kuliah

Tingkat: **Menengah**

[Kembali ke materi Topological Sort](../../README.md) · [Peta belajar](../../../../README.md)

## Soal

Sebuah mata kuliah hanya boleh diambil setelah semua prasyaratnya selesai. Tentukan apakah semua mata kuliah dapat dituntaskan. Kamu tidak perlu mengembalikan jadwalnya.

```go
func CanFinish(numCourses int, prerequisites [][2]int) bool
```

- Ada `0..10.000` mata kuliah bernomor `0..numCourses-1` dan paling banyak 10.000 pasangan. Nomor pada setiap pasangan harus valid. Pasangan `[course, prerequisite]` menyatakan edge `prerequisite → course`.
- Kembalikan `true` jika semua mata kuliah bisa dijadwalkan, termasuk ketika tidak ada mata kuliah. Siklus pada komponen mana pun, termasuk sebuah mata kuliah yang mensyaratkan dirinya sendiri, menghasilkan `false`.
- Pasangan duplikat tidak mengubah apakah jadwal mungkin. Slice nil dianggap kosong. Jangan ubah `prerequisites`.

| `numCourses` | `prerequisites` | Hasil |
| --- | --- | --- |
| 2 | `[(1,0)]` | `true` |
| 2 | `[(1,0),(0,1)]` | `false` |
| 0 | `[]` | `true` |
| 4 | `[(1,0),(2,3),(3,2)]` | `false` |
| 2 | `[(1,0),(1,0)]` | `true` |

**Target kompleksitas:** `O(V+E)` waktu dan ruang, dengan `V` jumlah mata kuliah dan `E` jumlah pasangan input.

## Petunjuk

1. Gambarkan panah dari mata kuliah yang harus selesai dahulu ke mata kuliah berikutnya. Lihat [DAG dan urutan sah](../../README.md#dag-dan-urutan-sah).
2. Tidak ada aturan pemilihan nomor terkecil. Untuk [Kahn](../../README.md#kahn-dan-himpunan-vertex-siap), antrean biasa cukup. Jika memilih [DFS](../../README.md#dfs-dan-postorder-terbalik), bedakan vertex aktif dan vertex yang sudah selesai.
3. Pada contoh dua komponen, berhasil menjadwalkan `0` dan `1` belum membuktikan semua mata kuliah dapat dituntaskan. Bagaimana memastikan komponen `2` dan `3` ikut diperiksa?

## Mengerjakan dan menguji

Isi hanya [`jawaban.go`](jawaban.go): ganti `panic("belum dikerjakan")` dan jelaskan kompleksitas waktu dan ruang dalam komentar. Jalankan dari root proyek:

```sh
go run ./level-3/unit-04-topological-sort/latihan/02-jadwal-kuliah
go test ./level-3/unit-04-topological-sort/latihan/02-jadwal-kuliah -v
```

Setelah jawaban benar, demo mencetak `true`. Sebelum diisi, demo sengaja panic dan tes sengaja FAIL dengan `jawaban panic: belum dikerjakan`. Tes memeriksa perilaku, bukan membuktikan kompleksitas.
