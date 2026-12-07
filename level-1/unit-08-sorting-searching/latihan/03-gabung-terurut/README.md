# 03 — Gabung Terurut

**Tingkat: Sulit.**

Gabungkan dua daftar bilangan yang sudah terurut menjadi satu daftar terurut tanpa kehilangan nilai yang berulang.

```go
func MergeSorted(a, b []int) []int
```

## Kontrak

- `a` dan `b` terurut menaik; masing-masing berisi paling banyak 10.000 elemen dengan nilai dari -1.000 sampai 1.000.
- Hasil terurut menaik dan memuat setiap elemen dari kedua input, termasuk semua duplikat. Input tidak boleh diubah.
- Slice nil diperlakukan sebagai kosong; hasil kosong boleh nil atau slice kosong.

## Contoh

`[1,3,3]` dan `[2,3]` menghasilkan `[1,2,3,3,3]`. Demo mencetak `[1 2 3 3 3]` setelah jawaban benar.

## Sasaran dan petunjuk

Target: `O(n+m)` waktu dan ruang output untuk panjang input `n` dan `m`.

1. Pelajari [jejak batas kiri dan merge](../../README.md#batas-kiri-dan-merge).
2. Bandingkan elemen yang belum diproses dari setiap input. Apa yang dapat dipastikan tentang elemen terkecil berikutnya?
3. Pikirkan apa yang terjadi saat salah satu input habis, termasuk saat kedua nilai yang dibandingkan sama.

Ubah hanya `jawaban.go` dan jelaskan kompleksitas waktu dan ruang pada komentar template. Tes memeriksa perilaku, bukan membuktikan Big O. Jalankan dari [root proyek](../../../../README.md):

```sh
go run ./level-1/unit-08-sorting-searching/latihan/03-gabung-terurut
go test ./level-1/unit-08-sorting-searching/latihan/03-gabung-terurut -v
```

Sebelum jawaban diisi, demo sengaja panic dan tes sengaja FAIL dengan `jawaban panic: belum dikerjakan`. Kembali ke [materi unit](../../README.md).
