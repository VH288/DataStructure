# Latihan 03 — Three Sum

Tingkat: **Sulit**

[Kembali ke materi Two Pointers](../../README.md) · [Peta belajar](../../../../README.md)

## Soal

Cari semua kombinasi tiga nilai yang jumlahnya nol. Tiga nilai harus berasal dari tiga indeks berbeda, tetapi dua pilihan indeks yang menghasilkan triplet nilai yang sama dihitung sekali.

```go
func ThreeSum(nums []int) [][]int
```

- `nums` tidak harus sudah terurut, panjang paling banyak 200, dengan nilai dari -1.000 sampai 1.000.
- Susun nilai tiap triplet secara menaik dan kembalikan triplet dalam urutan leksikografis: bandingkan nilai pertama, lalu kedua jika seri, lalu ketiga jika masih seri.
- Input nil, panjang kurang dari tiga, atau tidak ada solusi menghasilkan slice kosong (nil juga diterima).
- Jangan ubah `nums`. Urutkan salinannya lalu gunakan two pointers, bukan mencoba semua kombinasi tiga indeks.

**Contoh:** `[-1,0,1,2,-1,-4] → [[-1,-1,2],[-1,0,1]]`; `[0,0,0,0] → [[0,0,0]]`.

**Target kompleksitas:** `O(n²)` waktu dan `O(n)` ruang tambahan di luar hasil.

## Petunjuk

1. Buat salinan sebelum mengurutkan. Setelah satu indeks ditetapkan, berapa jumlah yang harus dicapai oleh dua nilai sisanya? Lihat [jejak satu indeks tetap](../../README.md#readwrite-dan-satu-indeks-tetap).
2. Manfaatkan [pemindaian dari kedua ujung](../../README.md#pemindaian-dari-kedua-ujung) untuk mencari pasangan di sebelah kanan indeks tetap. Bagaimana menjamin ketiga indeks berbeda?
3. Setelah menemukan satu hasil, pikirkan kapan aman melewati kemunculan nilai yang sama tanpa kehilangan triplet lain. Uji penalaranmu pada `[0,0,0,0]` dan `[-1,-1,2]`.

## Mengerjakan dan menguji

Isi hanya [`jawaban.go`](jawaban.go): ganti `panic("belum dikerjakan")` dan tulis analisis waktu serta ruang. Jalankan dari root proyek:

```sh
go run ./level-2/unit-06-two-pointers/latihan/03-three-sum
go test ./level-2/unit-06-two-pointers/latihan/03-three-sum -v
```

Setelah jawaban benar, demo mencetak `[[-1 -1 2] [-1 0 1]]`. Sebelum diisi, demo sengaja panic dan tes sengaja FAIL dengan `jawaban panic: belum dikerjakan`. Tes memeriksa perilaku, bukan membuktikan kompleksitas.
