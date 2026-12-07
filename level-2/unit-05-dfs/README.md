# Unit 05 — Depth-First Search (DFS)

## Tujuan belajar

- Menelusuri graph sedalam mungkin sebelum kembali ke cabang lain dan mencatat urutan preorder.
- Meniru DFS rekursif dengan stack frame eksplisit tanpa mengubah urutan tetangga.
- Membedakan vertex yang belum ditemukan, masih aktif, dan sudah selesai untuk mendeteksi siklus berarah.

## Prasyarat

- [Level 1, Unit 01 — Big O](../../level-1/unit-01-big-o/README.md): biaya waktu dan ruang.
- [Level 1, Unit 05 — Stack & Queue](../../level-1/unit-05-stack-queue/README.md): stack LIFO.
- [Level 1, Unit 07 — Recursion](../../level-1/unit-07-recursion/README.md): panggilan rekursif dan call stack.
- [Level 2, Unit 03 — Graph](../unit-03-graph/README.md): adjacency list dan edge berarah.
- [Level 2, Unit 04 — BFS](../unit-04-bfs/README.md): traversal per lapisan dan jarak tanpa bobot.

## Teori

### Masuk, turun, dan kembali

Depth-First Search (DFS) mulai dari satu vertex. Saat pertama masuk ke vertex `v`, tandai `visited[v]` dan catat `v` jika ingin **preorder**: vertex dicatat sebelum turun ke tetangganya. Baca `adj[v]` sesuai urutan input. Jika menemukan tetangga yang belum dikunjungi, tuntaskan penelusuran dari tetangga itu sebelum melanjutkan ke tetangga berikutnya. Pada graph berarah, `adj[v]` hanya berisi tujuan edge keluar dari `v`.

`visited` tetap `true` setelah kembali. Satu vertex bisa dicapai lewat beberapa cabang; penanda permanen memastikan baris adjacency-nya tidak dipindai ulang dan siklus tidak menyebabkan rekursi tanpa akhir. Satu sumber hanya menjangkau vertex yang memiliki jalur dari sumber itu. Untuk pertanyaan tentang seluruh graph, periksa semua vertex dan mulai penelusuran baru dari setiap vertex yang masih belum ditemukan.

DFS dapat menjawab apakah target terjangkau. Sumber valid sudah terjangkau dari dirinya sendiri dengan nol edge. DFS tidak menjamin jalur terpendek: dengan edge `0→1`, `0→2`, dan `1→2` dalam urutan itu, DFS menemukan `2` lewat `0→1→2`, padahal ada edge langsung `0→2`. Gunakan BFS untuk jarak minimum dalam jumlah edge.

### Call stack dan stack eksplisit

Pada versi rekursif, setiap panggilan menyimpan vertex aktif dan posisi loop yang harus dilanjutkan setelah panggilan anak kembali. Pada versi iteratif, simpan informasi itu dalam `struct` bernama `frame`: `vertex` adalah vertex aktif dan `next` adalah indeks tetangga berikutnya. Simpan frame dalam slice: `append` mendorong frame baru, sedangkan memotong elemen terakhir melakukan pop.

Saat masuk ke frame, tandai vertex dan catat preorder. Baca satu tetangga dari frame teratas dan majukan `next` sebelum turun, agar posisi itu tidak diperiksa ulang saat anak selesai. Jika tidak ada lagi tetangga, pop frame. Stack berisi jalur panggilan aktif, bukan sekumpulan semua tetangga yang belum diproses.

## Penelusuran manual

### Frame, preorder, dan status aktif

Untuk `[[1,2],[3],[],[]]`, edge keluar dari `0` menuju `1` lalu `2`; edge keluar dari `1` menuju `3`. Mulai dari `0`. Frame ditulis `(vertex, next)` dari dasar ke puncak:

| Langkah | Stack setelah langkah | Preorder |
| --- | --- | --- |
| Masuk `0` | `[(0,0)]` | `[0]` |
| Baca tetangga pertama `0`, masuk `1` | `[(0,1),(1,0)]` | `[0,1]` |
| Baca tetangga pertama `1`, masuk `3` | `[(0,1),(1,1),(3,0)]` | `[0,1,3]` |
| `3` dan `1` selesai, pop keduanya | `[(0,1)]` | `[0,1,3]` |
| Lanjutkan ke tetangga kedua `0`, masuk `2` | `[(0,2),(2,0)]` | `[0,1,3,2]` |
| `2` dan `0` selesai, pop keduanya | `[]` | `[0,1,3,2]` |

Pada `[[1,2,3],[3],[],[]]`, menumpuk semua tetangga `0` sekaligus dan menandainya terlalu dini bisa membuat `1` melewati `3` yang sudah ditandai. Walaupun tetangga di-push terbalik agar `1` di-pop dulu, mencatat saat pop bisa memberi `[0,1,2,3]`. DFS preorder yang benar turun dari `1` ke `3` dan menghasilkan `[0,1,3,2]`.

