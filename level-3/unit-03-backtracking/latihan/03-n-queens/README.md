# Latihan 03 — N-Queens

Tingkat: **Sulit**

[Kembali ke materi Backtracking](../../README.md) · [Peta belajar](../../../../README.md)

## Soal

Temukan semua cara menempatkan `n` ratu pada papan `n × n` agar tidak ada dua ratu yang saling menyerang. Ratu menyerang pada baris, kolom, dan kedua arah diagonal yang sama.

```go
func SolveNQueens(n int) [][]string
```

- `n` berada dalam rentang `0..8`; input di luar rentang bukan bagian kontrak.
- Setiap papan terdiri dari `n` string, masing-masing sepanjang `n`, dengan `Q` untuk ratu dan `.` untuk sel kosong. Setiap baris memiliki tepat satu ratu.
- Urutkan solusi sesuai DFS: isi baris dari `0` ke atas dan coba kolom dari kecil ke besar pada setiap baris.
- Untuk `n = 0`, hasilnya satu papan kosong, bukan tanpa solusi. Jika tidak ada solusi, kembalikan slice kosong atau nil.

| `n` | Hasil |
| --- | --- |
| `4` | `[[".Q..", "...Q", "Q...", "..Q."], ["..Q.", "Q...", "...Q", ".Q.."]]` |
| `1` | `[["Q"]]` |
| `2` | `[]` |
| `3` | `[]` |
| `0` | `[[]]` |

**Target kompleksitas:** batas atas `O(n! · n²)` waktu termasuk serialisasi hasil dan `O(n)` ruang state pencarian di luar output. Simpan posisi ratu selama pencarian; serialisasi papan saat solusi ditemukan, bukan menyalin seluruh papan pada setiap cabang.

## Petunjuk

1. Gambarkan [pohon pilihan](../../README.md#pohon-pilihan): apa pilihan pada satu baris, dan kapan satu papan selesai?
2. Gunakan [jejak pruning ratu](../../README.md#pruning-ratu-dan-duplikat-per-kedalaman) untuk mengenali konflik kolom dan dua diagonal sebelum melanjutkan cabang.
3. Setelah kembali dari rekursi, batalkan pilihan agar cabang berikutnya tidak mewarisi state. Bagaimana membuat setiap papan hasil tetap independen dari perubahan state berikutnya?

## Mengerjakan dan menguji

Isi hanya [`jawaban.go`](jawaban.go): ganti `panic("belum dikerjakan")` dan jelaskan kompleksitas waktu dan ruang dalam komentar. Jalankan dari root proyek:

```sh
go run ./level-3/unit-03-backtracking/latihan/03-n-queens
go test ./level-3/unit-03-backtracking/latihan/03-n-queens -v
```

Setelah jawaban benar, demo mencetak `[[.Q.. ...Q Q... ..Q.] [..Q. Q... ...Q .Q..]]`. Sebelum diisi, demo sengaja panic dan tes sengaja FAIL dengan `jawaban panic: belum dikerjakan`. Tes memeriksa perilaku, bukan membuktikan kompleksitas.
