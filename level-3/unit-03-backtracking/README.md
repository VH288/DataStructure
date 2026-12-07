# Level 3 · Unit 03 — Backtracking

[Peta belajar](../../README.md)

## Tujuan belajar

- Tentukan apa yang diwakili satu simpul pencarian dan kapan isinya menjadi hasil.
- Telusuri pilihan secara berurutan, lalu pulihkan jalur agar cabang berikutnya mulai dari keadaan yang benar.
- Bedakan cabang yang mustahil selesai dari cabang yang hanya mengulang hasil lain.

## Prasyarat

- [Recursion](../../level-1/unit-07-recursion/README.md): pemanggilan, kondisi berhenti, dan kembali ke pemanggil.
- [Array & Dynamic Array](../../level-1/unit-02-array-dynamic-array/README.md): dua slice dapat memakai array penyimpanan yang sama.
- [Depth-First Search](../../level-2/unit-05-dfs/README.md): mengunjungi satu cabang sampai selesai sebelum mencoba saudaranya.

## Pohon pilihan

Dalam DFS pada graf, simpul bisa berupa satu lokasi. Dalam *backtracking*, simpul pohon pencarian adalah **rangkaian pilihan sejauh ini**. Dua jalur yang tiba di lokasi yang sama belum tentu mewakili jawaban yang sama. Pohon tidak perlu dibuat sebagai struktur data: satu panggilan rekursif mewakili satu simpul, dan loop menentukan urutan anaknya.

Misalkan kita ingin memilih dua nomor berbeda dari `1, 2, 3, 4`, tanpa membedakan urutan. Sesudah memilih `1`, coba `2` dan simpan `[1,2]`. Saat panggilan itu kembali, jalur harus kembali menjadi `[1]`, **bukan** `[]`: hanya pilihan terakhir yang dibatalkan. Sekarang `3` boleh menempati slot yang tadi berisi `2`. Setiap cabang hanya menawarkan nomor yang lebih besar dari nomor terakhir, sehingga `[2,1]` tidak mengulang `[1,2]`.

```text
[]
├─ [1] ─ [1,2], [1,3], [1,4]
├─ [2] ─ [2,3], [2,4]
└─ [3] ─ [3,4]
```

**Kapan menyimpan?** Untuk kombinasi ukuran tetap, hanya jalur yang sudah penuh yang menjadi hasil. Untuk semua subset, setiap simpul adalah hasil, termasuk akar kosong. Itu berbeda dari tidak ada solusi: `[[]]` memuat satu pilihan kosong, sedangkan `[]` tidak memuat pilihan apa pun.

**Apa yang disalin?** Dalam Go, `jalur[:len(jalur)-1]` memendekkan slice tanpa menyalin elemennya. `append` berikutnya dapat menimpa slot lama. Menyimpan `jalur` langsung ke daftar hasil hanya menyalin deskripsi slice; jawaban lama bisa berubah dari `[1,2]` menjadi `[1,3]`. Untuk baris berisi `int`, `slices.Clone(jalur)` dari pustaka standar cukup untuk menyimpan isinya secara independen. Jalur kerja tetap bisa dipakai ulang.

## Penelusuran manual

### Pruning ratu dan duplikat per kedalaman

*Pruning* berarti tidak meneruskan cabang karena kita tahu tidak ada jawaban baru yang dapat diperoleh di bawahnya. Alasan untuk memangkas harus tetap benar untuk **semua** kelanjutan cabang.

- **Konflik ratu.** Tempatkan ratu pertama di `(0,1)`. Pada baris `1`, kolom `1` sudah terpakai. Kolom `2` berbeda, tetapi `(0,1)` dan `(1,2)` sama-sama memiliki `baris−kolom = −1`: keduanya satu diagonal. Kolom `0` juga tidak aman karena `(1,0)` dan `(0,1)` sama-sama memiliki `baris+kolom = 1`. Menambah ratu pada baris lain tidak akan menghilangkan konflik. Pada papan ukuran 4, kolom `3` masih layak dicoba. Saat mundur, lepaskan hanya tanda milik ratu yang baru dicabut.
- **Duplikat permutasi.** Urutkan salinan nilai, lalu bayangkan dua angka `1` diberi label: `[1a,1b,2]`. Di akar, memulai cabang dengan `1b` ketika `1a` belum dipakai hanya mengulang semua urutan nilai dari cabang `1a`; lewati cabang saudara itu. Namun setelah memilih `1a`, `1b` **boleh** dipilih pada posisi berikutnya: tanpa itu hasil `[1,1,2]` hilang. Label membedakan indeks untuk penelusuran, bukan nilai dalam jawaban. Ini bukan larangan global memakai nilai yang sama dua kali.

