# Latihan 03 — Hitung subarray

Tingkat: **Sulit**

[Kembali ke materi Prefix Sum](../../README.md) · [Peta belajar](../../../../README.md)

## Soal

Hitung banyaknya subarray kontigu yang jumlah elemennya sama dengan `target`.

```go
func CountSubarraysSum(nums []int, target int) int
```

- Subarray harus tidak kosong dan terdiri atas elemen yang berurutan. Subarray dengan posisi awal atau akhir berbeda dihitung masing-masing, sekalipun nilainya sama.
- `nums` boleh berisi bilangan negatif, nol, dan positif; slice `nil` diperlakukan sebagai kosong. Input tidak boleh diubah.
- Panjang `nums` paling banyak 10.000; setiap elemen dan `target` berada dalam rentang -1.000 sampai 1.000. Kembalikan 0 jika tidak ada subarray yang cocok.

**Contoh:**

| `nums` | `target` | Hasil |
| --- | --- | --- |
| `[1,1,1]` | `2` | `2` |
| `[1,-1,0]` | `0` | `3` |
| `[0,0,0]` | `0` | `6` |
| `[]` | `0` | `0` |

Pada contoh kedua, tiga subarray yang cocok adalah `[1,-1]`, `[1,-1,0]`, dan `[0]`.

**Target kompleksitas:** `O(n)` waktu dan `O(n)` ruang, dengan `n` panjang `nums` dan asumsi operasi map rata-rata `O(1)`.

## Petunjuk

1. Pelajari [prefix dan frekuensi](../../README.md#02--prefix-dan-frekuensi). Bagaimana jumlah suatu subarray dinyatakan melalui dua jumlah prefix?
2. Untuk prefix saat ini, prefix sebelumnya bernilai berapa yang dapat membentuk jumlah `target`? Mengapa perlu menyimpan banyak kemunculannya, bukan sekadar keberadaannya?
3. Perhatikan subarray yang dimulai dari indeks nol dan urutan menghitung kecocokan serta mencatat prefix saat ini. Bagaimana cara memastikan subarray kosong tidak ikut dihitung?

## Mengerjakan dan menguji

Isi hanya [`jawaban.go`](jawaban.go): ganti `panic("belum dikerjakan")` dan tulis analisis waktu serta ruang. Jalankan dari root proyek:

```sh
go run ./level-2/unit-08-prefix-sum/latihan/03-hitung-subarray
go test ./level-2/unit-08-prefix-sum/latihan/03-hitung-subarray -v
```

Setelah jawaban benar, demo mencetak `2`. Sebelum diisi, demo sengaja panic dan tes sengaja FAIL dengan `jawaban panic: belum dikerjakan`. Tes memeriksa perilaku, bukan membuktikan kompleksitas.
