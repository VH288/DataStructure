# Unit 08 — Prefix Sum

## Tujuan belajar

- Menyimpan jumlah kumulatif dengan sentinel nol.
- Menjawab query rentang inklusif tanpa menjumlahkan ulang elemennya.
- Menggunakan frekuensi prefix untuk menghitung subarray, termasuk saat ada nilai negatif.
- Memperluas ide yang sama untuk query persegi panjang pada matriks.

## Prasyarat

- [Level 1, Unit 01 — Big O](../../level-1/unit-01-big-o/README.md): biaya waktu, ruang tambahan, dan ruang output.
- [Level 1, Unit 02 — Array & Dynamic Array](../../level-1/unit-02-array-dynamic-array/README.md): slice dan indeks berbasis nol.
- [Level 1, Unit 04 — Hash Map & Hash Set](../../level-1/unit-04-hash-map-hash-set/README.md): map frekuensi.
- [Level 2, Unit 07 — Sliding Window](../unit-07-sliding-window/README.md): penjumlahan potongan kontigu dan batas aturan geser.

## Teori

### Sentinel dan batas range

`prefix[k]` adalah jumlah **k elemen pertama**, yaitu `nums[:k]`. Untuk `n` elemen, siapkan `n+1` slot: `prefix[0] = 0` adalah jumlah potongan kosong sebelum elemen pertama (*sentinel*). Di Go, `make([]int, n+1)` sudah mengisi semua slot dengan nol. Saat membaca elemen `nums[i]`, jumlah yang menyertakannya masuk ke `prefix[i+1]`, bukan `prefix[i]`.

Query `[l,r]` menyertakan kedua ujung. `prefix[r+1]` mencakup elemen di indeks `r`, sedangkan `prefix[l]` mencakup tepat elemen sebelum `l`. Selisih `prefix[r+1] - prefix[l]` menyisakan jumlah yang diminta. Sentinel membuat aturan ini tetap berlaku jika `l = 0`; bila `l = r`, selisihnya tepat satu elemen. Dalam Go, query dapat disimpan sebagai `[2]int`: array dengan tepat dua koordinat, tidak seperti slice `[]int` yang panjangnya bisa berbeda-beda.

Prefix cocok ketika data tetap dan rentang query bisa melompat-lompat. Berbeda dengan sliding window, kita tidak perlu menggeser rentang sebelumnya. Jika satu elemen data diubah, prefix setelah elemen itu perlu diperbarui; untuk satu query pendek saja, menghitung langsung sering lebih murah daripada membuat tabel.

### Prefix dan frekuensi

Jika `i < j`, subarray `nums[i:j]` (akhir eksklusif) berjumlah `prefix[j] - prefix[i]`. Untuk target tertentu dan akhir `j`, semua awal yang cocok punya nilai `prefix[i] = prefix[j] - target`. Dua indeks prefix berbeda dapat bernilai sama, jadi simpan **jumlah kemunculan** dalam `map[int]int`, bukan sekadar keberadaan nilainya. Nilai kunci yang belum tercatat terbaca sebagai nol.

Masukkan prefix awal `0` agar subarray dari indeks `0` ikut terhitung. Ketika memeriksa akhir `j`, map hanya memuat prefix pada posisi sebelum `j`; jika prefix aktif dimasukkan terlalu dini, target `0` juga akan menghitung pasangan `i = j` (subarray kosong). Nilai negatif tidak perlu perlakuan khusus: persamaan selisih tetap benar walau nilai prefix tidak monoton.

### Sentinel pada matriks

Untuk matriks dengan `R` baris dan `C` kolom, `P[r][c]` menjumlahkan `r` baris pertama dan `c` kolom pertama. Ukuran tabel `P` adalah `(R+1) × (C+1)`, dengan baris dan kolom indeks `0` bernilai nol. `[][]int` adalah slice berisi slice; siapkan setiap barisnya agar bisa diindeks. Saat mengisi sel tabel, daerah atas dan kiri bertumpang tindih di pojok kiri atas. Kurangi irisan itu sekali sebelum menambah sel baru:

```text
P[i+1][j+1] = matrix[i][j] + P[i][j+1] + P[i+1][j] - P[i][j]
```

Untuk query dari `(r1,c1)` sampai `(r2,c2)` inklusif, mulai dari daerah hingga sudut kanan bawah. Kurangi pita atas dan pita kiri. Irisan pojok kiri atas terkurangi dua kali, jadi tambahkan kembali sekali (*inclusion-exclusion*):

```text
P[r2+1][c2+1] - P[r1][c2+1] - P[r2+1][c1] + P[r1][c1]
```

## Penelusuran manual

Untuk `[2,4,1,3]`, perhatikan bahwa indeks tabel berarti **panjang** prefix, bukan indeks elemen terakhir:

```text
k          0  1  2  3   4
prefix[k]  0  2  6  7  10
```

