# Unit 05 — Stack & Queue

## Tujuan belajar

- Bedakan urutan LIFO pada stack dan FIFO pada queue.
- Gunakan slice untuk menyimpan elemen dan `bool` untuk menandai pengambilan dari struktur kosong.
- Jelaskan biaya pemindahan elemen pada queue dan alasan memakai indeks kepala serta kompaksi.

## Prasyarat

- [Unit 01 — Big O](../unit-01-big-o/README.md): bedakan biaya terburuk dan biaya amortisasi.
- [Unit 02 — Array & Dynamic Array](../unit-02-array-dynamic-array/README.md): pahami `len`, `cap`, backing array, `append`, dan `copy`.
- [Unit 03 — String](../unit-03-string/README.md): gunakan `range` untuk membaca rune.

## Teori

### Stack: terakhir masuk, pertama keluar

Stack mengikuti **LIFO** (*last in, first out*), seperti tumpukan piring yang hanya bisa diambil dari atas. `Push` menaruh elemen di puncak, `Pop` mengambil sekaligus menghapus puncak, dan `Peek` melihat puncak tanpa menghapusnya.

Pada slice, puncak berada di indeks `len(data)-1` saat ada isi. `append` menambah elemen di ujung; memperpendek slice dari ujung dapat membuang puncak tanpa menggeser elemen lain. Stack berguna saat yang perlu diperiksa lebih dulu adalah hal terakhir yang belum selesai, misalnya pembuka kurung terbaru.

### Queue: pertama masuk, pertama keluar

Queue mengikuti **FIFO** (*first in, first out*), seperti antrean loket. `Enqueue` menambah elemen di belakang dan `Dequeue` mengambil elemen terdepan. Queue cocok saat pekerjaan harus dilayani menurut urutan kedatangan.

Menggeser semua elemen setiap kali mengambil dari depan memerlukan `O(n)` per pengambilan. Menulis `data = data[1:]` tidak menggeser elemen, tetapi subslice masih bisa menunjuk backing array lama; memori bagian depan belum tentu bisa dilepas atau dipakai kembali untuk `append`. Alternatifnya, simpan indeks `head`: bagian aktif adalah `data[head:]`, panjang logisnya `len(data)-head`, dan `Dequeue` cukup memajukan `head`.

Indeks saja tidak cukup untuk antrean yang terus dipakai tetapi jarang kosong: awalan yang sudah habis akan terus bertambah. Saat `Enqueue`, kompaksi hanya jika `head > 0` dan `head >= len(data)/2` (pembagian bulat Go). Pindahkan bagian aktif ke awal dengan `copy` (aman meskipun rentangnya tumpang tindih), pendekkan slice, dan reset `head` sebelum menambah elemen. Kompaksi memakai kembali slot yang sudah dikonsumsi; ini **tidak** otomatis mengecilkan kapasitas backing array. Saat antrean habis, reset slice ke `nil` dan `head` ke `0` agar backing array lama dapat dilepas jika tidak ada referensi lain.

### Struct, receiver, dan underflow

`type Stack struct { data []int }` mendefinisikan tipe dengan satu field. Huruf kecil pada `data` berarti field tidak diekspor ke paket lain. Deklarasi `func (s *Stack) Push(value int)` memakai `s` sebagai *receiver*. Tanda `*` berarti receiver menunjuk ke stack asli; perubahan panjang slice atau field pada metode tersimpan setelah metode kembali. Go mengizinkan `s.Push(10)` pada variabel `var s Stack` yang bisa diambil alamatnya. Nilai awal slice adalah `nil` (panjang nol) dan nilai awal `int` adalah `0`, jadi `var s Stack` dan `var q Queue` bisa langsung dipakai tanpa constructor.

Mengambil atau melihat elemen pada struktur kosong disebut *underflow*. API latihan mengembalikan `(0, false)` saat kosong. Pada `nilai, ok := s.Pop()`, gunakan `ok` untuk membedakan hasil kosong dari nilai sah `(0, true)`.

## Penelusuran manual

### Kompaksi queue dan kecocokan stack

