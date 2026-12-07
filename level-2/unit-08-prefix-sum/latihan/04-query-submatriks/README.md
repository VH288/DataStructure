# Latihan 04 — Query submatriks

Tingkat: **Menengah (penguatan)** — opsional bagi peserta.

[Kembali ke materi Prefix Sum](../../README.md) · [Peta belajar](../../../../README.md)

Sebuah matriks bilangan bulat menerima beberapa pertanyaan jumlah submatriks. Hitung jumlah untuk setiap pertanyaan tanpa mengubah matriks maupun daftar pertanyaan.

## Bekal

Pelajari [contoh prefix dua dimensi](../../README.md#03--prefix-dua-dimensi), khususnya [sentinel dan inclusion-exclusion](../../README.md#sentinel-pada-matriks).

## Signature

```go
func SubmatrixSums(matrix [][]int, queries [][4]int) []int
```

Setiap query `[r1, c1, r2, c2]` menentukan sudut kiri atas dan kanan bawah, keduanya inklusif dan berbasis nol. Kembalikan jumlah dalam urutan query, termasuk duplikat. Koordinat valid dan berurutan merupakan prasyarat. Matriks berbentuk persegi panjang; jika tidak memiliki sel, hanya query kosong yang valid. Slice nil diperlakukan sebagai kosong. Query kosong menghasilkan slice kosong secara langsung tanpa membangun prefix.

Contoh:

```text
matrix  = [[1, 2], [3, 4]]
queries = [[0, 0, 1, 1], [1, 0, 1, 1]]
hasil   = [10, 7]
```

Matriks memiliki paling banyak 10.000 sel, dengan nilai dari -1.000 sampai 1.000; jumlah query paling banyak 10.000. Target pada matriks bersel adalah O(RC + q) waktu dan O(RC) ruang tambahan di luar hasil O(q), dengan R baris, C kolom, dan q query. Jalur query kosong harus langsung mengembalikan hasil kosong.

## Petunjuk bertahap

1. Pikirkan arti setiap sel tabel prefix dua dimensi dan manfaat baris serta kolom sentinel.
2. Tentukan daerah prefix yang mencakup query, lalu perhatikan daerah yang perlu dikurangi dan bagian yang terhitung dua kali.
3. Gunakan tabel yang sama untuk semua query, dan tangani query kosong sebelum menyiapkannya.

## Mengerjakan

Isi hanya [`jawaban.go`](jawaban.go): ganti `panic("belum dikerjakan")` dan tulis analisis waktu serta ruang di komentar. Jalankan dari root proyek:

```sh
go run ./level-2/unit-08-prefix-sum/latihan/04-query-submatriks
go test ./level-2/unit-08-prefix-sum/latihan/04-query-submatriks -v
```

Setelah jawaban benar, demo mencetak `[10 7]`. Sebelum diisi, demo sengaja panic dan tes sengaja FAIL dengan `jawaban panic: belum dikerjakan`. Tes menilai perilaku, bukan membuktikan kompleksitas.
