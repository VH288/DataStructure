# 01 — Linear Search

**Tingkat: Mudah.**

Cari posisi pertama suatu nilai dalam daftar bilangan dengan penelusuran linear.

```go
func LinearSearch(nums []int, target int) int
```

## Kontrak

- `nums` boleh kosong atau berisi bilangan negatif dan duplikat; urutannya bebas.
- Kembalikan indeks kemunculan pertama `target`, atau `-1` jika tidak ada, termasuk ketika `nums` kosong.
- Jangan mengubah isi `nums`.

## Contoh

| `nums` | `target` | Hasil |
| --- | --- | --- |
| `[4,2,4]` | `4` | `0` |
| `[-3,2,-3]` | `-3` | `0` |
| `[1,2]` | `3` | `-1` |
| `[]` | `1` | `-1` |

Demo memakai baris pertama dan mencetak `0` setelah jawaban benar.

## Sasaran dan petunjuk

Target: `O(n)` waktu dan `O(1)` ruang tambahan, dengan `n` panjang input.

1. Pelajari [linear search](../../README.md#linear-search) dan perhatikan urutan pemeriksaan elemen.
2. Pertimbangkan kapan indeks yang ditemukan pasti merupakan kemunculan pertama.
3. Tentukan hasil jika seluruh elemen sudah diperiksa tanpa menemukan target.

Ubah hanya `jawaban.go`, termasuk penjelasan kompleksitas pada komentar waktu dan ruang. Tes memeriksa perilaku, bukan membuktikan Big O. Jalankan dari [root proyek](../../../../README.md):

```sh
go run ./level-1/unit-08-sorting-searching/latihan/01-linear-search
go test ./level-1/unit-08-sorting-searching/latihan/01-linear-search -v
```

Sebelum jawaban diisi, demo sengaja panic dan tes sengaja FAIL dengan `jawaban panic: belum dikerjakan`. Kembali ke [materi unit](../../README.md).
