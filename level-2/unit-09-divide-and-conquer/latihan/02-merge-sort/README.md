# Latihan 02 — Merge sort

Tingkat: **Menengah**

[Kembali ke materi Divide and Conquer](../../README.md) · [Peta belajar](../../../../README.md)

## Soal

Buat fungsi yang mengembalikan isi slice dalam urutan menaik dengan merge sort, tanpa mengubah urutan data sumber.

```go
func MergeSort(nums []int) []int
```

- Pertahankan semua elemen, termasuk nilai yang sama. Jika input `nil` atau kosong, hasilnya kosong (`nil` juga diterima).
- Jangan ubah `nums`. Panjangnya paling banyak 10.000; tiap nilai berada di rentang -1.000 sampai 1.000.
- Urutkan dengan membagi rentang lalu menggabungkannya kembali. Pakai ulang satu buffer kerja, bukan mengalokasikan buffer pada setiap panggilan. Jangan memakai fungsi sort pustaka.

**Contoh:**

| `nums` | Hasil |
| --- | --- |
| `[5,1,4,1]` | `[1,1,4,5]` |
| `[]` | `[]` |
| `[-3,0,4]` | `[-3,0,4]` |
| `[5,4,3,2,1]` | `[1,2,3,4,5]` |
| `[0,-2,3,-5,-2]` | `[-5,-2,-2,0,3]` |

**Target kompleksitas:** `O(n log n)` waktu dan `O(n)` ruang tambahan, dengan `n` panjang `nums`. Jelaskan biaya buffer, stack, dan ruang hasil secara terpisah.

## Petunjuk

1. Baca [teori merge sort](../../README.md#merge-sort-dan-relasi-rekurensi) dan [jejaknya](../../README.md#penelusuran-manual). Di slice mana pengurutan dapat dilakukan agar `nums` tidak berubah?
2. Gunakan batas kanan eksklusif. Rentang dengan panjang berapa yang sudah terurut? Apakah kedua rentang hasil pembagian menutupi semua elemen semula?
3. Setelah kedua bagian terurut, gabungkan ke buffer dengan dua indeks baca. Bagaimana melengkapi hasil jika satu bagian habis lebih dulu, dan kapan aman menyalin hasilnya kembali?

## Mengerjakan dan menguji

Isi hanya [`jawaban.go`](jawaban.go): ganti `panic("belum dikerjakan")` dan tulis analisis waktu serta ruang. Jalankan dari root proyek:

```sh
go run ./level-2/unit-09-divide-and-conquer/latihan/02-merge-sort
go test ./level-2/unit-09-divide-and-conquer/latihan/02-merge-sort -v
```

Setelah jawaban benar, demo mencetak `[1 1 4 5]`. Sebelum diisi, demo sengaja panic dan tes sengaja FAIL dengan `jawaban panic: belum dikerjakan`. Tes memeriksa perilaku, bukan membuktikan kompleksitas.
