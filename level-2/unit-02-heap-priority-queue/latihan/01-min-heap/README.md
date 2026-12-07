# 01 — Min-heap

**Tingkat: Mudah.**

Buat koleksi yang selalu bisa menunjukkan dan mengeluarkan nilai terkecil, meski nilai baru masuk di sela pengambilan. Implementasikan heap secara manual dengan slice, bukan `container/heap` atau pengurutan ulang setiap kali.

```go
func (h *MinHeap) Push(value int)
func (h *MinHeap) Pop() (int, bool)
func (h *MinHeap) Peek() (int, bool)
func (h *MinHeap) Len() int
```

## Kontrak

- `var h MinHeap` langsung siap dipakai sebagai heap kosong. Template menyediakan `MinHeap` dengan field private `data []int`.
- `Push` menambahkan satu nilai. Duplikat tetap disimpan sebagai elemen terpisah.
- `Pop` menghapus satu nilai minimum dan mengembalikan `(nilai, true)`; `Peek` mengembalikan minimum yang sama tanpa menghapus. Keduanya mengembalikan `(0, false)` saat kosong.
- `Len` mengembalikan jumlah elemen yang masih tersimpan. Heap menampung paling banyak 10.000 elemen sekaligus, dengan nilai dari −1.000 sampai 1.000.

## Contoh

Setiap baris berawal dari heap baru.

| Operasi | Hasil |
| --- | --- |
| `Push(5), Push(2), Push(8), Push(1)`, lalu empat kali `Pop()` | `(1,true), (2,true), (5,true), (8,true)` |
| `Peek(), Pop(), Len()` saat kosong | `(0,false), (0,false), 0` |
| `Push(-2), Push(-2), Push(0)`, lalu tiga kali `Pop()` | `(-2,true), (-2,true), (0,true)` |
| `Push(4), Push(1), Pop(), Push(2), Peek(), Len(), Pop()` | `Pop → (1,true)`, `Peek → (2,true)`, `Len → 2`, `Pop → (2,true)` |

Demo memakai urutan pertama dan mencetak `[1 2 5 8]` setelah jawaban benar.

## Sasaran dan petunjuk

Target: `O(log n)` per `Push` dan `Pop` untuk pemeliharaan heap dengan `n` elemen (biaya `Push` memperhitungkan `append` secara amortisasi; operasi pada heap kosong konstan). `Peek` dan `Len` harus `O(1)`. Ruang penyimpanan `O(n)`.

1. Tandai indeks parent dan anak pada [bentuk heap](../../README.md#bentuk-heap-dan-pemetaan-indeks). Di posisi mana `Push` boleh menambahkan nilai tanpa membuat celah?
2. Ikuti [contoh min-heap manual](../../README.md#01--min-heap-manual). Pisahkan memperbaiki posisi sebuah nilai dari menangani heap kosong pada API ini.
3. Saat menelusuri `Pop`, coba kasus dengan hanya anak kiri, lalu kasus ketika anak kanan lebih kecil daripada anak kiri. Apakah root pengganti perlu bergerak lebih dari satu tingkat?

Ubah hanya `jawaban.go`, termasuk komentar kompleksitas waktu dan ruang. Tes memeriksa perilaku, bukan membuktikan Big O. Jalankan dari [root proyek](../../../../README.md):

```sh
go run ./level-2/unit-02-heap-priority-queue/latihan/01-min-heap
go test ./level-2/unit-02-heap-priority-queue/latihan/01-min-heap -v
```

Sebelum jawaban diisi, demo sengaja panic dan tes sengaja FAIL dengan `jawaban panic: belum dikerjakan`. Kembali ke [materi unit](../../README.md).
