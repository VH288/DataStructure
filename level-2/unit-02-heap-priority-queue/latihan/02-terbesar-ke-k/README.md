# 02 — Terbesar ke-k

**Tingkat: Menengah.**

Cari nilai pada posisi ke-`k` jika data dibayangkan diurutkan dari terbesar ke terkecil. Kamu tidak perlu mengurutkan semua data: pertahankan sebuah min-heap berisi paling banyak `k` elemen dengan `container/heap`.

```go
func KthLargest(nums []int, k int) (int, bool)
```

## Kontrak

- `k` dihitung mulai dari 1; `k == 1` berarti mencari maksimum. Duplikat menempati posisi terpisah.
- Kembalikan `(nilai, true)` jika `1 <= k <= len(nums)`. Untuk `k <= 0`, `k > len(nums)`, atau input kosong (termasuk `nil`), kembalikan `(0, false)`.
- `nums` berisi paling banyak 10.000 nilai dari −1.000 sampai 1.000, dalam urutan bebas. Jangan ubah `nums`.

## Contoh

| `nums` | `k` | Hasil |
| --- | --- | --- |
| `[3,2,1,5,6,4]` | `2` | `(5,true)` |
| `[3,5,5,2]` | `2` | `(5,true)` |
| `[-4,0,-2]` | `1` | `(0,true)` |
| `[-3,-1,-2]` | `3` | `(-3,true)` |
| `[1,2]` | `0`, `-1`, atau `3` | `(0,false)` |
| `nil` | `1` | `(0,false)` |

Demo memakai baris pertama dan mencetak `5 true` setelah jawaban benar.

## Sasaran dan petunjuk

Target: `O(n log(k+1))` waktu untuk `k` valid, dengan `n = len(nums)`, serta `O(k)` ruang tambahan. Saat `k == 1`, waktu tetap `O(n)`. Validasi `k` sebelum memakai heap.

1. Gunakan tipe `intHeap` dari template untuk koleksi heap. Adaptasi metode `heap.Interface` dari [contoh priority queue](../../README.md#02--priority-queue) agar `Less` membandingkan angka.
2. Ikuti [jejak heap batas](../../README.md#heap-batas-dan-kandidat-list). Setelah `k` elemen tersimpan, nilai apa yang diwakili puncak heap? Nilai baru seperti apa yang bisa mengubah batas itu?
3. Coba `k == 1` dan `k == len(nums)` tanpa mengubah cara menghitung posisi. Apakah aturanmu tetap benar jika beberapa elemen sama dengan batas?

Ubah hanya `jawaban.go`, termasuk komentar kompleksitas waktu dan ruang. Tes memeriksa perilaku, bukan membuktikan Big O. Jalankan dari [root proyek](../../../../README.md):

```sh
go run ./level-2/unit-02-heap-priority-queue/latihan/02-terbesar-ke-k
go test ./level-2/unit-02-heap-priority-queue/latihan/02-terbesar-ke-k -v
```

Sebelum jawaban diisi, demo sengaja panic dan tes sengaja FAIL dengan `jawaban panic: belum dikerjakan`. Kembali ke [materi unit](../../README.md).
