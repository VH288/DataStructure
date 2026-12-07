# Unit 08 — Sorting & Searching

## Tujuan belajar

- Pilih linear search atau binary search sesuai kondisi data.
- Telusuri batas pencarian dan temukan kemunculan pertama ketika nilai berulang.
- Bedakan pengurutan stabil dari pengurutan in-place, lalu gabungkan dua urutan tanpa membuang duplikat.

## Prasyarat

- [Unit 01 — Big O](../unit-01-big-o/README.md): pahami pertumbuhan biaya waktu dan ruang.
- [Unit 02 — Array & Dynamic Array](../unit-02-array-dynamic-array/README.md#backing-array-dan-salinan): pahami indeks slice, backing array, dan salinan independen.

## Teori

### Linear search

Periksa elemen dari kiri ke kanan. Saat nilai cocok, langsung kembalikan indeksnya: semua indeks sebelumnya sudah diperiksa, jadi ini pasti kemunculan pertama. Go menyediakan `for i, value := range nums` untuk mengunjungi indeks dan nilai slice secara berurutan. Jika loop selesai tanpa kecocokan, kembalikan `-1`; indeks `0` adalah hasil yang sah. Linear search tidak memerlukan data terurut. Pada `[4, 2, 4]`, pencarian `4` berhenti di indeks `0`.

### Binary search dan batas

Binary search memerlukan data **ascending** (tidak menurun, jadi duplikat boleh). Pada interval inklusif `[kiri, kanan]`, ambil `tengah := kiri + (kanan-kiri)/2`. Jika nilai tengah lebih kecil dari target, semua indeks sampai `tengah` juga terlalu kecil. Jika lebih besar, semua indeks mulai `tengah` juga terlalu besar. Buang sisi tersebut, termasuk indeks tengah, agar interval selalu menyusut. Untuk mencari sembarang kecocokan, nilai yang sama dengan target bisa langsung dikembalikan.

**Invariant** adalah kondisi yang tetap benar sebelum setiap iterasi. Di sini, jika masih ada kecocokan yang belum disingkirkan, kecocokan itu berada dalam interval aktif. Mulai dengan `[0, len(nums)-1]`; saat `kiri > kanan`, interval kosong dan tidak boleh diindeks. Untuk kemunculan pertama, interval aktif menyimpan calon yang lebih awal daripada kandidat yang sudah ditemukan; lihat jejak di bawah.

### Pengurutan dan stabilitas

- **Bubble sort** membandingkan tetangga dan menukar jika urutannya salah. Setelah satu lintasan dari kiri ke kanan, nilai terbesar pada bagian yang belum selesai berada di ujung kanannya. Banyak lintasan dengan perbandingan berulang memberi biaya kuadratik pada kasus terburuk.
- **Insertion sort** menjaga prefiks di kiri tetap terurut. Ambil elemen berikutnya, geser elemen prefiks yang lebih besar ke kanan, lalu sisipkan ke celah. Data yang sudah terurut hampir tidak memerlukan pergeseran; data terbalik memerlukan banyak pergeseran.
- Algoritma pembanding seperti **merge sort** bisa mencapai `O(n log n)` bahkan pada kasus terburuk: sekitar `log n` tingkat pembagian, dengan total kerja linear untuk penggabungan di setiap tingkat. Di unit ini, fokusnya hanya penggabungan dua input yang sudah terurut.

**Stabil** berarti elemen dengan kunci sama tetap dalam urutan relatif semula. **In-place** berarti algoritma bekerja langsung pada penyimpanan masukan dengan sedikit ruang tambahan. Keduanya tidak sama: pengurutan bisa stabil sekaligus in-place, atau stabil pada salinan agar input tetap utuh.

Untuk mengurutkan `[]int` dengan pustaka standar, impor `sort` lalu panggil `sort.Ints(nums)`. Fungsi ini mengubah backing array slice yang diberikan. Jika input harus tetap utuh, buat salinan independen sebelum mengurutkan. Jangan pakai pengurutan pustaka pada latihan yang meminta insertion sort.

## Penelusuran manual

### Batas kiri dan merge

Cari kemunculan pertama `2` pada `[1, 2, 2, 4]`. Mulai dengan batas `[0, 3]`. Indeks tengah `1` cocok, tetapi belum diketahui apakah ada `2` lebih awal. Simpan `1` sebagai kandidat dan lanjut hanya di `[0, 0]`. Nilai `1` di indeks `0` terlalu kecil, sehingga batas menjadi `[1, 0]` dan pencarian berhenti. Kandidat `1` adalah hasil. Mengembalikan setiap indeks yang cocok tidak cukup: pilihan titik tengah lain bisa menemukan indeks `2` terlebih dahulu.

Gabungkan `[1, 3]` dan `[2, 3]` dengan membandingkan elemen terdepan yang belum dipakai. Ambil `1` dari kiri, lalu `2` dari kanan. Kedua kepala kini bernilai `3`; mengambil salah satunya tidak menghapus `3` yang lain. Ketika satu input habis, salin sisa input lain. Hasilnya `[1, 2, 3, 3]`. Setiap langkah memperpanjang hasil yang sudah terurut dan memajukan hanya indeks input yang elemennya diambil.

## Kompleksitas

Big O mengukur pertumbuhan, bukan detik. `n` dan `m` adalah panjang input; ruang tambahan tidak menghitung output.

| Operasi | Waktu | Ruang tambahan | Ruang output |
| --- | --- | --- | --- |
| Linear search | `O(n)` terburuk | `O(1)` | `O(1)` |
| Binary search iteratif (termasuk mencari kemunculan pertama) | `O(log n)` terburuk | `O(1)` | `O(1)` |
| Bubble sort in-place | `O(n²)` terburuk | `O(1)` | — |
| Insertion sort in-place | `O(n²)` terburuk, `O(n)` terbaik | `O(1)` | — |
| Insertion sort pada salinan | `O(n²)` terburuk, `O(n)` terbaik | `O(1)` | `O(n)` |
| Gabung dua slice terurut | `O(n + m)` | `O(1)` di luar hasil | `O(n + m)` |

Jika data belum terurut dan hanya dicari sekali, linear search menghindari biaya pengurutan. Untuk banyak pencarian pada data yang sama, data terurut dapat dipakai berulang. Ingat bahwa pengurutan mengubah posisi: indeks pada urutan baru bukan indeks semula.

## Contoh

Jalankan dari [root proyek](../../README.md). Kedua program mandiri.

### 01 — Insertion sort

[`main.go`](contoh/01-insertion-sort/main.go) mengurutkan slice kerja `[5, 2, 4, 1]`. Prefiks terurut tumbuh: `[5]`, `[2, 5]`, `[2, 4, 5]`, lalu `[1, 2, 4, 5]`. Simpan nilai yang akan disisipkan sebelum pergeseran agar nilainya tidak tertimpa.

Untuk melihat stabilitas, beri label pada elemen: `(2,A),(1,B),(2,C) → (1,B),(2,A),(2,C)`. Saat menyisipkan `(2,C)`, `(2,A)` tidak digeser karena kuncinya **sama**, bukan lebih besar. Contoh bekerja in-place pada slice miliknya; latihan memakai prinsip yang sama pada salinan independen agar input tidak berubah atau berbagi backing array dengan hasil.

```sh
go run ./level-1/unit-08-sorting-searching/contoh/01-insertion-sort
```

```text
[1 2 4 5]
```

### 02 — Binary search

[`main.go`](contoh/02-binary-search/main.go) mencari pada `[1, 3, 5, 7]`. Untuk target `5`, nilai tengah `3` terlalu kecil; langkah berikutnya menemukan `5` di indeks `2`. Untuk target `4`, langkah pertama sama, tetapi nilai `5` terlalu besar. Interval pun kosong. Contoh berhenti pada kecocokan biasa; latihan meminta batas kiri ketika ada duplikat.

```sh
go run ./level-1/unit-08-sorting-searching/contoh/02-binary-search
```

```text
target 5: 2
target 4: -1
```

## Kesalahan umum

- Menjalankan binary search pada data yang belum terurut, atau mengembalikan indeks hasil pengurutan sebagai indeks asli.
- Memakai `len(nums)` sebagai batas kanan inklusif, atau tidak membuang titik tengah sehingga loop tidak maju.
- Langsung berhenti saat menemukan kecocokan meski soal meminta kemunculan pertama.
- Menggeser kunci yang sama pada insertion sort, atau mengira `salinan := input` menyalin backing array.
- Membuang nilai yang sama saat merge, atau lupa mengambil sisa ketika salah satu input habis.

## Latihan

Urutan belajar: `01`, `02`, `04 (penguatan)`, `03`. Latihan `04` opsional bagi peserta.

| Latihan | Tingkat | Bekal |
| --- | --- | --- |
| [01 — Linear Search](latihan/01-linear-search/README.md) | Mudah | Kecocokan pertama pada [linear search](#linear-search). |
| [02 — Binary Search](latihan/02-binary-search/README.md) | Menengah | Kandidat pertama dan penyusutan interval pada [jejak batas kiri](#batas-kiri-dan-merge). |
| [04 — Insertion Sort Stabil](latihan/04-insertion-sort-stabil/README.md) | **Menengah (penguatan)** | Stabilitas pada [contoh insertion sort](#01--insertion-sort) dan [teori backing array dan salinan](../unit-02-array-dynamic-array/README.md#backing-array-dan-salinan). |
| [03 — Gabung Terurut](latihan/03-gabung-terurut/README.md) | **Sulit** | Duplikat, dua indeks, dan sisa input pada [jejak merge](#batas-kiri-dan-merge). |
