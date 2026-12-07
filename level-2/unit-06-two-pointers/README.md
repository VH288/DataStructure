# Unit 06 — Two Pointers

## Tujuan belajar

- Memilih dua indeks yang bergerak dari kedua ujung atau searah.
- Menjelaskan invariant: apa yang tetap benar ketika indeks bergerak.
- Membedakan satu pemindaian linear dari pengulangan pemindaian untuk setiap indeks tetap.

## Prasyarat

- [Level 1, Unit 01 — Big O](../../level-1/unit-01-big-o/README.md): menghitung biaya waktu dan ruang.
- [Level 1, Unit 02 — Array & Dynamic Array](../../level-1/unit-02-array-dynamic-array/README.md): indeks slice, backing array, dan salinan.
- [Level 1, Unit 03 — String](../../level-1/unit-03-string/README.md): byte, UTF-8, dan rune.
- [Level 1, Unit 08 — Sorting & Searching](../../level-1/unit-08-sorting-searching/README.md): data terurut dan mutasi saat sorting.

## Teori

### Pemindaian dari kedua ujung

Dalam pola *two pointers*, “pointer” berarti indeks seperti `left` dan `right`, bukan pointer Go bertipe `*T`. Mulailah dari `left = 0` dan `right = len(nums)-1`. Gunakan `left < right` saat memerlukan dua posisi berbeda; pada slice kosong, kondisi itu langsung salah sehingga tidak ada akses indeks.

Untuk mencari pasangan berjumlah `target` dalam slice ascending, pertahankan invariant: jika ada pasangan yang belum ditemukan, kedua indeksnya masih di wilayah `left..right`. Jika jumlah kedua ujung terlalu kecil, `nums[left]` dipasangkan dengan elemen mana pun yang tersisa tetap terlalu kecil, karena `nums[right]` adalah yang terbesar di wilayah itu. Maka aman memajukan `left`. Jika jumlah terlalu besar, alasan simetris membolehkan memundurkan `right`. Tanpa urutan ascending, kesimpulan ini tidak berlaku.

Pemindaian dari ujung tidak selalu membutuhkan sorting. Pada palindrom, posisi yang dicocokkan memang pasangannya dari ujung lain. Pada data ascending yang memuat angka negatif, nilai asli dan nilai kuadrat tidak punya urutan yang sama: kuadrat terbesar di wilayah tersisa berasal dari ujung dengan nilai mutlak terbesar. Invariant untuk menyusun hasil bisa dinyatakan sebagai “bagian paling kanan dari hasil sudah berisi kuadrat terbesar dalam urutan yang benar”.

### Pemindaian searah

Dua indeks juga bisa bergerak ke kanan dengan tugas berbeda. `read` membaca elemen berikutnya, sedangkan `write` menunjuk slot berikutnya yang boleh diisi. Bagian sebelum `write` adalah prefiks yang sudah selesai. Pada slice ascending, nilai duplikat berdampingan, sehingga keputusan menyimpan elemen baru cukup membandingkannya dengan nilai terakhir yang disimpan. Menulis tidak boleh menimpa bagian input yang belum dibaca.

## Penelusuran manual

### Read/write dan satu indeks tetap

Pada `[1,1,2]`, `1` pertama sudah tersimpan di indeks `0`, jadi `write` berada di `1`. Ketika `read` membaca `1` kedua, prefiks tetap `[1]` dan hanya `read` maju. Ketika `read` mencapai `2`, tempatkan `2` pada indeks `1` lalu majukan `write` ke `2`. Hasil yang relevan adalah prefiks `[1,2]`; isi setelahnya tidak dipakai.

Pada `[-2,-1,0,1,2]`, tetapkan indeks pertama dengan nilai `-2`. Sekarang cari pasangan bernilai total `2` di sebelah kanannya. Ujung `-1` dan `2` berjumlah `1`, terlalu kecil, sehingga ujung kiri maju. Ujung `0` dan `2` berjumlah `2`, melengkapi `[-2,0,2]`. Untuk 3Sum, melewati nilai duplikat berarti menggeser indeks agar triplet nilai yang sama tidak dicatat ulang, bukan menghapus elemen. Kemunculan dari nilai yang sama masih bisa dipakai bersama jika indeksnya berbeda.

