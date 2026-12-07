# Unit 04 — Breadth-First Search (BFS)

## Tujuan belajar

- Menelusuri graph per lapisan dengan queue FIFO.
- Menjelaskan mengapa vertex ditandai saat masuk antrean dan kapan jarak BFS adalah jarak terpendek.
- Membedakan urutan kunjungan, jarak, dan jalur; mengenali grid sebagai graph tanpa membangun adjacency list.

## Prasyarat

- [Level 1, Unit 01 — Big O](../../level-1/unit-01-big-o/README.md): biaya waktu dan ruang.
- [Level 1, Unit 05 — Stack & Queue](../../level-1/unit-05-stack-queue/README.md): FIFO dan indeks kepala antrean.
- [Level 2, Unit 03 — Graph](../unit-03-graph/README.md): adjacency list, arah edge, dan vertex terisolasi.

## Teori

### Antrean dan lapisan

Breadth-First Search (BFS) mengeksplorasi vertex mulai dari sumber, lalu semua vertex yang berjarak satu edge, lalu dua edge, dan seterusnya. Antrean **FIFO** (*first in, first out*) memproses vertex sesuai urutan ditemukan. Pada graph directed, hanya ikuti edge keluar yang ada di adjacency list.

Masukkan sumber dan tandai sebagai ditemukan. Saat mengambil vertex dari antrean, baca tetangganya sesuai urutan yang diberikan; untuk setiap tetangga yang belum ditemukan, tandai dan masukkan ke belakang antrean. Tandai saat **enqueue**, bukan saat **dequeue**: dua vertex dalam satu lapisan bisa sama-sama menunjuk ke tetangga yang belum sempat diproses. Penandaan awal memastikan satu vertex hanya masuk sekali, termasuk pada cycle, self-loop, dan parallel edge.

Di Go, `make([]bool, len(adj))` membuat satu penanda bernilai awal `false` untuk tiap vertex. Antrean bisa disimpan sebagai slice `[]int`: tambahkan ke ekor dengan `append`, maju dengan indeks `head`, dan gunakan `head < len(queue)` sebagai syarat masih ada kerja. Panjang slice diperiksa lagi setiap iterasi, termasuk setelah `append`. Tidak perlu menggeser isi slice saat mengambil elemen.

### Jarak dan parent

Jarak sumber adalah `0`. Ketika vertex berjarak `d` menemukan tetangga baru, jarak tetangga itu `d + 1`. Karena FIFO, lapisan `d` diproses sebelum lapisan `d + 1`. Jika tetangga itu bisa dicapai lewat lebih sedikit edge, ia sudah ditemukan dari lapisan sebelumnya. Jadi penemuan pertama menetapkan jarak minimum dalam **jumlah edge**; ini juga meminimalkan biaya jika setiap edge memiliki bobot positif yang sama. BFS biasa tidak menjamin biaya minimum jika bobot berbeda.

Urutan kunjungan bisa berubah ketika urutan tetangga berubah, tetapi jarak tidak. Vertex yang tidak bisa dicapai tidak muncul dalam urutan; untuk jarak gunakan `-1` sebagai penanda belum ditemukan. Jika perlu jalur, simpan juga `parent[u] = v` saat `u` pertama ditemukan dari `v`, telusuri parent dari target sampai sumber, lalu balik urutannya. Di graph contoh, dari target `3` diperoleh `3 → 1 → 0`, jadi jalur dari sumber adalah `0 → 1 → 3`. Bila ada beberapa jalur terpendek, urutan tetangga menentukan parent yang dipilih.

## Penelusuran manual

### Antrean pada empat vertex

Adjacency list `[[1,2],[0,3],[0],[1]]` berisi edge tak berarah `0—1`, `0—2`, dan `1—3`. Mulai dari `0`, tandai ia ditemukan, dan masukkan ke antrean.

| Vertex diambil | Baru ditemukan | Antrean aktif setelah langkah |
| --- | --- | --- |
| 0 | 1 dan 2, jarak 1 | [1, 2] |
| 1 | 3, jarak 2 | [2, 3] |
| 2 | Tidak ada | [3] |
| 3 | Tidak ada | [] |

Vertex `3` sudah ditemukan saat memproses `1`, tetapi baru diambil setelah `2`. Urutan kunjungannya `[0 1 2 3]`; tabel jarak diberi indeks vertex, bukan indeks langkah kunjungan.