Untuk mendeteksi siklus berarah, bedakan tiga status:

| Status | Arti |
| --- | --- |
| Putih | Vertex belum ditemukan. |
| Abu-abu | Vertex masih berada pada stack aktif. |
| Hitam | Semua edge keluar dari vertex sudah diperiksa; frame sudah selesai. |

Pada diamond `0→1, 0→2, 1→3, 2→3`, DFS masuk lewat `1` dan menyelesaikan `3` sebelum pindah ke `2`. Edge `2→3` menuju vertex **hitam**, jadi bukan bukti siklus. Pada `0→1→2→0`, edge `2→0` menuju vertex **abu-abu**. Stack aktif sudah memberi jalur `0→1→2`; edge balik menutup jalur itu menjadi siklus. Self-loop juga mengarah ke vertex abu-abu, yaitu vertex yang sedang diperiksa. `visited` permanen saja tidak dapat membedakan dua jenis edge tersebut.

## Kompleksitas operasi

`V` adalah jumlah vertex, `E` jumlah entri tetangga, dan `h` kedalaman maksimum stack aktif (`h ≤ V`). Big O mengukur pertumbuhan biaya, bukan detik.

| Operasi | Waktu | Ruang tambahan |
| --- | --- | --- |
| Push/pop satu frame pada slice | `O(1)` amortized untuk push, `O(1)` untuk pop | `O(h)` untuk seluruh stack |
| DFS preorder atau keterjangkauan | `O(V + E)` worst-case | `O(V)`, termasuk penanda, stack, dan hasil preorder bila ada |
| Deteksi siklus seluruh graph | `O(V + E)` worst-case | `O(V)` untuk status dan stack |

Setiap vertex masuk paling banyak sekali dan tiap entri tetangga pada baris yang dikunjungi diperiksa paling banyak sekali. Keterjangkauan bisa berhenti saat target ditemukan; deteksi siklus bisa berhenti saat menemukan edge ke vertex aktif.

## Contoh

Jalankan dari [root proyek](../../README.md).

### 01 — DFS rekursif

[`main.go`](contoh/01-dfs-rekursif/main.go) memakai graph pada jejak manual. Fungsi lokal `visit` mengakses `adj`, `visited`, dan `order` dari `main`. Di Go, deklarasikan `var visit func(int)` sebelum menetapkan badan fungsi agar badan itu bisa memanggil `visit` kembali. Program mencatat vertex saat masuk, lalu loop memanggil setiap tetangga yang belum ditemukan secara berurutan.

```sh
go run ./level-2/unit-05-dfs/contoh/01-dfs-rekursif
```

```text
[0 1 3 2]
```

### 02 — DFS iteratif

[`main.go`](contoh/02-dfs-iteratif/main.go) memakai graph yang sama. `enter` menandai dan mencatat vertex saat mendorong frame baru. Loop memproses satu tetangga dari frame teratas pada setiap langkah dan mem-pop frame saat baris tetangganya habis. Indeks `top` dihitung ulang pada tiap iterasi, termasuk setelah `append`.

```sh
go run ./level-2/unit-05-dfs/contoh/02-dfs-iteratif
```

```text
[0 1 3 2]
```

## Kesalahan umum

- Mengurutkan tetangga menurut label atau menggunakan queue padahal preorder harus mengikuti urutan adjacency list.
- Menandai semua tetangga saat mendorongnya sekaligus, sehingga cabang aktif tidak bisa mengunjungi vertex yang sudah ditandai terlalu dini.
- Menghapus `visited` saat kembali untuk traversal biasa atau menganggap semua edge ke vertex yang sudah dikunjungi menandakan siklus.
- Memeriksa siklus hanya dari vertex `0` atau menganggap edge berarah juga bisa dilalui balik.
- Menganggap jalur pertama yang ditemukan DFS adalah jalur terpendek.

## Latihan

Urutan belajar: `01`, `02`, `03`.

| Latihan | Tingkat | Bekal |
| --- | --- | --- |
| [01 — Urutan DFS](latihan/01-urutan-dfs/README.md) | Mudah | [Jejak preorder](#frame-preorder-dan-status-aktif) dan [contoh stack frame](#02--dfs-iteratif): tuntaskan satu cabang sebelum tetangga berikutnya. |
| [02 — Keterjangkauan](latihan/02-keterjangkauan/README.md) | Menengah | [Masuk, turun, dan kembali](#masuk-turun-dan-kembali): ikuti arah edge dan berhenti setelah target ditemukan. |
| [03 — Siklus berarah](latihan/03-siklus-directed/README.md) | **Sulit** | [Jejak status aktif](#frame-preorder-dan-status-aktif) dan [contoh stack frame](#02--dfs-iteratif): bedakan vertex aktif dari vertex selesai. |
