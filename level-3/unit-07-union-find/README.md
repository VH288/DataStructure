# Level 3 · Unit 07 — Union Find

[Peta belajar](../../README.md)

## Tujuan belajar

- Menentukan apakah dua elemen berada di komponen yang sama tanpa menyimpan semua sisi graf.
- Menjelaskan mengapa penggabungan berdasarkan ukuran dan pemendekan jalur mempercepat operasi berikutnya.
- Mengenali sisi yang menutup siklus dan menghitung ukuran pulau tanpa menghitung daratan yang sama dua kali.

## Prasyarat

- [Array & Dynamic Array](../../level-1/unit-02-array-dynamic-array/README.md): memakai indeks slice untuk menyimpan induk dan ukuran.
- [Graph](../../level-2/unit-03-graph/README.md): sisi tak berarah, komponen terhubung, dan simpul terisolasi.

## Himpunan terpisah dan representative

Bayangkan lima komputer yang belum terhubung kabel. Mula-mula ada lima jaringan, masing-masing berisi satu komputer. Kabel baru antara dua jaringan menyatukannya; kabel di dalam satu jaringan tidak mengubah anggotanya. **Union Find**, atau *disjoint-set union* (DSU), menyimpan pembagian elemen menjadi himpunan yang tidak tumpang tindih. Setiap elemen selalu menjadi anggota tepat satu himpunan.

Representasikan setiap himpunan sebagai pohon. Dalam Go, `parent` adalah slice bilangan bulat: `parent[x]` menyimpan indeks induk `x`. Akar menunjuk ke dirinya sendiri. `Find(x)` mengikuti induk sampai akar, yaitu *representative* (wakil) himpunan. Dua elemen terhubung tepat bila akarnya sama, bukan hanya bila induk langsungnya sama. Wakil tidak wajib berupa indeks terkecil dan dapat berubah setelah dua himpunan digabung.

## Gabung berdasarkan ukuran dan pendekkan jalur

`Union(a,b)` mencari kedua akar. Bila sudah sama, tidak ada yang digabung. Bila berbeda, pasang akar pohon yang lebih kecil di bawah akar yang lebih besar (*union by size*). Tambahkan ukurannya ke ukuran akar yang bertahan dan kurangi jumlah komponen satu kali. Nilai `size` hanya bermakna pada akar. Jika ukuran seri, kedua pilihan akar sama sahnya.

Mengapa memilih pohon kecil? Setiap kali kedalaman suatu elemen bertambah karena penggabungan, ukuran himpunannya setidaknya menjadi dua kali lipat. Tanpa pemendekan jalur pun, kedalaman dibatasi `O(log n)`. *Path compression* memanfaatkan pencarian yang sudah dilakukan: arahkan simpul pada jalur pencarian langsung ke akar. Misalnya jalur `3 → 2 → 0` menjadi `3 → 0`; keanggotaan tidak berubah. Contoh pertama memakai variasi *path halving*: pindah ke kakek sambil menjadikannya induk baru, sehingga pencarian selanjutnya melewati lebih sedikit simpul.

DSU menjawab **apakah** ada jalur dalam graf tak berarah ketika sisi terus ditambahkan. Tautan induk DSU bukan daftar kabel asli. Untuk menampilkan jalur atau mencari jarak, simpan sisi graf dan gunakan traversal; DSU biasa juga tidak dapat memisahkan komponen saat satu sisi dihapus.

## Penelusuran manual

Mulai dari `{0}, {1}, {2}, {3}, {4}`. Setelah `Union(0,1)` tersisa empat komponen. `Union(1,2)` menggabungkan **seluruh** `{0,1}` dengan `{2}` meskipun kabel baru hanya menyentuh `1` dan `2`. Kini ada `{0,1,2}, {3}, {4}`. Menambah sisi `(2,0)` tidak akan mengurangi hitungan lagi: sebelumnya sudah ada jalur `2–1–0`.

### Representative tetangga unik

Pada grid berikut, hanya sisi atas, bawah, kiri, dan kanan yang menghubungkan dua sel darat (`1`); sudut yang bersentuhan tidak cukup.

```text
1 1
1 0
```

