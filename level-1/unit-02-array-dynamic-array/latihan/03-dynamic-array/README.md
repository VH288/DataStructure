# 03 — Dynamic array

**Sulit** · [Kembali ke Unit Array & Dynamic Array](../../README.md#latihan)

Buat wadah penyimpanan yang mulai dari satu slot dan bertambah ketika penuh. Pemakai API perlu mengetahui jumlah elemen dan kapasitasnya tanpa melihat isi penyimpanan internal.

## Kontrak

```go
func NewDynamicArray() *DynamicArray
func (a *DynamicArray) Len() int
func (a *DynamicArray) Cap() int
func (a *DynamicArray) Append(value int)
func (a *DynamicArray) Get(index int) (int, bool)
```

- Gunakan tipe `DynamicArray` yang sudah tersedia. `data` adalah slice dengan panjang sebesar kapasitas penyimpanan; `size` adalah jumlah elemen yang sudah ditambahkan. Jangan ubah tipe atau signature.
- Selalu mulai dengan `NewDynamicArray()`: `Len()` awal `0`, `Cap()` awal `1`. Zero value tidak wajib mendukung operasi.
- `Append` menambahkan nilai setelah elemen terakhir. Jika penuh sebelum penambahan, kapasitas menjadi tepat dua kali kapasitas sebelumnya, tanpa kehilangan atau mengurutkan ulang elemen. Jika masih ada slot, kapasitas tidak berubah.
- `Len()` mengembalikan panjang logis dan `Cap()` mengembalikan jumlah slot. `Get(i)` mengembalikan nilai pada indeks berbasis nol beserta `true` jika `0 <= i < Len()`. Jika indeks negatif, sama dengan panjang, atau lebih besar, kembalikan `(0, false)` meski masih ada slot kosong.
- Satu wadah memuat paling banyak 10.000 elemen, dengan nilai dari −1.000 sampai 1.000.

Urutan pertama: `Append(10)`, `Append(20)`, `Append(30)`; kemudian `Len() → 3`, `Cap() → 4`, `Get(1) → (20, true)`.

| Banyak append sejak constructor | `Len()` | `Cap()` |
| ---: | ---: | ---: |
| 0 | 0 | 1 |
| 1 | 1 | 1 |
| 2 | 2 | 2 |
| 3 | 3 | 4 |
| 4 | 4 | 4 |
| 5 | 5 | 8 |

Pada urutan pertama, `Get(-1)` dan `Get(3)` menghasilkan `(0, false)`, tetapi bila nilai yang disimpan memang `0`, `Get` pada indeksnya menghasilkan `(0, true)`.

## Sasaran dan petunjuk

Target: `Append` berbiaya `O(1)` amortized (`O(n)` saat resize), `Get`, `Len`, dan `Cap` berbiaya `O(1)`. Penyimpanan berbiaya `O(n)` untuk `n` elemen dengan `n ≥ 1`.

1. Gunakan [panjang dan kapasitas](../../README.md#array-dan-slice) untuk membedakan slot yang disediakan dari elemen yang bisa dibaca lewat API.
2. Telusuri penambahan kedua dan ketiga dengan [jejak resize](../../README.md#geser-resize-dan-rotasi). Kapan semua slot terpakai, dan posisi mana yang harus tetap sama setelah pindah penyimpanan?
3. Bandingkan dengan [contoh append dan salinan](../../README.md#02--append-dan-salinan). Di soal ini kapasitas harus mengikuti aturan soal, bukan kebijakan pertumbuhan `append` bawaan Go. Jelaskan mengapa [biaya amortisasi](../../README.md#append-dan-biaya-amortisasi) berbeda dari biaya satu resize.

## Mengerjakan dan memeriksa

Ubah hanya `jawaban.go`. Jelaskan biaya waktu dan ruang di komentar setiap fungsi atau metode. Dari direktori proyek, jalankan:

```sh
go run ./level-1/unit-02-array-dynamic-array/latihan/03-dynamic-array
go test ./level-1/unit-02-array-dynamic-array/latihan/03-dynamic-array -v
```

Setelah dikerjakan, demo mencetak `Len: 3`, `Cap: 4`, dan `Get(1): 20 true`, masing-masing satu baris. Sebelumnya, demo sengaja panic dan tes sengaja FAIL dengan `jawaban panic: belum dikerjakan`. Tes tidak mengukur kompleksitas.
