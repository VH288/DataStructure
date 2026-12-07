# 02 — Binary Search

**Tingkat: Menengah.**

Cari posisi pertama suatu nilai dalam daftar yang sudah terurut menaik dengan binary search.

```go
func BinarySearch(nums []int, target int) int
```

## Kontrak

- `nums` terurut menaik dan boleh kosong, mengandung bilangan negatif, atau mengandung duplikat. Input yang tidak terurut bukan bagian soal.
- Kembalikan indeks kemunculan pertama `target`, atau `-1` jika tidak ada, termasuk ketika `nums` kosong.
- Jangan mengubah isi `nums`.

## Contoh

| `nums` | `target` | Hasil |
| --- | --- | --- |
| `[1,2,2,4]` | `2` | `1` |
| `[1,2,2,4]` | `1` | `0` |
| `[1,2,2,4]` | `4` | `3` |
| `[1,2,2,4]` | `3` | `-1` |
| `[]` | `2` | `-1` |

Demo memakai baris pertama dan mencetak `1` setelah jawaban benar.

## Sasaran dan petunjuk

Target: `O(log n)` waktu dan `O(1)` ruang tambahan, dengan `n` panjang input.

1. Ikuti jejak [batas kiri dan merge](../../README.md#batas-kiri-dan-merge), khususnya pencarian kemunculan pertama.
2. Tentukan rentang yang masih mungkin mengandung target dan bagaimana memperkecilnya setiap langkah.
3. Jika nilai tengah cocok, pertimbangkan apakah masih ada kecocokan di sebelah kirinya. Periksa juga kondisi saat target tidak ditemukan.

Ubah hanya `jawaban.go`, termasuk penjelasan kompleksitas pada komentar waktu dan ruang. Tes memeriksa perilaku, bukan membuktikan Big O. Jalankan dari [root proyek](../../../../README.md):

```sh
go run ./level-1/unit-08-sorting-searching/latihan/02-binary-search
go test ./level-1/unit-08-sorting-searching/latihan/02-binary-search -v
```

Sebelum jawaban diisi, demo sengaja panic dan tes sengaja FAIL dengan `jawaban panic: belum dikerjakan`. Kembali ke [materi unit](../../README.md).