Kandidat `(1,1)` menyentuh `(0,1)` dan `(1,0)`. Ikuti daratan melalui `(0,0)`: kedua tetangga sudah berada di pulau yang sama, jadi `Find` untuk keduanya menghasilkan satu wakil. Mengisi kandidat menambah **satu sel** ke pulau berukuran tiga: `1 + 3 = 4`, bukan `1 + 3 + 3`. Sebaliknya, jika wakilnya berbeda, kedua pulau benar-benar disambungkan. Saat membandingkan kandidat air, nilai masing-masing terhadap grid awal; pengisian satu kandidat tidak boleh terbawa ke kandidat berikutnya. Untuk grid persegi panjang dengan `C` kolom, indeks `r*C+c` memberi satu ID unik per sel.

## Kompleksitas

Untuk `n` elemen, DSU menyimpan dua slice sepanjang `n` dan satu penghitung. Tabel memakai *union by size* dan pemendekan jalur iteratif.

| Operasi | Waktu | Ruang tambahan |
| --- | --- | --- |
| Inisialisasi `n` elemen | `O(n)` | `O(n)` untuk DSU |
| `Find`, `Connected`, `Union` | `O(α(n))` amortisasi | `O(1)` per operasi |
| Baca jumlah komponen atau ukuran akar yang sudah diketahui | `O(1)` | `O(1)` |

`α` adalah fungsi invers Ackermann yang tumbuh sangat lambat. Batas amortisasi membagi biaya **serangkaian** operasi, bukan menjanjikan `O(1)` pada setiap panggilan. Satu `Find` pertama pada jalur yang belum dipendekkan masih bisa melewati `O(log n)` induk.

## Contoh yang bisa dijalankan

### 01 — Union by size

[`main.go`](contoh/01-union-by-size/main.go) memproses dua kabel pada lima komputer. `range` membaca pasangan endpoint; pertukaran `a, b = b, a` memastikan `a` adalah akar yang ukurannya tidak lebih kecil. Periksa konektivitas dengan membandingkan akar, bukan indeks komputer.

```sh
go run ./level-3/unit-07-union-find/contoh/01-union-by-size
```

```text
0 dan 2 terhubung: true
0 dan 4 terhubung: false
jumlah komponen: 3
```

### 02 — Sisi penutup siklus

[`main.go`](contoh/02-cycle-undirected/main.go) membaca `(0,1)`, `(1,2)`, lalu `(2,0)` secara berurutan. Bandingkan akar **sebelum** menambahkan sisi: akar berbeda pada dua langkah pertama, tetapi sama pada langkah ketiga. Program pendek ini tidak memakai optimasi ukuran atau pemendekan jalur agar kriteria siklus terlihat sendiri; untuk aliran sisi besar, pakai kedua optimasi seperti pada contoh 01. Kriteria ini khusus graf tak berarah, bukan tes siklus untuk graf berarah.

```sh
go run ./level-3/unit-07-union-find/contoh/02-cycle-undirected
```

```text
sisi penutup siklus: [2 0]
```

## Kesalahan umum

- Mengaitkan dua simpul sembarang, bukan dua akar: sebagian anggota pohon bisa terpisah dari komponen asalnya.
- Membaca `size[x]` tanpa memastikan `x` akar, atau mengurangi hitungan komponen saat menambah sisi yang redundan.
- Menganggap satu tetangga darat selalu berarti satu pulau berbeda. Bandingkan wakil, bukan koordinat.

## Latihan

Urutan belajar: `01`, `02`, `03`.

1. [Disjoint set](latihan/01-disjoint-set/README.md) — **Mudah**. Pelihara ukuran dan jumlah komponen sesuai [aturan penggabungan](#gabung-berdasarkan-ukuran-dan-pendekkan-jalur).
2. [Edge redundan](latihan/02-edge-redundan/README.md) — **Menengah**. Tentukan kapan dua endpoint sudah terhubung: [sisi penutup siklus](#02--sisi-penutup-siklus).
3. [Pulau terbesar](latihan/03-pulau-terbesar/README.md) — **Sulit**. Hitung luas setelah satu perubahan konseptual dengan [representative tetangga unik](#representative-tetangga-unik).
