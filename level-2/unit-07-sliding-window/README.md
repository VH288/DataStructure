# Unit 07 — Sliding Window

## Tujuan belajar

- Membedakan jendela berukuran tetap dan jendela berukuran variabel.
- Memperbarui jumlah atau frekuensi ketika batas jendela bergerak, tanpa menghitung ulang seluruh isinya.
- Menjelaskan invariant jendela, alasan waktu linear, dan kapan aturan geser tidak berlaku.

## Prasyarat

- [Level 1, Unit 01 — Big O](../../level-1/unit-01-big-o/README.md): waktu dan ruang tambahan.
- [Level 1, Unit 02 — Array & Dynamic Array](../../level-1/unit-02-array-dynamic-array/README.md): indeks dan batas slice.
- [Level 1, Unit 03 — String](../../level-1/unit-03-string/README.md): byte, UTF-8, dan rune.
- [Level 1, Unit 04 — Hash Map & Hash Set](../../level-1/unit-04-hash-map-hash-set/README.md): map frekuensi.
- [Level 2, Unit 06 — Two Pointers](../unit-06-two-pointers/README.md): invariant dan pemindaian searah.

## Teori

### Jendela berukuran tetap

*Sliding window* memelihara informasi tentang potongan **kontigu**: semua elemen di antara dua batas ikut menjadi anggota. Di unit ini `kiri` dan `kanan` menunjuk elemen pertama dan terakhir, sehingga panjang jendela adalah `kanan-kiri+1`. Di Go, ekspresi slice memakai batas akhir eksklusif, jadi potongannya ditulis `data[kiri:kanan+1]`.

Jika ukuran harus selalu `k`, hitung informasi dari `k` elemen pertama. Setelah bergeser satu posisi, hanya dua elemen yang berubah keanggotaannya: yang paling kiri keluar, satu elemen baru masuk dari kanan. Untuk jumlah, kurangi nilai yang keluar dan tambah nilai yang masuk. Invariant setelah setiap geseran: jumlah yang dicatat adalah jumlah tepat `k` elemen di jendela aktif. Ini berlaku juga untuk bilangan negatif.

### Jendela berukuran variabel

Majukan `kanan` untuk memasukkan elemen baru. Jika perlu, majukan `kiri` satu langkah setiap kali untuk melepas elemen terlama. Jangan melompati pembaruan state: setiap perpindahan harus diikuti perubahan jumlah atau frekuensi yang sesuai. Pada string, `[]rune(s)` membuat indeks menunjuk rune, bukan byte UTF-8. Perbandingan peka huruf besar-kecil dan tanpa normalisasi Unicode; satu rune belum tentu satu karakter visual.

`map[rune]int` menyimpan banyaknya kemunculan setiap rune. Kunci yang belum ada terbaca sebagai nol; `delete(freq, c)` membuang kunci yang hitungannya kembali ke nol. Invariant-nya: hitungan dalam map sama dengan isi jendela aktif. Kapan jendela disusutkan bergantung pada tujuan:

- **Cari jendela terpanjang tanpa pengulangan:** penambahan satu rune bisa membuat rune itu berulang. Susutkan saat jendela **tidak valid**, lalu ukur panjangnya setelah duplikat hilang. Menghapus rune dari jendela tanpa duplikat tidak akan menciptakan duplikat.
- **Cari jendela terpendek yang mencakup kebutuhan:** rune yang berlebih boleh ada, tetapi tiap rune target harus muncul setidaknya sebanyak yang diminta. Saat jendela **valid**, catat kandidat sebelum menyusutkannya. Batas kiri yang lebih jauh bisa memberi kandidat lebih pendek, sampai pelepasan berikutnya membuat kebutuhan tidak terpenuhi.

### Kapan aturan geser gagal

