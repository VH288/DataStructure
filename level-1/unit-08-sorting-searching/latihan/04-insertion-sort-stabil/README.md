# 04 — Insertion Sort Stabil

**Tingkat: Menengah (penguatan).** Latihan ini opsional untuk peserta.

Urutkan catatan menurut kuncinya tanpa mengubah urutan relatif catatan yang memiliki kunci sama.

```go
type Item struct {
    Key int
    ID  string
}

func InsertionSort(items []Item) []Item
```

## Kontrak

- Kembalikan salinan terurut menaik berdasarkan `Key`. `ID` hanya penanda dan tidak ikut dibandingkan.
- Pengurutan harus stabil: item dengan `Key` sama tetap dalam urutan semula. Gunakan insertion sort, bukan fungsi sort pustaka.
- Jangan ubah input; hasil tidak boleh berbagi backing array dengan input. Slice nil diperlakukan sebagai kosong; hasil kosong boleh nil atau slice kosong.
- Panjang input paling banyak 10.000, `Key` dari -1.000 sampai 1.000, dan setiap `ID` paling banyak 1.000 rune.

## Contoh

`[{2,"A"},{1,"B"},{2,"C"}]` menghasilkan `[{1,"B"},{2,"A"},{2,"C"}]`. Demo mencetak `[{1 B} {2 A} {2 C}]` setelah jawaban benar.

## Sasaran dan petunjuk

Target: `O(n²)` waktu terburuk, `O(n)` ruang output dan `O(1)` ruang tambahan di luar salinan.

1. Ikuti [contoh insertion sort dan stabilitas](../../README.md#01--insertion-sort).
2. Pelajari [backing array dan salinan](../../../unit-02-array-dynamic-array/README.md#backing-array-dan-salinan), lalu pertimbangkan cara menyiapkan hasil yang independen.
3. Saat menyisipkan item ke bagian yang sudah terurut, tentukan apakah item berkunci sama perlu dilewati atau digeser.

Ubah hanya `jawaban.go` dan jelaskan kompleksitas waktu dan ruang pada komentar template. Tes memeriksa perilaku, bukan membuktikan Big O. Jalankan dari [root proyek](../../../../README.md):

```sh
go run ./level-1/unit-08-sorting-searching/latihan/04-insertion-sort-stabil
go test ./level-1/unit-08-sorting-searching/latihan/04-insertion-sort-stabil -v
```

Sebelum jawaban diisi, demo sengaja panic dan tes sengaja FAIL dengan `jawaban panic: belum dikerjakan`. Kembali ke [materi unit](../../README.md).
