# 01 — Stack

**Tingkat: Mudah.**

Buat tumpukan untuk menyimpan bilangan bulat. Elemen yang paling baru ditambahkan harus diambil lebih dulu, seperti mengambil piring dari atas tumpukan.

```go
type Stack struct{ data []int }

func (s *Stack) Push(value int)
func (s *Stack) Pop() (int, bool)
func (s *Stack) Peek() (int, bool)
func (s *Stack) Len() int
```

## Kontrak

- `var s Stack` langsung bisa dipakai dan mulai kosong.
- `Push` menambah nilai di puncak. `Pop` mengambil dan menghapus puncak. `Peek` melihat puncak tanpa menghapusnya.
- Jika ada isi, `Pop` dan `Peek` mengembalikan `(nilai, true)`; jika kosong, keduanya mengembalikan `(0, false)` tanpa mengubah keadaan.
- `Len` mengembalikan jumlah elemen aktif. Stack yang sudah dikosongkan boleh diisi ulang.
- Paling banyak 10.000 elemen aktif, dengan nilai `-1.000` sampai `1.000`.

## Contoh

`Push(10)`, `Push(20)`, `Peek()` → `(20, true)`; dua `Pop()` berikutnya → `(20, true)`, lalu `(10, true)`; `Pop()` berikutnya → `(0, false)`. `Len()` tepat sesudah `Peek()` adalah `2`, dan setelah habis adalah `0`. Demo mencetak hasil `Peek` dan tiga hasil `Pop`:

```text
20 true
20 true
10 true
0 false
```

## Sasaran dan petunjuk

Target: `Push` berbiaya `O(1)` amortisasi; `Pop`, `Peek`, dan `Len` berbiaya `O(1)`.

1. Tentukan ujung slice yang menjadi puncak. Lihat [teori LIFO](../../README.md#stack-terakhir-masuk-pertama-keluar).
2. Sebelum membaca puncak, pikirkan apa yang terjadi jika `len` bernilai nol.
3. Bandingkan keadaan slice setelah `Peek` dan setelah `Pop`. Apakah keduanya semestinya mengubah `Len`?

Ubah hanya `jawaban.go`, termasuk komentar kompleksitas waktu dan ruang. Tes memeriksa perilaku, bukan membuktikan Big O. Jalankan dari [root proyek](../../../../README.md):

```sh
go run ./level-1/unit-05-stack-queue/latihan/01-stack
go test ./level-1/unit-05-stack-queue/latihan/01-stack -v
```

Sebelum jawaban diisi, demo sengaja panic dan tes sengaja FAIL dengan `jawaban panic: belum dikerjakan`. Kembali ke [materi unit](../../README.md).
