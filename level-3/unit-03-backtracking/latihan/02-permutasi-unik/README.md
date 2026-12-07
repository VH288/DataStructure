# Latihan 02 — Permutasi unik

Tingkat: **Menengah**

[Kembali ke materi Backtracking](../../README.md) · [Peta belajar](../../../../README.md)

## Soal

Susun semua urutan berbeda yang memakai setiap elemen input tepat sekali. Nilai yang sama tidak boleh menghasilkan permutasi duplikat.

```go
func PermuteUnique(nums []int) [][]int
```

- Input berisi paling banyak 8 bilangan bulat dari −1.000 sampai 1.000; nil diperlakukan sebagai kosong. Input di luar batas bukan bagian kontrak.
- Kembalikan semua permutasi unik dalam urutan leksikografis menaik: bandingkan elemen pertama yang berbeda.
- Input kosong menghasilkan satu permutasi kosong: `[[]]`. Slice nil dan kosong dianggap setara, termasuk pada tiap permutasi.
- Jangan ubah `nums`. Setiap permutasi dalam hasil harus tetap memiliki isi yang benar setelah pencarian selesai.

| `nums` | Hasil |
| --- | --- |
| `[1,1,2]` | `[[1,1,2],[1,2,1],[2,1,1]]` |
| `[]` | `[[]]` |
| `[2,2]` | `[[2,2]]` |
| `[1,-1,1]` | `[[-1,1,1],[1,-1,1],[1,1,-1]]` |

**Target kompleksitas:** `O(n·n!)` waktu sebagai batas atas termasuk output dan `O(n)` ruang tambahan di luar output, dengan `n` jumlah elemen.

## Petunjuk

1. Pelajari [pohon pilihan](../../README.md#pohon-pilihan) dan [pruning duplikat per kedalaman](../../README.md#pruning-ratu-dan-duplikat-per-kedalaman).
2. Salin input sebelum mengurutkannya. Bagaimana penelusuran kandidat dalam urutan naik memengaruhi urutan hasil?
3. Tandai kemunculan yang sudah dipakai di jalur aktif. Kapan dua nilai sama merupakan pilihan duplikat pada kedalaman yang sama, dan kapan keduanya boleh dipakai di posisi berbeda?
4. Saat jalur lengkap, simpan salinannya; batalkan pilihan ketika kembali agar cabang berikutnya tidak mengubah hasil sebelumnya.

## Mengerjakan dan menguji

Isi hanya [`jawaban.go`](jawaban.go): ganti `panic("belum dikerjakan")` dan jelaskan kompleksitas waktu dan ruang dalam komentar. Jalankan dari root proyek:

```sh
go run ./level-3/unit-03-backtracking/latihan/02-permutasi-unik
go test ./level-3/unit-03-backtracking/latihan/02-permutasi-unik -v
```

Setelah jawaban benar, demo mencetak `[[1 1 2] [1 2 1] [2 1 1]]`. Sebelum diisi, demo sengaja panic dan tes sengaja FAIL dengan `jawaban panic: belum dikerjakan`. Tes memeriksa perilaku, bukan membuktikan kompleksitas.
