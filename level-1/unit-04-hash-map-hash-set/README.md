# Unit 04 — Hash Map & Hash Set

## Tujuan belajar

- Gunakan map untuk menyimpan nilai berdasarkan kunci dan `comma-ok` untuk memeriksa apakah kunci ada.
- Gunakan set untuk melacak keanggotaan tanpa menyimpan nilai tambahan.
- Pisahkan urutan keluaran dari urutan iterasi map, lalu jelaskan biaya waktu dan ruangnya.

## Prasyarat

- [Unit 01 — Big O](../unit-01-big-o/README.md): bedakan biaya rata-rata, skenario terburuk, dan ruang tambahan.
- [Unit 02 — Array & Dynamic Array](../unit-02-array-dynamic-array/README.md): gunakan slice dan `append` untuk menyimpan urutan.
- [Unit 03 — String](../unit-03-string/README.md): gunakan `range` untuk membaca rune dari string.

## Teori

### Map dan comma-ok

Map menyimpan pasangan kunci–nilai. Berbeda dari indeks slice, kunci tidak harus berupa bilangan bulat berurutan: `map[string]int` bisa menyimpan skor berdasarkan nama dan `map[rune]int` bisa menyimpan frekuensi huruf. Tipe kunci harus bisa dibandingkan dengan `==`; misalnya `int`, `string`, dan `rune` bisa, tetapi slice tidak bisa.

Buat map yang bisa ditulis dengan `skor := make(map[string]int)`, atur nilai dengan `skor["Ayu"] = 0`, dan hapus dengan `delete(skor, "Ayu")`. Membaca kunci yang tidak ada menghasilkan nilai nol untuk tipe nilainya. Karena skor `0` bisa sah, gunakan `nilai, ada := skor["Ayu"]`: `ada` bernilai `true` hanya jika kuncinya tersimpan. `var skor map[string]int` menghasilkan map nil: pembacaan aman, tetapi penulisan akan panic sampai map diinisialisasi.

Hash map menghitung hash kunci untuk mempersempit lokasi pencarian. Dua kunci bisa bertabrakan (*collision*); map tetap membedakannya dengan membandingkan kunci. Pencarian, penyisipan, dan penghapusan biasanya berbiaya `O(1)` rata-rata untuk kunci berukuran tetap, bukan jaminan `O(1)` worst-case. Penambahan banyak entri juga bisa membuat penyimpanan map bertumbuh. Untuk kunci string, menghitung hash dan membandingkan kunci dapat bergantung pada panjangnya.

### Set dan urutan kemunculan

Set hanya menjawab apakah suatu nilai sudah menjadi anggota. Go tidak punya tipe set bawaan. Gunakan `map[int]struct{}`: `struct{}` adalah tipe struct kosong tanpa field; `struct{}{}` adalah nilainya. Tambahkan anggota dengan `set[x] = struct{}{}` dan cek dengan `_, ada := set[x]`. Tanda `_` membuang nilai karena yang dibutuhkan hanya status keanggotaannya. Set tetap memakai ruang untuk kunci dan struktur map.

`range` pada map tidak menjamin urutan. Jika hasil harus mengikuti kemunculan pertama, baca slice input dari kiri ke kanan dan simpan hasil dalam slice terpisah. Map dipakai untuk cek keanggotaan, bukan untuk menentukan urutan hasil.

## Penelusuran manual

### Complement sebelum insert

Untuk `target = 6` dan input `[3, 3]`, *complement* adalah nilai yang melengkapi nilai aktif agar jumlahnya sama dengan target: `6 - 3 = 3`.

| Indeks aktif | Complement | Hasil lookup | Tindakan |
| --- | --- | --- | --- |
| 0 | 3 | Belum ada | Simpan nilai 3 dengan indeks 0. |
| 1 | 3 | Ada di indeks 0 | Temukan pasangan `(0, 1)`. |

Cek complement sebelum memasukkan elemen aktif agar indeks yang sama tidak dipakai dua kali. `comma-ok` membedakan indeks 0 yang sah dari nilai nol karena kunci belum ada. Untuk aturan seri, simpan indeks **pertama** setiap nilai: memeriksa indeks kanan dari kiri ke kanan mendahulukan `j` terkecil, dan indeks pertama memberi `i` terkecil untuk `j` itu.

## Kompleksitas operasi

Big O mengukur pertumbuhan biaya, bukan detik. Di sini `n` adalah jumlah elemen, `u` jumlah nilai berbeda, dan `k` jumlah entri di map atau set.

| Operasi | Waktu | Ruang |
| --- | --- | --- |
| Lookup, tambah, atau hapus satu kunci berukuran tetap | `O(1)` rata-rata, bukan jaminan worst-case | `O(k)` untuk seluruh map atau set |
| Hitung frekuensi `n` nilai | `O(n)` rata-rata | `O(u)` untuk map hasil |
| Deduplikasi `n` nilai dengan urutan tetap | `O(n)` rata-rata | `O(u)` ruang kerja untuk set dan `O(u)` untuk hasil |

## Contoh

Jalankan perintah berikut dari [root proyek](../../README.md).

### 01 — Frekuensi

[`main.go`](contoh/01-frekuensi/main.go) membaca rune `"banana"` dengan `range`. Untuk rune baru, pembacaan `frekuensi[r]` memberi `0`, sehingga `frekuensi[r]++` mencatat kemunculan pertama sebagai `1`. Loop kedua membaca `"abn"` agar pencetakan mengikuti urutan `a`, `b`, `n`, bukan urutan map.

```sh
go run ./level-1/unit-04-hash-map-hash-set/contoh/01-frekuensi
```

```text
a: 3
b: 1
n: 2
```

### 02 — Deduplikasi

[`main.go`](contoh/02-deduplikasi/main.go) membaca `[3, 1, 3, 2, 1]` dari kiri ke kanan. Saat suatu nilai belum ada di set, program menandainya dan menambahkannya ke slice hasil. Kemunculan kedua `3` dan `1` dilewati, sehingga urutan awal tetap terlihat.

```sh
go run ./level-1/unit-04-hash-map-hash-set/contoh/02-deduplikasi
```

```text
[3 1 2]
```

## Kesalahan umum

- Menulis ke map nil, atau memakai nilai `0` untuk menebak apakah kunci ada.
- Mengandalkan `range` pada map untuk mengurutkan hasil.
- Menganggap map menjamin waktu konstan untuk setiap operasi atau tidak memakai ruang tambahan.
- Memasukkan indeks aktif sebelum lookup complement, atau menimpa indeks pertama dengan duplikat yang lebih akhir.

## Latihan

Urutan belajar: `01`, `02`, `03`.

| Latihan | Tingkat | Bekal |
| --- | --- | --- |
| [01 — Frekuensi angka](latihan/01-frekuensi-angka/README.md) | Mudah | Nilai nol pada [contoh frekuensi](#01--frekuensi). |
| [02 — Elemen unik](latihan/02-elemen-unik/README.md) | Menengah | Keanggotaan dan [urutan kemunculan](#set-dan-urutan-kemunculan). |
| [03 — Two Sum](latihan/03-two-sum/README.md) | **Sulit** | Lookup, indeks 0, dan aturan seri pada [jejak complement](#complement-sebelum-insert). |
