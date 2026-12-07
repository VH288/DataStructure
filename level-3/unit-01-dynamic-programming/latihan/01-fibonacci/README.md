# Latihan 01 — Fibonacci

Tingkat: **Mudah**

[Kembali ke materi Dynamic Programming](../../README.md) · [Peta belajar](../../../../README.md)

## Soal

Hitung bilangan Fibonacci ke-`n`: dua nilai awalnya adalah 0 dan 1, sedangkan setiap nilai berikutnya merupakan jumlah dua nilai sebelumnya.

```go
func Fibonacci(n int) int64
```

- `n` berada dalam rentang 0 sampai 90, inklusif. Nilai di luar rentang ini bukan bagian kontrak.
- Kembalikan nilai ke-`n` sebagai `int64`; hasil untuk seluruh rentang tersebut muat dalam `int64`.
- Gunakan tabulasi dengan rolling state, bukan rekursi.

| `n` | Hasil |
| --- | --- |
| 10 | 55 |
| 0 | 0 |
| 1 | 1 |
| 90 | 2880067194370816120 |

**Target kompleksitas:** `O(n)` waktu dan `O(1)` ruang.

## Petunjuk

1. Lihat [materi Dynamic Programming](../../README.md) dan tentukan dua base case sebelum menghitung state berikutnya.
2. State mana saja yang diperlukan untuk menghitung satu nilai Fibonacci berikutnya?
3. Telusuri nilai-nilai itu mulai dari indeks terkecil; bagaimana memperbarui keduanya tanpa kehilangan nilai yang masih diperlukan?

## Mengerjakan dan menguji

Isi hanya [`jawaban.go`](jawaban.go): ganti `panic("belum dikerjakan")` dan jelaskan kompleksitas waktu dan ruang dalam komentar. Jalankan dari root proyek:

```sh
go run ./level-3/unit-01-dynamic-programming/latihan/01-fibonacci
go test ./level-3/unit-01-dynamic-programming/latihan/01-fibonacci -v
```

Setelah jawaban benar, demo mencetak `55`. Sebelum diisi, demo sengaja panic dan tes sengaja FAIL dengan `jawaban panic: belum dikerjakan`. Tes memeriksa perilaku, bukan membuktikan kompleksitas.