## Kompleksitas

Biaya waktu bergantung pada banyaknya cabang yang dicoba **dan** banyaknya data yang ditulis. Big O menyatakan pertumbuhan, bukan durasi dalam detik. Batas atas berikut mencakup penulisan hasil; ruang kerja tidak memasukkan hasil yang dikembalikan.

| Pekerjaan | Waktu | Ruang kerja |
| --- | --- | --- |
| Simpan satu jalur berisi `k` angka | O(k) untuk menyalin | O(1) di luar salinan hasil O(k) |
| Semua subset dari `n` nilai unik | O(n·2ⁿ); ada 2ⁿ subset | O(n) jalur dan stack |
| Permutasi unik dari `n` nilai | O(n·n!) pada kasus terburuk (semua berbeda) | O(n) salinan input, tanda, jalur, dan stack |
| N-Queens dengan cek konflik O(1) | O(n!·n²) batas atas; tiap papan hasil menulis n² karakter | O(n) posisi, tanda kolom/diagonal, dan stack |

## Contoh

### 01 — Kombinasi k elemen

[Lihat `main.go`](contoh/01-kombinasi-k-elemen/main.go). Jalankan dari root:

```sh
go run ./level-3/unit-03-backtracking/contoh/01-kombinasi-k-elemen
```

```text
[[1 2] [1 3] [1 4] [2 3] [2 4] [3 4]]
```

`jelajahi` adalah fungsi lokal yang memakai `pilihan` dan `hasil` dari `main`. Variabel fungsi dideklarasikan sebelum diisi agar fungsinya bisa memanggil dirinya sendiri. Jika masih perlu `sisa` angka, memilih `nilai` memerlukan sedikitnya `sisa` angka tersedia dari `nilai` sampai `n`, termasuk keduanya. Di akar `sisa=2`, jadi kandidat terakhir adalah `3`, bukan `4`. Setelah `3` dipilih hanya perlu satu angka lagi, sehingga `4` sekarang boleh dipilih.

### 02 — Maze backtracking

[Lihat `main.go`](contoh/02-maze-backtracking/main.go). Jalankan dari root:

```sh
go run ./level-3/unit-03-backtracking/contoh/02-maze-backtracking
```

```text
[[0 0] [0 1] [1 1]]
[[0 0] [1 0] [1 1]]
```

Semua sel grid 2×2 terbuka. Setiap `[2]int` menyimpan pasangan `[baris, kolom]`. Dari kiri atas, coba **kanan, bawah, kiri, atas**; abaikan tetangga di luar grid atau yang sudah ada di jalur. Tujuan `(1,1)` pertama dicapai lewat `(0,1)`. Saat kembali, tanda aktif pada tujuan dan `(0,1)` dilepas, tetapi `(0,0)` masih aktif. Cabang bawah kini bisa mencapai tujuan yang sama lewat `(1,0)`. Jika tanda tujuan dibiarkan permanen seperti pada DFS untuk keterjangkauan, jalur kedua tidak tercetak. Program mencetak jalur langsung saat tiba, sehingga tidak perlu menyimpan salinannya.

## Kesalahan umum

- Menghentikan seluruh pencarian saat solusi pertama ditemukan, padahal yang diminta **semua** solusi.
- Memendekkan slice tetapi lupa melepas tanda indeks, sel, atau diagonal. Cabang saudara akan kehilangan pilihan yang sebetulnya sah.
- Mengurutkan input untuk semua soal. Subset harus mengikuti urutan **indeks input**; permutasi unik justru meminta urutan **nilai** leksikografis.

## Latihan

Urutan belajar: `01`, `02`, `03`.

1. [Subset](latihan/01-subset/README.md) — **Mudah**. Tentukan simpul mana yang harus disimpan dan kapan menyalin jalur: [pohon pilihan](#pohon-pilihan).
2. [Permutasi unik](latihan/02-permutasi-unik/README.md) — **Menengah**. Bedakan indeks aktif dari pilihan saudara bernilai sama: [jejak duplikat per kedalaman](#pruning-ratu-dan-duplikat-per-kedalaman).
3. [N-Queens](latihan/03-n-queens/README.md) — **Sulit**. Pangkas konflik kolom dan diagonal sebelum turun ke baris berikutnya: [jejak pruning ratu](#pruning-ratu-dan-duplikat-per-kedalaman).
