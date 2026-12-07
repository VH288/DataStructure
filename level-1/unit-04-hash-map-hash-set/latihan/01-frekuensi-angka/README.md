# 01 — Frekuensi angka

**Mudah** · [Kembali ke Unit Hash Map & Hash Set](../../README.md#latihan)

Buat ringkasan kemunculan angka, misalnya untuk melihat berapa kali setiap kode tercatat dalam daftar.

## Kontrak

```go
func Frequencies(nums []int) map[int]int
```

- `nums` berisi paling banyak 10.000 elemen, masing-masing di rentang −1.000 sampai 1.000.
- Untuk setiap nilai yang muncul, kunci map adalah nilai itu dan isinya adalah jumlah kemunculannya. Jangan sertakan kunci yang tidak muncul. Urutan map bukan bagian dari hasil.
- Input nil dan slice kosong sama-sama menghasilkan map tanpa entri; map nil dan map kosong setara.
- Jangan ubah `nums`.

| `nums` | Hasil |
| --- | --- |
| `[2, 1, 2]` | `{1: 1, 2: 2}` |
| `[]` | `{}` |
| `[-2, 0, -2, -1]` | `{-2: 2, -1: 1, 0: 1}` |
| `[7, 7, 7]` | `{7: 3}` |

## Sasaran dan petunjuk

Target: waktu `O(n)` rata-rata dan ruang `O(u)` untuk map hasil, dengan `n` jumlah elemen dan `u` jumlah nilai berbeda.

1. Lihat [contoh frekuensi](../../README.md#01--frekuensi). Apa yang berubah pada tipe kunci jika inputnya angka, bukan rune?
2. Nilai apa yang dibaca dari map untuk angka yang belum pernah muncul? Gunakan itu untuk memikirkan cara mencatat kemunculan pertama dan berikutnya.

## Mengerjakan dan memeriksa

Ubah hanya `jawaban.go` dan jelaskan biaya waktu dan ruang di komentar template. Dari [root proyek](../../../../README.md):

```sh
go run ./level-1/unit-04-hash-map-hash-set/latihan/01-frekuensi-angka
go test ./level-1/unit-04-hash-map-hash-set/latihan/01-frekuensi-angka -v
```

Demo memakai `[2, 1, 2]` dan mencetak `map[1:1 2:2]` setelah dikerjakan. Tes membandingkan isi map, bukan urutan cetaknya. Sebelumnya, demo sengaja panic dan tes sengaja FAIL dengan `jawaban panic: belum dikerjakan`. Tes tidak mengukur kompleksitas.