### Grid sebagai implicit graph

Setiap sel jalan dapat dianggap vertex. Edge ada ke sel jalan yang berdampingan secara vertikal atau horizontal. Tidak perlu menyalin grid atau membangun adjacency list: saat mengambil `(r,c)`, bentuk empat kandidat dengan perpindahan atas, bawah, kiri, dan kanan. Di Go, `[2]int` menyimpan pasangan indeks baris dan kolom.

Pada grid `[[0,0,1],[1,0,0]]`, dari `(0,0)` kandidat atas dan kiri di luar batas, kandidat bawah `(1,0)` adalah dinding, dan hanya `(0,1)` jalan yang sah. Tandai `(0,1)` saat enqueue dengan penanda terpisah agar grid tetap utuh. Urutan lapisan dari sumber berlanjut ke `(1,1)` dan `(1,2)`; tiga perpindahan berarti jarak `3`.

## Kompleksitas operasi

`V` adalah jumlah vertex, `E` jumlah edge (edge undirected muncul dua kali di list), dan `R` serta `C` jumlah baris dan kolom grid. Big O mengukur pertumbuhan biaya, bukan detik.

| Operasi | Waktu | Ruang tambahan |
| --- | --- | --- |
| Enqueue dengan `append` | `O(1)` amortized | `O(V)` untuk seluruh antrean graph |
| Dequeue dengan indeks kepala | `O(1)` | `O(1)` per operasi |
| Urutan BFS atau jarak pada adjacency list | `O(V + E)` worst-case | `O(V)`, termasuk hasil urutan bila dikembalikan |
| Jarak pada grid bersel | `O(RC)` worst-case | `O(RC)` |

Setiap vertex masuk antrean paling banyak sekali; hanya baris tetangga vertex yang dicapai yang dipindai. Pada grid, tiap sel yang dicapai memeriksa paling banyak empat kandidat.

## Contoh

Jalankan dari [root proyek](../../README.md).

### 01 — Traversal lapisan

[`main.go`](contoh/01-traversal-lapisan/main.go) menelusuri graph pada jejak manual. Slice `queue` menyimpan vertex menurut urutan masuk. Karena setiap vertex yang masuk akan diproses sekali dengan FIFO dan pemindaian tidak berhenti dini, slice itu juga menyimpan urutan traversal.

```sh
go run ./level-2/unit-04-bfs/contoh/01-traversal-lapisan
```

```text
[0 1 2 3]
```

### 02 — Jarak tak berbobot

[`main.go`](contoh/02-jarak-tak-berbobot/main.go) memakai graph yang sama. Slice `distance` menggantikan penanda bool: `-1` berarti belum ditemukan, sedangkan nilai nonnegatif berarti vertex sudah ditemukan dengan jarak tersebut. Program mencetak jarak menurut indeks vertex, bukan posisi dalam antrean.

```sh
go run ./level-2/unit-04-bfs/contoh/02-jarak-tak-berbobot
```

```text
[0 1 1 2]
```

## Kesalahan umum

- Memakai stack LIFO, sehingga lapisan yang lebih jauh bisa diproses sebelum lapisan yang lebih dekat.
- Menunggu sampai dequeue untuk menandai vertex, sehingga antrean dapat menampung duplikat.
- Memakai `0` sebagai penanda belum ditemukan padahal jarak sumber juga `0`.
- Mengira posisi target dalam urutan kunjungan adalah jaraknya, atau otomatis mengikuti edge directed secara terbalik.
- Mengakses grid sebelum memeriksa batas atau mengizinkan gerak diagonal.

## Latihan

Urutan belajar: `01`, `02`, `03`.

| Latihan | Tingkat | Bekal |
| --- | --- | --- |
| [01 — Urutan BFS](latihan/01-urutan-bfs/README.md) | Mudah | [Antrean dan lapisan](#antrean-dan-lapisan): pertahankan urutan tetangga dan tandai saat enqueue. |
| [02 — Jarak terpendek](latihan/02-jarak-terpendek/README.md) | Menengah | [Jarak dan parent](#jarak-dan-parent): lacak jumlah edge, bukan posisi kunjungan. |
| [03 — Jalur grid](latihan/03-jalur-grid/README.md) | **Sulit** | [Grid sebagai implicit graph](#grid-sebagai-implicit-graph): hasilkan empat kandidat dan periksa batas serta dinding. |
