# 03 — Two Sum

**Sulit** · [Kembali ke Unit Hash Map & Hash Set](../../README.md#latihan)

Temukan dua posisi berbeda dalam daftar yang nilainya tepat berjumlah target. Jika ada beberapa pilihan, tentukan hasil dengan aturan seri yang tetap.

## Kontrak

```go
func TwoSum(nums []int, target int) (int, int, bool)
```

- `nums` berisi paling banyak 10.000 elemen; nilai elemen dan `target` berada di rentang −1.000 sampai 1.000.
- Kembalikan `(i, j, true)` dengan indeks berbasis nol, `i < j`, dan `nums[i] + nums[j] == target`. Dua nilai boleh sama, tetapi indeksnya harus berbeda.
- Jika beberapa pasangan cocok, pilih `j` terkecil. Di antara pasangan dengan `j` itu, pilih `i` terkecil.
- Jika tidak ada pasangan, termasuk input nil atau kosong, kembalikan `(-1, -1, false)`.
- Jangan ubah `nums`.

| `nums` | `target` | Hasil |
| --- | --- | --- |
| `[2, 7, 11, 15]` | `9` | `(0, 1, true)` |
| `[3, 3]` | `6` | `(0, 1, true)` |
| `[-3, -2, 4]` | `-5` | `(0, 1, true)` |
| `[1, 3, 5, 7]` | `8` | `(1, 2, true)` |
| `[2, 2, 5]` | `7` | `(0, 2, true)` |
| `[3]` | `6` | `(-1, -1, false)` |
| `[]` | `0` | `(-1, -1, false)` |

## Sasaran dan petunjuk

Target: waktu `O(n)` rata-rata dan ruang `O(n)` pada skenario terburuk, dengan `n` jumlah elemen. Hindari memeriksa semua pasangan.

1. Ikuti [jejak complement](../../README.md#complement-sebelum-insert). Untuk nilai aktif `x`, nilai apa yang perlu dicari di antara elemen sebelumnya?
2. Uji rancanganmu pada `[3]` dan `[3, 3]`. Bagaimana membedakan nilai yang belum ditemukan dari nilai yang ada di indeks `0`?
3. Pada `[1, 3, 5, 7]` dengan target `8`, bandingkan indeks kanan pasangan `(0, 3)` dan `(1, 2)`. Lalu pada `[2, 2, 5]`, tentukan indeks mana yang perlu diingat untuk nilai `2`.

## Mengerjakan dan memeriksa

Ubah hanya `jawaban.go` dan jelaskan biaya waktu dan ruang di komentar template. Dari [root proyek](../../../../README.md):

```sh
go run ./level-1/unit-04-hash-map-hash-set/latihan/03-two-sum
go test ./level-1/unit-04-hash-map-hash-set/latihan/03-two-sum -v
```

Demo memakai `[2, 7, 11, 15]` dengan target `9` dan mencetak `0 1 true` setelah dikerjakan. Sebelumnya, demo sengaja panic dan tes sengaja FAIL dengan `jawaban panic: belum dikerjakan`. Tes tidak mengukur kompleksitas.
