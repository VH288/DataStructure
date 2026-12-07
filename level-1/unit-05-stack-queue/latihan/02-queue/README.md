# 02 — Queue

**Tingkat: Menengah.**

Buat antrean bilangan bulat yang melayani elemen menurut urutan kedatangan, termasuk ketika operasi masuk dan keluar berselang-seling.

```go
type Queue struct {
    data []int
    head int
}

func (q *Queue) Enqueue(value int)
func (q *Queue) Dequeue() (int, bool)
func (q *Queue) Len() int
```

## Kontrak

- `var q Queue` langsung bisa dipakai dan mulai kosong. Elemen aktif berada mulai indeks `head`.
- `Enqueue` menambah nilai di belakang. `Dequeue` mengambil dan menghapus elemen terdepan: `(nilai, true)` jika ada, `(0, false)` jika kosong.
- `Len` adalah jumlah elemen aktif, bukan jumlah nilai yang pernah ditambahkan.
- Setelah elemen terakhir diambil, reset slice dan indeks kepala sehingga queue bisa diisi ulang tanpa menahan backing array lama.
- Paling banyak 10.000 elemen aktif, dengan nilai `-1.000` sampai `1.000`.

## Contoh

`Enqueue(10)`, `Enqueue(20)`; tiga `Dequeue()` berturut-turut → `(10, true)`, `(20, true)`, `(0, false)`. Panjang berubah dari `2` menjadi `1`, lalu `0`. Demo mencetak:

```text
10 true
20 true
0 false
```

## Sasaran dan petunjuk

Target: `Enqueue` berbiaya `O(1)` amortisasi, `Dequeue` dan `Len` berbiaya `O(1)`. Jangan menyalin seluruh antrean pada setiap `Dequeue`.

1. Bedakan awal slice dan awal antrean. Bagaimana menghitung jumlah elemen yang belum diambil dari `head` dan panjang slice?
2. Saat masih ada isi setelah pengambilan, cukup majukan kepala. Saat habis, apa keadaan slice dan `head` agar penambahan berikutnya dimulai dari awal?
3. Sebelum `append` pada `Enqueue`, kompaksi hanya jika `head > 0` dan `head >= len(data)/2`. Telusuri [contoh kompaksi](../../README.md#kompaksi-queue-dan-kecocokan-stack), lalu pikirkan berapa slot yang aktif, ke mana `copy` menempatkannya, dan kapan kepala direset.

Ubah hanya `jawaban.go`, termasuk komentar kompleksitas waktu dan ruang. Tes memeriksa perilaku API, bukan isi field private atau bukti Big O. Jalankan dari [root proyek](../../../../README.md):

```sh
go run ./level-1/unit-05-stack-queue/latihan/02-queue
go test ./level-1/unit-05-stack-queue/latihan/02-queue -v
```

Sebelum jawaban diisi, demo sengaja panic dan tes sengaja FAIL dengan `jawaban panic: belum dikerjakan`. Kembali ke [materi unit](../../README.md).
