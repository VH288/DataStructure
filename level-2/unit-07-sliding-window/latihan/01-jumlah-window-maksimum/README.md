# Latihan 01 — Jumlah window maksimum

Tingkat: **Mudah**

[Kembali ke materi Sliding Window](../../README.md) · [Peta belajar](../../../../README.md)

## Soal

Kamu punya satu catatan nilai per hari. Di antara semua periode tepat `k` hari berturut-turut, cari jumlah nilai terbesar.

```go
func MaxWindowSum(nums []int, k int) (int, bool)
```

- `nums` berisi paling banyak 10.000 nilai dari -1.000 sampai 1.000. Jangan ubah `nums`.
- Jika `1 <= k <= len(nums)`, kembalikan jumlah maksimum dari semua potongan kontigu sepanjang `k` dan `true`.
- Jika `k <= 0`, `k > len(nums)`, atau input nil/kosong, kembalikan `(0, false)`.
- Nilai maksimum boleh negatif; `true` berarti ada jendela yang sah, bukan bahwa jumlahnya positif.

**Contoh:** `[2,1,5,1,3], k=3 → (9,true)`; `[-4,-2,-7], k=2 → (-6,true)`; `[4], k=2 → (0,false)`.

**Target kompleksitas:** `O(n)` waktu dan `O(1)` ruang tambahan, dengan `n = len(nums)`.

## Petunjuk

1. Kapan jendela pertama tidak bisa dibentuk? Periksa ukuran sebelum mengakses elemen.
2. Lihat [jejak jumlah](../../README.md#jumlah-dan-perubahan-frekuensi). Setelah satu geseran, elemen mana yang masuk dan mana yang keluar?
3. Pilih nilai awal maksimum yang tetap sah ketika semua jumlah negatif.

## Mengerjakan dan menguji

Isi hanya [`jawaban.go`](jawaban.go): ganti `panic("belum dikerjakan")` dan tulis analisis waktu serta ruang. Jalankan dari root proyek:

```sh
go run ./level-2/unit-07-sliding-window/latihan/01-jumlah-window-maksimum
go test ./level-2/unit-07-sliding-window/latihan/01-jumlah-window-maksimum -v
```

Setelah jawaban benar, demo mencetak `9 true`. Sebelum diisi, demo sengaja panic dan tes sengaja FAIL dengan `jawaban panic: belum dikerjakan`. Tes memeriksa perilaku, bukan membuktikan kompleksitas.
