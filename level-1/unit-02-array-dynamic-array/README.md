# Unit 02 — Array & Dynamic Array

## Tujuan belajar

- Bedakan array dengan panjang tetap dari slice yang panjangnya dapat berubah.
- Gunakan `len` dan `cap` untuk menalar batas indeks, penyimpanan bersama, dan kapan `append` mengalokasikan ulang.
- Hitung biaya akses, pergeseran, dan pertumbuhan kapasitas.

## Prasyarat

Baca [Unit 01 — Time & Space Complexity (Big O)](../unit-01-big-o/README.md) untuk pemindaian linear, biaya amortisasi, dan ruang keluaran. Tidak perlu menyelesaikan latihan unit sebelumnya. Jalankan perintah dari direktori proyek.

## Array dan slice

`[N]T` adalah array berisi tepat `N` elemen bertipe `T`, disimpan berurutan. Misalnya, `[3]int{10, 20, 30}` bertipe `[3]int`, bukan `[2]int`. Indeks dimulai dari nol: `a[0]` mengakses `10`, sedangkan `a[3]` di luar batas. Penugasan `b := a` menyalin nilai seluruh array; mengubah elemen `b` tidak mengubah elemen `a`.

`[]T` adalah slice: sebuah tampilan ke penyimpanan di baliknya (*backing array*), dengan panjang dan kapasitas. Pada `s := a[:2]`, batas kanan eksklusif: slice memuat indeks `0` dan `1` dari `a`.

- `len(s)` adalah jumlah elemen yang terlihat. `s[2]` tidak valid bila panjangnya 2.
- `cap(s)` adalah jumlah slot yang dapat dijangkau mulai dari awal slice sampai akhir penyimpanannya. Pada `a[:2]` kapasitasnya 3; `s[:3]` dapat memperluas tampilan tanpa membuat salinan.
- `var s []int` menghasilkan slice `nil` dengan panjang dan kapasitas 0. `[]int{}` juga panjangnya 0, tetapi bukan `nil`. Keduanya bisa dipakai dengan `append`.

## Backing array dan salinan

Menyalin sebuah slice dengan `t := s` hanya menyalin deskripsi tampilan, bukan elemen. `s` dan `t` bisa menunjuk ke elemen yang sama (*aliasing*). Ini berguna jika perubahan memang perlu terlihat oleh kedua pemakai; jika tidak, buat tujuan baru dengan `make([]int, len(s))` lalu `copy(tujuan, s)`. `copy` menyalin sebanyak panjang terkecil dari sumber dan tujuan, bukan sebanyak kapasitas tujuan. Untuk elemen `int`, hasil salinan ini independen.

## Append dan biaya amortisasi

`append(s, nilai)` mengembalikan slice dengan panjang baru, jadi simpan hasilnya, misalnya `s = append(s, nilai)`. Jika kapasitas cukup, `append` memakai penyimpanan lama dan menulis ke slot berikutnya; tulisan itu bisa terlihat oleh slice lain yang mencakup slot tersebut. Jika kapasitas kurang, Go mengalokasikan backing array baru dan menyalin elemen yang sudah ada. Jangan mengasumsikan berapa kapasitas baru yang dipilih Go.

*Dynamic array* menjaga panjang logis terpisah dari kapasitas penyimpanan. Bila strategi pertumbuhannya menggandakan kapasitas saat penuh, panjang data yang disalin pada resize berturut-turut adalah `1, 2, 4, 8, ...`. Jumlah salinan setelah `n` penambahan tetap `O(n)`: jumlah deret itu kurang dari dua kali penyalinan terbesar, dan penyalinan terbesar tidak melebihi `n`. Satu append yang memicu resize bisa `O(n)`, tetapi biaya per append sepanjang rangkaian adalah `O(1)` amortized. Ini bukan rata-rata atas input acak.

Di latihan `DynamicArray`, `type DynamicArray struct { ... }` mendefinisikan tipe dengan field `data` dan `size`. `len(data)` menyatakan jumlah slot penyimpanan; hanya indeks sebelum `size` yang berisi elemen logis. `*DynamicArray` adalah pointer ke struct. Pada `func (a *DynamicArray) Append(...)`, `(a *DynamicArray)` adalah *receiver*: metode dapat mengubah struct yang sama lintas panggilan. `NewDynamicArray` adalah fungsi biasa yang menyiapkan keadaan awal. `Get` dan latihan `Max` memakai dua nilai balik, `(int, bool)`, agar angka `0` yang sah dapat dibedakan dari kondisi tanpa hasil.

## Geser, resize, dan rotasi

