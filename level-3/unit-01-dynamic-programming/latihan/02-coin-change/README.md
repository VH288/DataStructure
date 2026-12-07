# Latihan 02 — Coin change

Tingkat: **Menengah**

[Kembali ke materi Dynamic Programming](../../README.md) · [Peta belajar](../../../../README.md)

## Soal

Tentukan jumlah koin paling sedikit untuk membentuk `amount` menggunakan nominal yang tersedia. Setiap nominal boleh dipakai berulang kali.

```go
func MinCoins(coins []int, amount int) int
```

- Setiap nominal di `coins` positif, maksimal 1.000; panjang `coins` maksimal 10.000. Nominal dapat berulang dan tidak harus terurut.
- `amount` berada dalam rentang 0 sampai 10.000, inklusif. Input di luar batas ini bukan bagian kontrak.
- Kembalikan jumlah minimum koin, atau `-1` jika jumlah tersebut tidak dapat dibentuk. Untuk `amount == 0`, kembalikan `0`, termasuk ketika `coins` kosong atau nil.
- Slice nil dianggap kosong. Jangan ubah isi `coins`.

| `coins` | `amount` | Hasil |
| --- | --- | --- |
| `[1, 2, 5]` | 11 | 3 |
| `[2]` | 3 | -1 |
| `[]` | 0 | 0 |
| `[]` | 3 | -1 |
| `[1, 3, 4]` | 6 | 2 |

**Target kompleksitas:** `O(amount · len(coins))` waktu dan `O(amount)` ruang.

## Petunjuk

1. Lihat [materi dan penelusuran Dynamic Programming](../../README.md). Apa arti state untuk setiap jumlah dari nol sampai `amount`?
2. Tentukan base case dan cara menandai jumlah yang belum terjangkau. Untuk sebuah nominal, state lebih kecil mana yang dapat digunakan jika terjangkau?
3. Isi state dalam urutan yang memastikan submasalah sudah tersedia. Bandingkan semua nominal yang dapat dipakai; pilihan nominal terbesar tidak selalu menghasilkan jumlah koin minimum.

## Mengerjakan dan menguji

Isi hanya [`jawaban.go`](jawaban.go): ganti `panic("belum dikerjakan")` dan jelaskan kompleksitas waktu dan ruang dalam komentar. Jalankan dari root proyek:

```sh
go run ./level-3/unit-01-dynamic-programming/latihan/02-coin-change
go test ./level-3/unit-01-dynamic-programming/latihan/02-coin-change -v
```

Setelah jawaban benar, demo mencetak `3`. Sebelum diisi, demo sengaja panic dan tes sengaja FAIL dengan `jawaban panic: belum dikerjakan`. Tes memeriksa perilaku, bukan membuktikan kompleksitas.