Rentang `1..3` berarti `4+1+3`: mulai dari `prefix[4] = 10`, lepas `prefix[1] = 2`, tersisa `8`. Untuk matriks `[[1,2],[3,4]]`, jumlah seluruhnya adalah `10`. Melepas pita atas berjumlah `3` menyisakan `7` pada baris kedua. Query sel kanan bawah saja melepas pita atas (`3`) dan kiri (`4`), lalu mengembalikan sel kiri atas (`1`): `10 - 3 - 4 + 1 = 4`.

## Kompleksitas operasi

`n` adalah panjang slice, `R × C` ukuran matriks bersel, dan `q` jumlah query. Big O mengukur pertumbuhan, bukan detik. Baris yang memakai map mengasumsikan operasi map rata-rata `O(1)`.

| Operasi | Waktu | Ruang tambahan |
| --- | --- | --- |
| Bangun prefix 1D | `O(n)` | `O(n)` untuk tabel |
| Jawab satu range setelah tabel tersedia | `O(1)` | `O(1)` |
| Hitung subarray dengan jumlah target | `O(n)` rata-rata | `O(n)` worst-case untuk map; cukup simpan satu jumlah berjalan |
| Bangun prefix 2D | `O(RC)` | `O(RC)` untuk tabel |
| Jawab satu submatriks setelah tabel tersedia | `O(1)` | `O(1)` |

Menyimpan `q` jawaban membutuhkan `O(q)` ruang output. Untuk query submatriks kosong, kembalikan hasil kosong langsung tanpa membangun tabel.

## Contoh

Jalankan dari [root proyek](../../README.md).

### 01 — Prefix dan range

[`main.go`](contoh/01-prefix-dan-range/main.go) mengisi prefix dari kiri ke kanan. Selisih dua slot menjawab query `1..3` tanpa memindai ulang tiga elemen di dalamnya.

```sh
go run ./level-2/unit-08-prefix-sum/contoh/01-prefix-dan-range
```

```text
prefix: [0 2 6 7 10]
jumlah range 1..3: 8
```

### 02 — Prefix dan frekuensi

[`main.go`](contoh/02-prefix-dan-frekuensi/main.go) hanya memeriksa satu akhir, yaitu setelah seluruh `[2,-2,3,-3]`, untuk target `0`. Prefix terdahulu `[0,2,0,3]` berisi dua `0`, pada posisi panjang `0` dan `2`. Prefix aktif juga `0`, jadi kedua awal itu cocok: seluruh slice dan `[3,-3]`. Nilai `2` pada output adalah **jumlah awal**, bukan indeks. Sesudah pemeriksaan, catat prefix aktif agar bisa menjadi awal bagi posisi berikutnya; frekuensinya menjadi `3`.

```sh
go run ./level-2/unit-08-prefix-sum/contoh/02-prefix-dan-frekuensi
```

```text
awal subarray yang cocok: 2
frekuensi prefix 0 setelah dicatat: 3
```

### 03 — Prefix dua dimensi

[`main.go`](contoh/03-prefix-dua-dimensi/main.go) membangun tabel bersentinel baris demi baris, lalu membaca empat sudut tabel untuk tiap query tetap. Di query kedua, `r1 = r2 = 1` membatasi hasil pada baris kedua.

```sh
go run ./level-2/unit-08-prefix-sum/contoh/03-prefix-dua-dimensi
```

```text
jumlah seluruh matriks: 10
jumlah baris kedua: 7
```

## Kesalahan umum

- Mengalokasikan hanya `n` slot atau menimpa `prefix[0]` dengan elemen pertama.
- Memakai `prefix[r]` untuk batas kanan inklusif, sehingga elemen `r` tidak ikut.
- Menggunakan set untuk prefix bernilai sama atau memasukkan prefix aktif sebelum lookup.
- Mengurangi pita atas dan kiri pada query matriks tanpa menambahkan kembali irisannya.

## Latihan

Urutan belajar: `01, 02, 04 (penguatan), 03`. Latihan `04` opsional bagi peserta.

| Latihan | Tingkat | Bekal |
| --- | --- | --- |
| [01 — Bangun prefix](latihan/01-bangun-prefix/README.md) | Mudah | [Sentinel dan batas range](#sentinel-dan-batas-range): bedakan indeks elemen dari panjang prefix. |
| [02 — Query range](latihan/02-query-range/README.md) | Menengah | [Contoh prefix dan range](#01--prefix-dan-range): pakai satu tabel untuk banyak query inklusif. |
| [04 — Query submatriks](latihan/04-query-submatriks/README.md) | **Menengah (penguatan)** | [Contoh prefix dua dimensi](#03--prefix-dua-dimensi) dan [sentinel matriks](#sentinel-pada-matriks): gunakan inclusion-exclusion pada empat sudut. |
| [03 — Hitung subarray](latihan/03-hitung-subarray/README.md) | **Sulit** | [Contoh prefix dan frekuensi](#02--prefix-dan-frekuensi): hitung awal yang cocok tanpa menyertakan prefix aktif. |
