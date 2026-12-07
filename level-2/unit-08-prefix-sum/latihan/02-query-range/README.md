# Latihan 02 — Query range

Tingkat: **Menengah**

[Kembali ke materi Prefix Sum](../../README.md) · [Peta belajar](../../../../README.md)

## Soal

Diberikan daftar angka dan beberapa rentang, hitung jumlah angka di setiap rentang.

```go
func RangeSums(nums []int, queries [][2]int) []int
```

- Setiap query `[l,r]` memakai indeks berbasis nol dan mencakup kedua ujung. Prasyaratnya `0 <= l <= r < len(nums)`.
- Hasil mengikuti urutan query, termasuk query yang berulang. Query nil atau kosong menghasilkan slice kosong; jika `nums` kosong, hanya query kosong yang valid. Nil diperlakukan sebagai kosong.
- Jangan ubah `nums` maupun `queries`. Masing-masing berisi paling banyak 10.000 elemen; nilai `nums` dari -1.000 sampai 1.000.

**Contoh:** `nums=[2,4,1,3]`, `queries=[(1,3),(0,0)] → [8,2]`; `nums=[-3,2,-5]`, `queries=[(0,2)] → [-6]`.

**Target kompleksitas:** `O(n+q)` waktu dan `O(n+q)` ruang termasuk output, dengan `n = len(nums)` dan `q = len(queries)`.

## Petunjuk

1. Baca [sentinel dan batas range](../../README.md#sentinel-dan-batas-range). Apa makna setiap posisi prefix?
2. Bandingkan jumlah hingga ujung kanan dengan jumlah sebelum ujung kiri, termasuk saat `l=0`.
3. Bangun informasi yang bisa dipakai ulang agar setiap query tidak perlu menjumlahkan ulang seluruh rentangnya.

## Mengerjakan dan menguji

Isi hanya [`jawaban.go`](jawaban.go): ganti `panic("belum dikerjakan")` dan jelaskan kompleksitas waktu serta ruang di komentar. Jalankan dari root proyek:

```sh
go run ./level-2/unit-08-prefix-sum/latihan/02-query-range
go test ./level-2/unit-08-prefix-sum/latihan/02-query-range -v
```

Setelah jawaban benar, demo mencetak `[8 2]`. Sebelum diisi, demo sengaja panic dan tes melaporkan `jawaban panic: belum dikerjakan`. Tes menilai perilaku, bukan membuktikan kompleksitas.
