# Latihan 03 — Lompatan minimum

Tingkat: **Sulit**

[Kembali ke materi Greedy Algorithm](../../README.md) · [Peta belajar](../../../../README.md)

## Soal

Mulai dari indeks `0` dan capai indeks terakhir dengan lompatan sesedikit mungkin. Setiap elemen menyatakan jarak maksimum yang boleh ditempuh dalam satu lompatan ke kanan.

```go
func MinJumps(nums []int) int
```

- `nums` berisi maksimal 10.000 bilangan bulat dalam rentang `0..1.000`. Dari indeks `i`, panjang lompatan boleh dari `1` hingga `nums[i]`; jika nilainya `0`, tidak bisa melompat dari sana. Input di luar batas bukan bagian kontrak.
- Jangkauan yang melewati indeks terakhir tetap mencapai tujuan (*overshoot* diperbolehkan; kamu bisa menghentikan lompatan di indeks terakhir).
- Kembalikan jumlah lompatan minimum atau `-1` bila tujuan tidak terjangkau. Untuk slice nil, kosong, atau dengan satu elemen, kembalikan `0`.
- Jangan ubah isi `nums`.

| `nums` | Hasil |
| --- | --- |
| `[2,3,1,1,4]` | `2` |
| `[3,2,1,0,4]` | `-1` |
| `[]` | `0` |
| `[0]` | `0` |
| `[0,1]` | `-1` |
| `[5,0,0]` | `1` |
| `[2,3,0,1,4]` | `2` |

Pada baris terakhir, mendarat langsung sejauh mungkin di indeks `2` membuatmu buntu. Mendarat di indeks `1` memungkinkan tujuan dicapai dengan lompatan berikutnya.

**Target kompleksitas:** `O(n)` waktu dan `O(1)` ruang tambahan, dengan `n = len(nums)`. Gunakan batas jangkauan; jangan bangun graph atau antrean.

## Petunjuk

1. Lihat [jejak lapisan lompatan](../../README.md#lapisan-lompatan). Mengapa satu batas kanan bisa mewakili semua indeks yang terjangkau dalam paling banyak sejumlah lompatan?
2. Telusuri setiap indeks yang baru terjangkau dalam satu lapisan. Informasi apa yang perlu dibedakan antara batas lapisan ini dan jangkauan untuk satu lompatan lagi?
3. Uji kapan hitungan lompatan perlu bertambah. Apa yang dapat disimpulkan jika seluruh lapisan dipindai tetapi batasnya tidak maju dan tujuan belum tercapai?

## Mengerjakan dan menguji

Isi hanya [`jawaban.go`](jawaban.go): ganti `panic("belum dikerjakan")` dan jelaskan kompleksitas waktu dan ruang dalam komentar. Jalankan dari root proyek:

```sh
go run ./level-3/unit-02-greedy/latihan/03-lompatan-minimum
go test ./level-3/unit-02-greedy/latihan/03-lompatan-minimum -v
```

Setelah jawaban benar, demo mencetak `2`. Sebelum diisi, demo sengaja panic dan tes sengaja FAIL dengan `jawaban panic: belum dikerjakan`. Tes memeriksa perilaku, bukan membuktikan kompleksitas.