Aturan berbasis jumlah pada jendela variabel sering mengandalkan sifat monoton: untuk nilai nonnegatif, melepas elemen tidak bisa menaikkan jumlah. Dengan angka negatif, aturan itu tidak berlaku. Misalnya, cari potongan terpendek dengan jumlah minimal `3` dari `[1,-1,3]`. Jendela penuh berjumlah `3`; melepas `1` menyisakan `[-1,3]` dengan jumlah `2`. Jika berhenti menyusut begitu jumlah di bawah `3`, kita melewatkan `[3]`: melepas `-1` justru menaikkan jumlah. Ini bukan masalah pada jendela tetap, yang pergeserannya ditentukan oleh ukuran, bukan oleh jumlah.

## Penelusuran manual

### Jumlah dan perubahan frekuensi

Untuk `[2,1,5,1,3]` dengan `k=3`:

```text
[2 1 5] 1 3      jumlah 8
 2 [1 5 1] 3     jumlah 8 - 2 + 1 = 7
 2 1 [5 1 3]     jumlah 7 - 1 + 3 = 9
```

Untuk rune `"abca"`, sebelum `a` terakhir masuk, jendela `"abc"` memiliki frekuensi `a:1, b:1, c:1`. Setelah `a` masuk, frekuensi `a` menjadi `2`. Lepas `a` di kiri (indeks `0`): frekuensi turun ke `1`, `kiri` menjadi `1`, dan jendela `"bca"` kembali unik.

## Kompleksitas operasi

`n` adalah panjang slice, `r` jumlah rune sumber, `t` jumlah rune target, dan `u` jumlah rune berbeda dalam sumber. Big O mengukur pertumbuhan, bukan detik; waktu pemindaian yang memakai map mengasumsikan operasi map rata-rata `O(1)`.

| Operasi | Waktu | Ruang tambahan |
| --- | --- | --- |
| Jumlah awal jendela ukuran `k` | `O(k)` | `O(1)` |
| Geser satu jendela jumlah berukuran tetap | `O(1)` | `O(1)` |
| Maksimum jumlah untuk semua jendela ukuran `k` | `O(n)` | `O(1)` |
| Panjang jendela unik terpanjang | `O(r)` | `O(u)` dengan `range` dan map posisi terakhir; `O(r)` bila menyimpan `[]rune` untuk melepas rune di kiri seperti pada demo |
| Cari jendela terpendek yang mencakup target | `O(r+t)` | `O(r+t)` dengan representasi rune dan map |

Walaupun ada loop susut di dalam loop perluas, `kanan` dan `kiri` tidak pernah mundur. Masing-masing bergerak paling banyak sepanjang input, sehingga total perpindahannya linear. Program demo menambahkan biaya mencetak jejak; analisis di atas membahas pemindaian.

## Contoh

Jalankan dari [root proyek](../../README.md).

### 01 — Window tetap

[`main.go`](contoh/01-window-tetap/main.go) menjumlahkan tiga elemen pertama, lalu menukar kontribusi satu elemen keluar dengan satu elemen masuk untuk setiap geseran. Maksimum dimulai dari jumlah jendela pertama, bukan dari nol: jika semua jumlah negatif, nol bukan kandidat yang sah.

```sh
go run ./level-2/unit-07-sliding-window/contoh/01-window-tetap
```

```text
jumlah window: 8
jumlah window: 7
jumlah window: 9
maksimum: 9
```

### 02 — Window unik

[`main.go`](contoh/02-window-unik/main.go) memakai `[]rune` agar rune di kiri bisa diakses langsung. Jejak menampilkan frekuensi rune yang baru masuk **sebelum** penyusutan, lalu `kiri` dan panjang **setelah** jendela kembali unik. Pada `kanan=6`, membuang `a` saja tidak cukup: `kiri` harus melewati `b` lama di indeks `4`.

Jika yang dibutuhkan hanya panjang, ada cara menghindari penyimpanan `[]rune`: pakai `range` untuk membaca rune, simpan posisi rune terakhir tiap nilai, dan hitung indeks rune sendiri. Indeks yang diberikan `range` atas string adalah indeks **byte**. Posisi terakhir yang sudah di luar jendela tidak boleh menarik batas kiri mundur.