## Kompleksitas operasi

`n` adalah panjang slice dan `r` adalah jumlah rune. Big O mengukur pertumbuhan biaya, bukan detik. Angka di bawah adalah batas worst-case untuk pola yang dibahas.

| Operasi | Waktu | Ruang tambahan |
| --- | --- | --- |
| Cari satu pasangan dalam slice terurut | `O(n)` | `O(1)` |
| Periksa palindrom dengan `[]rune` | `O(r)` | `O(r)` untuk representasi rune |
| Susun kuadrat ascending | `O(n)` | `O(n)` untuk hasil, `O(1)` di luar hasil |
| Padatkan nilai unik pada slice terurut | `O(n)` | `O(1)` |
| 3Sum: salin, urutkan, lalu pindai per indeks tetap | `O(n²)` | `O(n)` di luar hasil |

Dalam satu pemindaian dari dua ujung, setiap langkah memperpendek wilayah setidaknya satu posisi. Jumlah langkah dibatasi `n`, bukan `n²`. Pada 3Sum pemindaian dimulai kembali untuk setiap indeks tetap; pengulangan itulah yang membuat biayanya kuadratik. Mengurutkan salinan terlebih dahulu menambah `O(n log n)` waktu.

## Contoh

Jalankan dari [root proyek](../../README.md).

### 01 — Pasangan terurut

[`main.go`](contoh/01-pasangan-terurut/main.go) membandingkan jumlah kedua ujung dengan `10`. Untuk `[1,2,4,6,9]`, ujung pertama yang diperiksa langsung cocok. Pemilihan ujung yang digeser saat jumlah tidak cocok menggunakan invariant [pemindaian dari kedua ujung](#pemindaian-dari-kedua-ujung).

```sh
go run ./level-2/unit-06-two-pointers/contoh/01-pasangan-terurut
```

```text
1 9
```

### 02 — Palindrom

[`main.go`](contoh/02-palindrom/main.go) mengubah string menjadi `[]rune` agar indeks menunjuk rune, bukan byte UTF-8. Bandingkan rune pada kedua ujung tanpa membalik atau mengurutkan string. Jika berbeda, langsung kembalikan `false`. Jika semua pasangan cocok sampai bertemu atau berpapasan, kembalikan `true`. Perbandingan peka huruf besar-kecil, tanpa normalisasi Unicode; satu rune belum tentu satu karakter visual.

```sh
go run ./level-2/unit-06-two-pointers/contoh/02-palindrom
```

```text
katak true
Go false
```

## Kesalahan umum

- Memajukan indeks yang salah karena mengandalkan sifat terurut pada data yang belum terurut.
- Menganggap menguadratkan angka satu per satu akan mempertahankan urutannya, walau input memuat angka negatif.
- Membaca seluruh slice setelah pemadatan, padahal hanya prefiks sepanjang nilai balik yang berlaku.
- Mengurutkan input langsung untuk 3Sum, atau membuang nilai duplikat sebelum mencari triplet sehingga kehilangan kombinasi yang memakai beberapa kemunculan.
- Menghitung jumlah loop dari bentuk kode saja. Hitung berapa kali indeks bergerak dan kapan posisinya direset.

## Latihan

Urutan belajar: `01`, `02`, `03`.

| Latihan | Tingkat | Bekal |
| --- | --- | --- |
| [01 — Kuadrat terurut](latihan/01-kuadrat-terurut/README.md) | Mudah | [Pemindaian dari kedua ujung](#pemindaian-dari-kedua-ujung): manfaatkan letak kuadrat terbesar yang tersisa. |
| [02 — Hapus duplikat](latihan/02-hapus-duplikat/README.md) | Menengah | [Jejak read/write](#readwrite-dan-satu-indeks-tetap): padatkan nilai unik ke prefiks yang sama. |
| [03 — Three Sum](latihan/03-three-sum/README.md) | **Sulit** | [Jejak satu indeks tetap](#readwrite-dan-satu-indeks-tetap) dan [pencarian pasangan pada data terurut](#pemindaian-dari-kedua-ujung): sempitkan kandidat dan hindari triplet nilai berulang. |
