# Latihan 01 — Subset

Tingkat: **Mudah**

[Kembali ke materi Backtracking](../../README.md) · [Peta belajar](../../../../README.md)

## Soal

Temukan semua subset dari kumpulan bilangan yang nilainya unik, termasuk subset kosong.

```go
func Subsets(nums []int) [][]int
```

- `nums` berisi paling banyak 12 bilangan bulat unik, masing-masing dari −1.000 sampai 1.000. Nilai di luar batas bukan bagian kontrak.
- Kembalikan setiap subset tepat satu kali. Elemen di dalam subset mengikuti urutan indeksnya pada input.
- Urutan hasil adalah DFS: simpan subset saat ini, lalu coba setiap indeks berikutnya secara menaik sesuai urutan input. Jangan mengurutkan input.
- Slice nil atau kosong menghasilkan satu subset kosong: `[[]]`. Nil dan slice kosong setara saat membandingkan isi.
- Jangan ubah `nums`.

| `nums` | Hasil |
| --- | --- |
| `[1,2]` | `[[],[1],[1,2],[2]]` |
| `[]` | `[[]]` |
| `[7]` | `[[],[7]]` |
| `[3,1,2]` | `[[],[3],[3,1],[3,1,2],[3,2],[1],[1,2],[2]]` |

**Target kompleksitas:** `O(n·2^n)` waktu termasuk output dan `O(n)` ruang stack di luar output, dengan `n = len(nums)`.

## Petunjuk

1. Pelajari [pohon pilihan](../../README.md#pohon-pilihan). Apa yang mewakili sebuah simpul pada pohon subset?
2. Setelah memilih sebuah indeks, dari indeks mana pilihan berikutnya harus dimulai agar urutan input terjaga dan subset tidak berulang?
3. Pertimbangkan kapan subset disimpan dan mengapa state yang disimpan perlu disalin sebelum pilihan berikutnya mengubahnya.

## Mengerjakan dan menguji

Isi hanya [`jawaban.go`](jawaban.go): ganti `panic("belum dikerjakan")` dan jelaskan kompleksitas waktu dan ruang dalam komentar. Jalankan dari root proyek:

```sh
go run ./level-3/unit-03-backtracking/latihan/01-subset
go test ./level-3/unit-03-backtracking/latihan/01-subset -v
```

Setelah jawaban benar, demo mencetak `[[] [1] [1 2] [2]]`. Sebelum diisi, demo sengaja panic dan tes sengaja FAIL dengan `jawaban panic: belum dikerjakan`. Tes memeriksa perilaku, bukan membuktikan kompleksitas.
