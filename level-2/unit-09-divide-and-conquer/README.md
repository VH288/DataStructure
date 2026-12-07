# Unit 09 — Divide and Conquer

## Tujuan belajar

- Membedakan tahap membagi, menyelesaikan, dan menggabungkan submasalah.
- Menelusuri merge sort dan menghitung biayanya lewat relasi rekurensi.
- Mengurangi pekerjaan dengan membagi eksponen atau menghitung inversi saat merge.

## Prasyarat

- [Level 1, Unit 01 — Big O](../../level-1/unit-01-big-o/README.md): pertumbuhan waktu dan biaya ruang.
- [Level 1, Unit 02 — Array & Dynamic Array](../../level-1/unit-02-array-dynamic-array/README.md): slice, backing array, dan salinan.
- [Level 1, Unit 07 — Recursion](../../level-1/unit-07-recursion/README.md): kasus dasar dan call stack.
- [Level 1, Unit 08 — Sorting & Searching](../../level-1/unit-08-sorting-searching/README.md): menggabungkan dua bagian terurut.

## Teori

### Divide, solve, combine

1. **Divide:** ubah masalah menjadi satu atau beberapa submasalah yang lebih kecil.
2. **Solve:** selesaikan submasalah, biasanya dengan fungsi yang sama. Selesaikan kasus dasar langsung, tanpa rekursi.
3. **Combine:** gunakan hasil submasalah untuk membentuk jawaban masalah semula.

Pada merge sort, bagi rentang menjadi dua, urutkan masing-masing, lalu gabungkan. Pada pangkat cepat, cukup selesaikan satu submasalah: pangkat dengan setengah eksponen. Memakai hasilnya dua kali dalam perkalian tidak berarti memanggil fungsi rekursif dua kali.

Divide and conquer biasanya membagi pekerjaan menjadi submasalah yang terpisah, seperti dua rentang yang tidak saling berbagi elemen. Jika submasalah yang **sama** berulang di cabang yang berbeda, menyelesaikannya lagi membuang waktu. Dynamic Programming, unit berikutnya, memanfaatkan tumpang tindih tersebut dengan menyimpan dan memakai kembali hasil.

### Merge sort dan relasi rekurensi

Gunakan rentang `[lo, hi)` dengan `lo` inklusif dan `hi` eksklusif. Panjangnya `hi-lo`; panjang 0 atau 1 sudah terurut. `mid := lo + (hi-lo)/2` menghasilkan bagian `[lo, mid)` dan `[mid, hi)` tanpa celah atau tumpang tindih. Di Go, `nums[lo:hi]` hanya membuat tampilan atas backing array yang sama, bukan salinan elemen. Teruskan batas indeks dan gunakan satu buffer kerja yang dialokasikan sekali. Jika input harus tetap utuh, buat salinan kerja sekali di awal.

Invariant sebelum menggabungkan: **kedua bagian sudah terurut**. Bandingkan elemen terdepan dari bagian kiri dan kanan, pindahkan yang lebih kecil ke buffer, lalu teruskan dari bagian yang dipilih. Setelah salah satu bagian habis, pindahkan sisa bagian lainnya. Ambil dari kiri pada nilai setara untuk mempertahankan urutan relatifnya. `copy(nums[lo:hi], buffer[lo:hi])` menyalin elemen hasil merge kembali ke slice kerja setelah seluruh rentang terisi.

Relasi rekurensi merinci biaya menurut ukuran masalah: `T(n) = T(⌊n/2⌋) + T(⌈n/2⌉) + Θ(n)` untuk `n > 1`, dengan `T(0)` dan `T(1)` konstan. Dua suku pertama adalah pengurutan masing-masing bagian; suku terakhir adalah merge. Tiap tingkat menggabungkan total paling banyak `n` elemen dan ukuran bagian kurang lebih separuh setiap kali turun. Dengan `O(log n)` tingkat, waktu totalnya `O(n log n)`.

## Penelusuran manual

Untuk `[8,3,2,9,7]`, batas tengah pertama ialah `2`:

```text
[8 3 2 9 7]
├─ [8 3] → [8] + [3] → [3 8]
└─ [2 9 7]
   ├─ [2]
   └─ [9 7] → [9] + [7] → [7 9]
   [2] + [7 9] → [2 7 9]
[3 8] + [2 7 9] → [2 3 7 8 9]
```

Pada merge terakhir, ambil `2` dari kanan, `3` dari kiri, `7` dari kanan, lalu `8` dari kiri. Kiri habis; tambahkan `9` dari kanan.

## Kompleksitas operasi

`n` adalah panjang slice dan `e` adalah eksponen. Big O mengukur pertumbuhan, bukan detik. Tabel memisahkan ruang tambahan dari salinan yang dikembalikan sebagai output.