Isi awal queue `[10 20 30 40]`, `head = 0`. Dua kali `Dequeue` mengembalikan `10` lalu `20`. Slice masih `[10 20 30 40]`, `head = 2`, dan bagian aktifnya `[30 40]`. Sebelum `Enqueue(50)`, syarat kompaksi terpenuhi (`2 >= 4/2`); setelah bagian aktif digeser ke awal dan `head` direset, penambahan membuat slice `[30 40 50]`. Pengambilan berikutnya tetap mengembalikan `30`.

Untuk `([)]`, setelah membaca `(` lalu `[`, pembuka terakhir yang belum ditutup adalah `[`. Penutup `)` membutuhkan `(` di **puncak**, bukan sekadar di suatu tempat di stack. Maka urutan itu tidak seimbang, walaupun jumlah tiap jenis pembuka dan penutup sama. Penutup saat stack kosong juga tidak sah; pembuka yang tersisa di akhir berarti belum tertutup.

## Kompleksitas operasi

Big O mengukur pertumbuhan biaya, bukan detik. Di sini `n` adalah jumlah elemen aktif sebelum operasi.

| Operasi | Waktu | Ruang |
| --- | --- | --- |
| Stack `Push` | `O(1)` amortisasi, `O(n)` jika backing array harus tumbuh | Slice menyimpan elemen; kapasitas bisa bertahan setelah `Pop` |
| Stack `Pop`, `Peek`, `Len` | `O(1)` | `O(1)` tambahan |
| Queue `Enqueue` | `O(1)` amortisasi, `O(n)` jika kompaksi atau pertumbuhan diperlukan | Kompaksi di tempat; pertumbuhan bisa mengganti backing array |
| Queue `Dequeue`, `Len` | `O(1)` | `O(1)` tambahan |

Saat kompaksi dilakukan, jumlah elemen aktif yang dipindahkan paling banyak `head + 1`. Biaya pemindahan bisa dibebankan pada pengambilan sejak kompaksi terakhir; tidak setiap `Enqueue` membayar salinan besar. Kapasitas yang masih dialokasikan dapat mencerminkan ukuran puncak, bukan hanya jumlah elemen aktif saat ini.

## Contoh

Jalankan perintah berikut dari [root proyek](../../README.md).

### 01 — Stack

[`main.go`](contoh/01-stack/main.go) memasukkan `10`, lalu `20`. Loop membaca elemen terakhir dan memperpendek slice sampai kosong; `20` diambil lebih dulu (LIFO).

```sh
go run ./level-1/unit-05-stack-queue/contoh/01-stack
```

```text
20
10
```

### 02 — Queue

[`main.go`](contoh/02-queue/main.go) memasukkan `10`, lalu `20`. Loop membaca dari `head` dan memajukan indeks itu tanpa menggeser isi slice; `10` diambil lebih dulu (FIFO). Demo sekali habis ini memperlihatkan urutan dan indeks kepala. Untuk antrean yang dipakai ulang, gunakan kompaksi dan reset yang dibahas di atas.

```sh
go run ./level-1/unit-05-stack-queue/contoh/02-queue
```

```text
10
20
```

## Kesalahan umum

- Mengambil dari ujung yang salah, atau mengubah isi saat `Peek`.
- Mengakses indeks sebelum mengecek kosong atau memakai `0` sebagai satu-satunya penanda underflow.
- Menganggap panjang slice queue selalu sama dengan jumlah elemen aktif.
- Menggeser seluruh antrean pada setiap `Dequeue`, atau tidak pernah merebut kembali awalan yang sudah dikonsumsi.
- Menghitung jumlah kurung saja tanpa memeriksa tipe pembuka di puncak.

## Latihan

Urutan belajar: `01`, `02`, `03`.

| Latihan | Tingkat | Bekal |
| --- | --- | --- |
| [01 — Stack](latihan/01-stack/README.md) | Mudah | LIFO dan operasi puncak pada [teori stack](#stack-terakhir-masuk-pertama-keluar). |
| [02 — Queue](latihan/02-queue/README.md) | Menengah | FIFO, operasi berselang-seling, dan indeks kepala pada [jejak kompaksi](#kompaksi-queue-dan-kecocokan-stack). |
| [03 — Kurung seimbang](latihan/03-kurung-seimbang/README.md) | **Sulit** | Kecocokan tipe dan urutan pembuka pada [jejak stack](#kompaksi-queue-dan-kecocokan-stack). |
