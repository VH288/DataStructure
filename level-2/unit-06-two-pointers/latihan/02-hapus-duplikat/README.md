# Latihan 02 — Hapus duplikat

Tingkat: **Menengah**

[Kembali ke materi Two Pointers](../../README.md) · [Peta belajar](../../../../README.md)

## Soal

Padatkan nilai unik ke awal slice terurut. Pemanggil ingin membaca hasil dari slice semula, tanpa menerima slice pengganti.

```go
func RemoveDuplicates(nums []int) int
```

- `nums` sudah terurut menaik, panjang paling banyak 10.000, dengan nilai dari -1.000 sampai 1.000.
- Ubah `nums` secara *in-place* dan kembalikan jumlah nilai unik `k`. Prefiks `nums[:k]` harus berisi setiap nilai tepat sekali, tetap dalam urutan menaik.
- Abaikan isi setelah `k`; tidak perlu menggeser atau mengisi ulang bagian itu. Input nil atau kosong menghasilkan `0`.

**Contoh:** `[1,1,2,2,3] → k=3`, dengan `nums[:k] = [1,2,3]`. Untuk `[5,5,5]`, hasilnya `k=1` dan prefiks `[5]`.

**Target kompleksitas:** `O(n)` waktu dan `O(1)` ruang tambahan.

## Petunjuk

1. Perhatikan posisi nilai yang sama pada input terurut. Apakah kamu perlu map untuk mengingat semua nilai yang sudah terlihat?
2. Ikuti [jejak read/write](../../README.md#readwrite-dan-satu-indeks-tetap). Apa beda tugas indeks baca dan indeks tulis?
3. Setelah scan selesai, indeks mana yang menyatakan panjang prefiks? Periksa juga kasus saat tidak ada elemen pertama.

## Mengerjakan dan menguji

Isi hanya [`jawaban.go`](jawaban.go): ganti `panic("belum dikerjakan")` dan tulis analisis waktu serta ruang. Jalankan dari root proyek:

```sh
go run ./level-2/unit-06-two-pointers/latihan/02-hapus-duplikat
go test ./level-2/unit-06-two-pointers/latihan/02-hapus-duplikat -v
```

Setelah jawaban benar, demo mencetak `3 [1 2 3]`. Sebelum diisi, demo sengaja panic dan tes sengaja FAIL dengan `jawaban panic: belum dikerjakan`. Tes memeriksa perilaku, bukan membuktikan kompleksitas.
