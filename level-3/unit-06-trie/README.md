# Level 3 · Unit 06 — Trie

[Peta belajar](../../README.md)

## Tujuan belajar

- Membedakan pencarian kata utuh, pemeriksaan awalan, dan autocomplete.
- Memilih representasi anak berbasis `map[rune]` dan menilai biaya berdasarkan panjang kata.
- Memakai trie untuk menghitung kemunculan awalan dan menemukan kandidat potongan dalam segmentasi kata.

## Prasyarat

- [String](../../level-1/unit-03-string/README.md) untuk UTF-8 dan rune; [Hash Map & Hash Set](../../level-1/unit-04-hash-map-hash-set/README.md) untuk lookup dengan map.
- [Tree](../../level-2/unit-01-tree-bst/README.md) untuk istilah root dan anak; [Recursion](../../level-1/unit-07-recursion/README.md) untuk traversal rekursif.
- [Dynamic Programming: dari pertanyaan ke state](../unit-01-dynamic-programming/README.md#dari-pertanyaan-ke-state) untuk segmentasi.

## Prefix tree dan node terminal

Trie (*prefix tree*) adalah pohon yang berbagi jalur untuk kata dengan awalan sama. Root mewakili string kosong. Setiap edge membawa satu rune; jalur dari root ke sebuah node mewakili satu awalan. Berbeda dari binary search tree, node trie bisa punya lebih dari dua anak. Pilihan anak ditentukan langsung oleh rune berikutnya, bukan oleh perbandingan nilai dengan node saat ini.

Setelah memasukkan `go` dan `golang`, jalur `gol` ada, tetapi `gol` bukan kata yang disimpan:

```text
(root) -g-> g -o-> go* -l-> gol -a-> gola -n-> golan -g-> golang*
```

`*` menandai node terminal, yaitu akhir kata yang pernah dimasukkan. Node `go` adalah terminal sekaligus punya anak. Saat insert, buat edge yang belum ada dan tandai node terakhir sebagai terminal. Untuk pemeriksaan awalan, keberadaan jalur sudah cukup; untuk pencarian kata utuh, node terakhir juga harus terminal. Memasukkan string kosong menandai **root** sebagai terminal; awalan kosong selalu ada, bahkan sebelum insert apa pun. Memasukkan kata yang sama dua kali tidak membuat jalur atau terminal baru.

Di Go, `map[rune]*node` menyimpan anak yang ada saja. `for _, ch := range word` membaca rune, bukan byte; `children[ch]` memberi `nil` bila anak tidak ada. Map nil boleh dibaca, tetapi harus dibuat dengan `make` sebelum ditulisi. Pencocokan peka huruf besar-kecil, tanpa normalisasi Unicode. Satu rune belum tentu satu karakter visual: `é` dan `e` diikuti aksen gabung memiliki jalur berbeda.

## Autocomplete dan pilihan struktur

Untuk autocomplete, telusuri awalan sekali, lalu telusuri subtree yang ditemukan. Keluarkan kata saat mencapai node terminal, baru kunjungi anak-anaknya. Urutkan rune anak agar traversal preorder menghasilkan urutan leksikografis menurut nilai rune: `go` mendahului semua kata yang diawali `go`, dan cabang `gol…` mendahului `gon…`. Iterasi map Go sendiri tidak menjamin urutan.

Jika hanya perlu mengecek kata utuh, `map[string]struct{}` biasanya lebih sederhana. Lookup hash rata-rata memakai sedikit probe, tetapi menghitung hash string tetap membaca isinya. Map tidak menyediakan cabang awalan; tanpa indeks tambahan, autocomplete harus memeriksa kata-kata satu per satu. Trie berbagi penyimpanan awalan, tetapi pointer dan map anak menambah overhead per node. Array anak berukuran tetap bisa cocok untuk alfabet kecil yang diketahui; untuk rune Unicode, map lebih masuk akal karena anak yang ada biasanya sedikit.

## Penelusuran manual

### Hitungan prefix dan batas segmentasi

**Hitungan prefix.** Sisipkan `go`, `go`, lalu `gone`. Ketiga penyisipan melewati node `go`, sehingga hitungannya naik `1 → 2 → 3`. Node `gon` hanya dilewati sekali. Untuk awalan kosong, root mewakili seluruh penyisipan, termasuk kata kosong. Autocomplete, sebaliknya, mengeluarkan tiap kata unik sekali: `go`, `gone`.

**Segmentasi.** Untuk `aaaaab` dengan kamus `aaaa`, `aaa`, `aab`, pilihan terpanjang dari awal adalah `aaaa`; sisa `ab` tidak bisa dipecah. Namun `aaa` + `aab` berhasil. Ini bukan masalah greedy: beberapa batas hasil potongan harus tetap dipertimbangkan.

State DP adalah batas rune `i`: apakah `s[:i]` (dalam indeks rune) sudah bisa disusun dari kata kamus? Batas `0` selalu bisa dicapai. Dari batas yang sudah bisa dicapai, mulai lagi di root dan ikuti rune berikutnya sampai tidak ada anak yang cocok. Hanya ketika node yang dikunjungi terminal, tandai batas **setelah** rune tersebut sebagai bisa dicapai. Pada contoh, dari `0` bisa mencapai `3` dan `4`; dari `3`, kata `aab` mencapai `6`, walau dari `4` tidak ada sambungan yang berhasil. Keputusan akhir dibaca dari batas `len([]rune(s))`. State hanya bergantung pada batas, bukan pada potongan sebelumnya, karena setiap kata boleh dipakai ulang.

## Kompleksitas

Misalkan `k` panjang input dalam rune, `U` jumlah node unik selain root, `S` jumlah node subtree yang dikunjungi, `d` jumlah anak pada sebuah node, dan `B` total panjang (rune) semua kata yang dikeluarkan. Biaya lookup map berikut adalah biaya rata-rata, bukan jaminan worst-case.

| Operasi | Waktu | Ruang |
| --- | --- | --- |
| Constructor trie kosong | `O(1)` | `O(1)` untuk root |
| Insert | `O(1+k)` | Hingga `O(k)` node baru; `O(1+U)` untuk seluruh trie |
| Search atau StartsWith | `O(1+k)` | `O(1)` tambahan bila membaca string dengan `range` |
| Autocomplete terurut | `O(k+S+Σ d log d+B)` | Hingga `O(k+S)` tambahan di luar hasil, untuk path, call stack, dan daftar anak terurut |
| Hitung awalan untuk satu daftar | `O(1+w+T+k)` | `O(1+U)` untuk trie; `w` jumlah kata dan `T` total runenya |
| Segmentasi dengan trie dan DP | `O(1+D+r(1+L))` | `O(1+D+r)`; `D` total rune kamus, `r` panjang teks, `L` panjang kata terpanjang |

Di baris hitungan awalan, `w` tetap ada karena daftar boleh berisi kata kosong. Untuk segmentasi, jika kamus tidak kosong (`L >= 1`), batas waktu biasanya ditulis `O(D+r·L)`. Bila kamus kosong, jawab langsung tanpa membangun trie atau memindai teks: hanya teks kosong yang bisa disegmentasi.

## Contoh yang bisa dijalankan

### 01 — Insert, search, dan prefix

[`main.go`](contoh/01-insert-search-prefix/main.go) memakai node root yang mula-mula kosong dan membuat map anak saat pertama dibutuhkan. Insert `golang` memakai kembali edge `g` dan `o` dari `go`. Pencarian kata memeriksa flag `terminal`, sedangkan pemeriksaan awalan hanya memeriksa apakah penelusuran menemukan node.

```sh
go run ./level-3/unit-06-trie/contoh/01-insert-search-prefix
```

```text
search "go": true
search "gol": false
startsWith "gol": true
```

### 02 — Autocomplete

[`main.go`](contoh/02-autocomplete/main.go) memasukkan `go`, `golang`, `gone`, dan `java`. Dari node `go`, traversal menyimpan kata `go` terlebih dahulu, lalu mengikuti anak `l` sebelum `n` setelah mengurutkan rune dengan `slices.Sort` (pustaka standar Go). Cabang `java` tidak dikunjungi. Path kerja berupa `[]rune`; `string(path)` menyimpan kata saat ini supaya penelusuran cabang lain tidak mengubah hasil yang sudah dicatat. `encoding/json` mencetak hasil dengan tanda kutip dan koma.

```sh
go run ./level-3/unit-06-trie/contoh/02-autocomplete
```

```text
["go","golang","gone"]
```

## Kesalahan umum

- Menganggap semua awalan adalah kata atau hanya daun yang bisa terminal. `gol` bukan kata, sedangkan `go` adalah kata walaupun punya anak.
- Memakai indeks byte untuk memotong slice rune, atau mengasumsikan dua bentuk Unicode yang tampak sama akan cocok.
- Menghasilkan autocomplete langsung dari iterasi map, atau menyamakan jumlah kata unik dengan jumlah penyisipan.
- Menandai batas DP pada setiap node yang ditemukan, bukan hanya terminal, atau berhenti begitu menemukan potongan terpanjang.

## Latihan

Urutan belajar: `01`, `02`, `03`.

1. [Trie dasar](latihan/01-trie-dasar/README.md) — **Mudah**. Bedakan [jalur prefix dan node terminal](#prefix-tree-dan-node-terminal), termasuk root dan kata kosong, lalu pelajari [contoh 01](#01--insert-search-dan-prefix).
2. [Hitung prefix](latihan/02-hitung-prefix/README.md) — **Menengah**. Hitung semua kemunculan yang melewati node awalan, termasuk duplikat: [jejak hitungan prefix](#hitungan-prefix-dan-batas-segmentasi).
3. [Segmentasi kata](latihan/03-segmentasi-kata/README.md) — **Sulit**. Gabungkan pencarian kata terminal dan DP: [jejak batas segmentasi](#hitungan-prefix-dan-batas-segmentasi).
