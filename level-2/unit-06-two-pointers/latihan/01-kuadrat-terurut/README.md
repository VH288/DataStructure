# Latihan 01 — Kuadrat terurut

Tingkat: **Mudah**

[Kembali ke materi Two Pointers](../../README.md) · [Peta belajar](../../../../README.md)

## Soal

Susun kuadrat dari semua elemen slice ke dalam hasil yang terurut menaik tanpa mengurutkan hasilnya lagi.

```go
func SortedSquares(nums []int) []int
```

- `nums` sudah terurut menaik (boleh berisi nilai sama), panjang paling banyak 10.000, dengan nilai dari -1.000 sampai 1.000.
- Kembalikan satu kuadrat untuk setiap elemen, termasuk duplikat, dalam urutan menaik. Input nil atau kosong menghasilkan slice kosong (nil juga diterima).
- Jangan ubah `nums`.

**Contoh:** `[-4,-1,0,3,10] → [0,1,9,16,100]`; `[-3,-2,-2] → [4,4,9]`.

**Target kompleksitas:** `O(n)` waktu, `O(n)` ruang hasil, dan `O(1)` ruang tambahan di luar hasil.

## Petunjuk

1. Pada input yang memuat bilangan negatif, apakah nilai terbesar selalu menghasilkan kuadrat terbesar?
2. Gunakan [pemindaian dari kedua ujung](../../README.md#pemindaian-dari-kedua-ujung). Di ujung mana kuadrat terbesar yang belum dipakai bisa muncul?
3. Jika menemukan kuadrat terbesar lebih dulu, di mana posisinya pada hasil ascending? Pikirkan juga langkah ketika tinggal satu elemen.

## Mengerjakan dan menguji

Isi hanya [`jawaban.go`](jawaban.go): ganti `panic("belum dikerjakan")` dan tulis analisis waktu serta ruang. Jalankan dari root proyek:

```sh
go run ./level-2/unit-06-two-pointers/latihan/01-kuadrat-terurut
go test ./level-2/unit-06-two-pointers/latihan/01-kuadrat-terurut -v
```

Setelah jawaban benar, demo mencetak `[0 1 9 16 100]`. Sebelum diisi, demo sengaja panic dan tes sengaja FAIL dengan `jawaban panic: belum dikerjakan`. Tes memeriksa perilaku, bukan membuktikan kompleksitas.
