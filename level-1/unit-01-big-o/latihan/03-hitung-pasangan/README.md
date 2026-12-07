# 03 — Hitung pasangan

**Sulit** · [Kembali ke Unit Big O](../../README.md#latihan)

Ada `n` peserta bernomor dari `0` sampai `n-1`. Setiap dua peserta berbeda dapat membentuk satu pasangan. Hitung banyak pasangan yang mungkin tanpa membuat daftar peserta atau pasangan.

## Kontrak

```go
func CountPairs(n int64) int64
```

- `n` berada dalam rentang `0..1_000_000`.
- Hitung pasangan indeks `(i, j)` dengan `0 <= i < j < n`. Jangan hitung peserta dengan dirinya sendiri atau menghitung ulang pasangan dengan urutan terbalik.
- Kembalikan jumlah sebagai `int64` (bilangan bulat bertanda 64 bit); hasil maksimum tidak muat dalam bilangan bulat bertanda 32 bit.

| `n` | Hasil |
| ---: | ---: |
| 5 | 10 |
| 0 | 0 |
| 1 | 0 |
| 2 | 1 |
| 1.000.000 | 499999500000 |

## Sasaran dan petunjuk

Target: waktu `O(1)` dan ruang tambahan `O(1)`. Artinya jumlah operasi tidak bertambah bersama `n`; jangan mengulang untuk setiap pasangan, bahkan jangan mengulang untuk setiap peserta.

1. Lihat [jejak Akses, halving, dan pasangan](../../README.md#akses-halving-dan-pasangan). Untuk empat peserta, kelompokkan pasangan menurut indeks pertamanya.
2. Tulis banyak pilihan bagi indeks pertama, kedua, dan seterusnya untuk `n = 5`. Apa pola perubahan banyak pilihan itu?
3. Cari cara menghitung total deret itu langsung. Periksa apakah penalaranmu juga benar ketika tidak ada dua peserta yang bisa dipasangkan. Bandingkan dengan biaya membangkitkan semua pasangan di loop bersarang.

## Mengerjakan dan memeriksa

Ubah hanya `jawaban.go`. Jelaskan biaya waktu dan ruang pada komentar template, termasuk mengapa hitungan langsung lebih cepat daripada loop bersarang. Dari direktori proyek, jalankan:

```sh
go run ./level-1/unit-01-big-o/latihan/03-hitung-pasangan
go test ./level-1/unit-01-big-o/latihan/03-hitung-pasangan -v
```

Demo memakai `5` dan seharusnya mencetak `10` setelah dikerjakan. Sebelum itu demo sengaja panic dan tes sengaja FAIL dengan `jawaban panic: belum dikerjakan`. Tes tidak mengukur kompleksitas.