| Operasi | Waktu worst-case | Ruang tambahan |
| --- | --- | --- |
| Merge dua bagian dengan total `n` elemen | `Θ(n)` | `O(1)` selain tujuan merge yang sudah disediakan |
| Merge sort (`n ≥ 2`) | `O(n log n)` | `O(n)` buffer, termasuk `O(log n)` stack dalam total |
| Pangkat cepat rekursif (`e ≥ 1`) | `O(log(e+1))` | `O(log(e+1))` stack |
| Hitung inversi saat merge (`n ≥ 2`) | `O(n log n)` | `O(n)` untuk salinan kerja, buffer, dan stack |

Kasus dasar berbiaya konstan. Jika merge sort mengembalikan salinan, hasilnya memakai `O(n)` ruang output di luar buffer kerja.

## Contoh

Jalankan dari [root proyek](../../README.md).

### 01 — Merge sort

[`main.go`](contoh/01-merge-sort/main.go) mencetak pembagian sebelum panggilan rekursif dan penggabungan setelah kedua bagian terurut. Program mengurutkan slice kerja dan memakai ulang buffer yang sama pada setiap merge. Kompleksitas di atas tidak menghitung pencetakan jejak.

```sh
go run ./level-2/unit-09-divide-and-conquer/contoh/01-merge-sort
```

```text
bagi: [8 3 2 9 7] -> [8 3] | [2 9 7]
bagi: [8 3] -> [8] | [3]
gabung: [8] + [3] -> [3 8]
bagi: [2 9 7] -> [2] | [9 7]
bagi: [9 7] -> [9] | [7]
gabung: [9] + [7] -> [7 9]
gabung: [2] + [7 9] -> [2 7 9]
gabung: [3 8] + [2 7 9] -> [2 3 7 8 9]
hasil: [2 3 7 8 9]
```

#### Inversi silang saat merge

Anggap `[2,4]` dan `[1,3]` berasal dari bagian kiri dan kanan input dan **sudah terurut**. Ketika `1` dari kanan diambil sebelum `2`, ia lebih kecil dari `2` **dan** seluruh sisa bagian kiri (`4`). Keduanya berasal dari indeks yang lebih awal daripada `1`, sehingga langkah ini menyumbang dua inversi silang sekaligus: `(2,1)` dan `(4,1)`. Setelah `2` diambil, memilih `3` dari kanan menyumbang satu lagi, `(4,3)`. Kunci setara tidak menambah inversi. Pisahkan inversi di dalam masing-masing bagian dari inversi yang melintasi batas tengah agar tiap pasangan dihitung tepat sekali.

### 02 — Pangkat cepat

[`main.go`](contoh/02-pangkat-cepat/main.go) memakai bentuk iteratif untuk memperlihatkan pembagian eksponen. Untuk `e > 0`, jika `e` genap, `b^e = (b*b)^(e/2)`; jika ganjil, ada satu faktor `b` tambahan sehingga `b^e = b × (b*b)^(e/2)`, dengan pembagian integer. Program menyimpan faktor tambahan itu di hasil, lalu meneruskan dengan basis yang dikuadratkan selama eksponen masih positif. Untuk `2^10`, eksponen yang diproses adalah `10, 5, 2, 1`, bukan sepuluh kali mengalikan hasil dengan `2` dari eksponen `10` hingga `1`.

Pada bentuk rekursif, panggilan untuk setengah eksponen mengembalikan satu nilai. Nilai itu dikuadratkan; tambahan satu faktor basis hanya diperlukan jika eksponen semula ganjil. Eksponen `0` tidak punya faktor yang perlu dikalikan, jadi hasil kasus dasarnya `1`.

```sh
go run ./level-2/unit-09-divide-and-conquer/contoh/02-pangkat-cepat
```

```text
2^10 = 1024
```

## Kesalahan umum

- Membagi rentang tanpa kasus dasar `hi-lo <= 1`, sehingga salah satu panggilan mengulang rentang yang sama.
- Mencampur batas kanan inklusif dan eksklusif, sehingga ada elemen yang hilang atau diproses dua kali.
- Menulis hasil merge langsung ke bagian yang masih dibaca atau membuat buffer baru di setiap panggilan rekursif.
- Menghitung nilai setara sebagai inversi; definisinya memakai `>`, bukan `>=`.
- Memanggil pangkat setengah dua kali, atau menguadratkan basis sekali lagi setelah eksponen habis.

## Latihan

Urutan belajar: `01, 02, 03`.

| Latihan | Tingkat | Bekal |
| --- | --- | --- |
| [01 — Pangkat cepat](latihan/01-pangkat-cepat/README.md) | Mudah | [Contoh pangkat cepat](#02--pangkat-cepat): bagi eksponen sekali per langkah dan perhatikan ganjil/genap. |
| [02 — Merge sort](latihan/02-merge-sort/README.md) | Menengah | [Merge sort dan relasi rekurensi](#merge-sort-dan-relasi-rekurensi) serta [penelusuran manual](#penelusuran-manual): atur batas rentang dan gunakan ulang buffer. |
| [03 — Hitung inversi](latihan/03-hitung-inversi/README.md) | **Sulit** | [Inversi silang saat merge](#inversi-silang-saat-merge): hitung pasangan yang melintasi batas setelah tiap bagian terurut. |