```sh
go run ./level-2/unit-07-sliding-window/contoh/02-window-unik
```

```text
kanan=0 masuk=a frekuensi=1 -> kiri=0 panjang=1
kanan=1 masuk=b frekuensi=1 -> kiri=0 panjang=2
kanan=2 masuk=c frekuensi=1 -> kiri=0 panjang=3
kanan=3 masuk=a frekuensi=2 -> kiri=1 panjang=3
kanan=4 masuk=b frekuensi=2 -> kiri=2 panjang=3
kanan=5 masuk=c frekuensi=2 -> kiri=3 panjang=3
kanan=6 masuk=b frekuensi=2 -> kiri=5 panjang=2
kanan=7 masuk=b frekuensi=2 -> kiri=7 panjang=1
panjang maksimum: 3
```

### 03 — Frekuensi kebutuhan

[`main.go`](contoh/03-frekuensi-kebutuhan/main.go) hanya mendemonstrasikan satu perpindahan untuk kebutuhan `AAB`. Ada dua **jenis** rune yang perlu dipenuhi (`A` dan `B`), tetapi `A` harus muncul dua kali (*multiplicity*). `ABA` memenuhi keduanya. Setelah `A` di kiri dilepas, `BA` masih memiliki kedua jenis rune, tetapi `A` turun dari `2` ke `1`, sehingga hanya satu jenis yang terpenuhi.

Penghitung jenis terpenuhi bertambah hanya ketika frekuensi naik dari di bawah kebutuhan ke tepat kebutuhan, dan berkurang hanya ketika turun dari tepat kebutuhan ke di bawahnya. Frekuensi yang tetap di atas atau sama dengan kebutuhan tidak mengubah status. Dengan penghitung ini, validitas bisa diperiksa tanpa memindai ulang map. Dalam pencarian minimum, catat kandidat saat jendela valid, lalu susutkan dari kiri dan periksa lagi. Jika panjang seri, simpan awal terkecil. Demo ini tidak mencari jendela minimum.

```sh
go run ./level-2/unit-07-sliding-window/contoh/03-frekuensi-kebutuhan
```

```text
ABA: true
BA: false
```

## Kesalahan umum

- Mengurutkan data dahulu; itu mengubah potongan kontigu yang mungkin dipilih.
- Memulai maksimum jumlah dari `0` atau mencoba membentuk jendela pertama saat ukuran tidak valid.
- Menghitung panjang rune dari selisih indeks byte atau mencampur batas kanan inklusif dengan sintaks slice yang eksklusif.
- Menghitung rune target dengan set, sehingga kebutuhan `AAB` keliru dianggap sama dengan `AB`.
- Menjalankan aturan susut berbasis jumlah tanpa memeriksa asumsi tentang bilangan negatif.

## Latihan

Urutan belajar: `01`, `02`, `03`.

| Latihan | Tingkat | Bekal |
| --- | --- | --- |
| [01 — Jumlah window maksimum](latihan/01-jumlah-window-maksimum/README.md) | Mudah | [Jendela tetap](#jendela-berukuran-tetap) dan [jejak jumlah](#jumlah-dan-perubahan-frekuensi): perbarui jumlah dari dua elemen yang berubah. |
| [02 — Substring unik](latihan/02-substring-unik/README.md) | Menengah | [Jendela variabel](#jendela-berukuran-variabel) dan [contoh window unik](#02--window-unik): jaga keunikan dan bedakan indeks byte dari posisi rune. |
| [03 — Window minimum](latihan/03-window-minimum/README.md) | **Sulit** | [Contoh frekuensi kebutuhan](#03--frekuensi-kebutuhan): lacak kapan tiap jenis rune terpenuhi dan bandingkan kandidat sebelum menyusutkan jendela. |