1. **Sisip.** Dari `[10, 20, 30]`, buka satu slot di ujung, lalu geser suffix `20, 30` satu posisi ke kanan (mulai dari kanan jika digeser manual). Tulis `15` pada indeks `1`: `[10, 15, 20, 30]`.
2. **Hapus.** Untuk menghapus `20` pada indeks `2` sambil mempertahankan urutan, geser `30` ke kiri lalu pendekkan panjang logis: `[10, 15, 30]`.
3. **Resize.** Geser mengubah posisi elemen. Resize hanya menyiapkan penyimpanan baru: jika panjang logis dan kapasitas sama-sama 2, latihan `DynamicArray` meminta 4 slot baru, dengan dua nilai lama tetap berada di indeks yang sama sebelum penambahan berikutnya. Penggandaan ini kontrak latihan, bukan janji `append` Go.
4. **Rotasi.** Satu langkah ke kanan memindahkan elemen terakhir ke awal. Pada `[1, 2, 3]`, jejaknya `[3, 1, 2] → [2, 3, 1] → [1, 2, 3]`. Setelah `len(nums)` langkah susunan kembali semula, jadi 4 langkah pada contoh ini setara dengan 1. Cek kosong sebelum memakai `%` (sisa pembagian) karena pembagi 0 menyebabkan panic.

## Tabel kompleksitas

`n` adalah panjang logis; `i` adalah indeks posisi operasi yang valid.

| Operasi | Waktu | Alasan |
| --- | --- | --- |
| Baca atau tulis satu indeks | `O(1)` | Posisi bisa dijangkau langsung. |
| Pindai semua elemen atau salin `n` elemen | `O(n)` | Setiap elemen dikunjungi sekali. |
| Sisip di indeks `i` tanpa resize | `O(1 + n - i)` | Geser suffix agar urutan tetap. |
| Hapus di indeks `i` tanpa resize | `O(n - i)` | Geser elemen setelah `i` lalu pendekkan panjang. |
| Append dengan kapasitas cukup | `O(1)` | Tulis ke satu slot berikutnya. |
| Append saat kapasitas penuh | `O(n)` | Alokasi baru dan salin elemen lama. |
| Append dengan penggandaan kapasitas | `O(1)` amortized | Biaya resize tersebar pada banyak penambahan. |

Dynamic array dengan penggandaan dan tanpa penghapusan memakai ruang `O(n)` untuk `n ≥ 1`. Salinan independen berisi `n` elemen juga menambah `O(n)` ruang; jika salinan dikembalikan sebagai hasil, hitung sebagai ruang keluaran.

## Contoh program

### 01 — Array dan slice

[Sumber `main.go`](contoh/01-array-dan-slice/main.go)

```sh
go run ./level-1/unit-02-array-dynamic-array/contoh/01-array-dan-slice
```

```text
array: [99 20 30]
len slice: 2
cap slice: 3
```

`bagian := angka[:2]` tidak menyalin elemen. `bagian[0] = 99` menulis ke posisi yang sama dengan `angka[0]`. Setelah perubahan, array memuat `99`, tetapi slice tetap memiliki panjang 2 dan kapasitas 3.

### 02 — Append dan salinan

[Sumber `main.go`](contoh/02-append-dan-salinan/main.go)

```sh
go run ./level-1/unit-02-array-dynamic-array/contoh/02-append-dan-salinan
```

```text
kapasitas awal: 2
panjang setelah append: 3
asli: [10 20 30]
salinan: [99 20 30]
```

`make([]int, 2, 2)` membuat dua elemen awal bernilai nol dan kapasitas tepat 2. Setelah kedua elemen diisi, `append` menambah `30`; tiga elemen tidak muat dalam penyimpanan semula. Program mencetak panjang baru, bukan menebak kapasitas barunya. Setelah `copy` ke slice baru, mengubah indeks pertama pada salinan tidak mengubah `asli`. Gunakan [jejak geser, resize, dan rotasi](#geser-resize-dan-rotasi) untuk membedakan perubahan posisi dari penggantian backing array.

## Kesalahan umum

- Memakai `cap` sebagai batas indeks; yang menentukan indeks valid adalah `len` (atau `size` untuk elemen logis `DynamicArray`).
- Menganggap dua variabel slice selalu menyimpan elemen yang berbeda.
- Menyalin ke `make([]int, 0, n)` tanpa memperpanjang slice; panjang tujuan nol, jadi `copy` tidak menyalin elemen.
- Menganggap setiap `append` berbiaya konstan, atau menganggap `append` bawaan selalu menggandakan kapasitas.
- Merotasi satu langkah sebanyak `k` kali tanpa memanfaatkan siklus, atau menghitung `k % len(nums)` sebelum memeriksa input kosong.

## Latihan

Urutan belajar: **01, 02, 03**. Isi hanya `jawaban.go` pada soal pilihanmu. Jelaskan biaya waktu dan ruang; tes memeriksa perilaku, bukan membuktikan Big O.

1. **Mudah** — [01 Nilai maksimum](latihan/01-nilai-maksimum/README.md): pemindaian satu kali dan penanganan slice kosong; baca [Array dan slice](#array-dan-slice).
2. **Menengah** — [02 Rotasi array](latihan/02-rotasi-array/README.md): siklus indeks dan hasil tanpa mutasi; baca [Geser, resize, dan rotasi](#geser-resize-dan-rotasi) dan [Backing array dan salinan](#backing-array-dan-salinan).
3. **Sulit** — [03 Dynamic array](latihan/03-dynamic-array/README.md): panjang logis, resize, dan batas indeks; baca [Append dan biaya amortisasi](#append-dan-biaya-amortisasi), [Array dan slice](#array-dan-slice), dan [Geser, resize, dan rotasi](#geser-resize-dan-rotasi).

[Kembali ke peta belajar](../../README.md#peta-belajar)
