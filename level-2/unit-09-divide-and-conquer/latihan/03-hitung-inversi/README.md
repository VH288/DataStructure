# Latihan 03 — Hitung inversi

Tingkat: **Sulit**

[Kembali ke materi Divide and Conquer](../../README.md) · [Peta belajar](../../../../README.md)

## Soal

Hitung berapa pasangan indeks yang urutan nilainya terbalik terhadap urutan menaik. Elemen dalam pasangan tidak harus bersebelahan.

```go
func CountInversions(nums []int) int64
```

- Inversi adalah pasangan indeks `i < j` dengan `nums[i] > nums[j]`. Nilai setara tidak membentuk inversi. Jika satu nilai muncul berulang, pasangan dengan indeks berbeda tetap dihitung terpisah.
- Input `nil` atau kosong menghasilkan `0`. Panjang `nums` maksimal 10.000 dan tiap nilai berada di rentang -1.000 sampai 1.000.
- Jangan ubah `nums`. Hitung saat merge; jangan memeriksa seluruh pasangan satu per satu.

**Contoh:**

| `nums` | Hasil |
| --- | --- |
| `[2,4,1,3,5]` | `3` |
| `[3,2,1]` | `3` |
| `[2,2,2]` | `0` |
| `[2,2,1,1]` | `4` |
| `[]` | `0` |

Pada contoh pertama, pasangan indeksnya `(0,2)`, `(1,2)`, dan `(1,3)`, dengan nilai `(2,1)`, `(4,1)`, dan `(4,3)`.

**Target kompleksitas:** `O(n log n)` waktu dan `O(n)` ruang tambahan, dengan `n` panjang `nums`.

## Petunjuk

1. Kelompokkan inversi menurut lokasi kedua indeksnya: sama-sama di kiri, sama-sama di kanan, atau melintasi titik bagi. Bagian mana yang bisa diselesaikan lewat panggilan rekursif?
2. Telusuri [inversi silang saat merge](../../README.md#inversi-silang-saat-merge). Jika elemen kanan saat ini lebih kecil dari elemen kiri saat ini, apa yang diketahui tentang elemen kiri lainnya yang belum dipindahkan?
3. Pikirkan nilai yang setara dan batas akhir eksklusif. Mengapa bagian yang baru digabung tetap harus terurut untuk dipakai di tingkat atas?

## Mengerjakan dan menguji

Isi hanya [`jawaban.go`](jawaban.go): ganti `panic("belum dikerjakan")` dan tulis analisis waktu serta ruang. Jalankan dari root proyek:

```sh
go run ./level-2/unit-09-divide-and-conquer/latihan/03-hitung-inversi
go test ./level-2/unit-09-divide-and-conquer/latihan/03-hitung-inversi -v
```

Setelah jawaban benar, demo mencetak `3`. Sebelum diisi, demo sengaja panic dan tes sengaja FAIL dengan `jawaban panic: belum dikerjakan`. Tes memeriksa perilaku, bukan membuktikan kompleksitas.
