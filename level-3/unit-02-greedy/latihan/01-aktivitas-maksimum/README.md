# Latihan 01 — Aktivitas maksimum

Tingkat: **Mudah**

[Kembali ke materi Greedy Algorithm](../../README.md) · [Peta belajar](../../../../README.md)

## Soal

Satu ruangan dapat dipakai oleh paling banyak satu aktivitas pada suatu waktu. Tentukan jumlah maksimum aktivitas yang dapat dijadwalkan di ruangan itu.

```go
func MaxActivities(intervals [][2]int) int
```

- Setiap pasangan adalah `[start,end)` dengan `start < end`: waktu `start` masuk interval, waktu `end` tidak. Aktivitas yang mulai ketika aktivitas lain selesai boleh dipilih bersama.
- Maksimal 10.000 interval. Waktu berupa bilangan bulat dari −1.000 sampai 1.000 dan interval tidak harus terurut. Nilai di luar batas bukan bagian kontrak.
- Kembalikan jumlah aktivitas, bukan jadwalnya. Slice nil atau kosong menghasilkan `0`.
- Jangan ubah `intervals`; urutkan salinannya bila perlu.

| `intervals` | Hasil |
| --- | --- |
| `[[1,3],[2,5],[3,4],[4,7]]` | `3` |
| `[]` | `0` |
| `[[1,6],[2,7],[3,8]]` | `1` |
| `[[-1,2],[-5,-3],[-4,0],[-3,-1]]` | `3` |
| `[[0,4],[4,8],[3,5]]` | `2` |

**Target kompleksitas:** `O(n log n)` waktu dan `O(n)` ruang untuk salinan, dengan `n = len(intervals)`.

## Petunjuk

1. Baca [contoh pilih aktivitas](../../README.md#01--pilih-aktivitas). Aktivitas mana yang menyisakan pilihan paling banyak untuk sisa jadwal?
2. Tentukan informasi minimum tentang aktivitas terakhir yang perlu disimpan untuk memutuskan apakah aktivitas berikutnya kompatibel.
3. Telusuri kasus dengan waktu negatif. Apakah batas awal `0` masuk akal sebelum ada aktivitas yang dipilih?

## Mengerjakan dan menguji

Isi hanya [`jawaban.go`](jawaban.go): ganti `panic("belum dikerjakan")` dan jelaskan kompleksitas waktu dan ruang dalam komentar. Jalankan dari root proyek:

```sh
go run ./level-3/unit-02-greedy/latihan/01-aktivitas-maksimum
go test ./level-3/unit-02-greedy/latihan/01-aktivitas-maksimum -v
```

Setelah jawaban benar, demo mencetak `3`. Sebelum diisi, demo sengaja panic dan tes sengaja FAIL dengan `jawaban panic: belum dikerjakan`. Tes memeriksa perilaku, bukan membuktikan kompleksitas.
