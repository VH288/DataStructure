# Level 3 · Unit 04 — Topological Sort

[Peta belajar](../../README.md)

## Tujuan belajar

- Ubah ketergantungan menjadi edge berarah dan kenali kapan urutannya mustahil.
- Telusuri algoritma Kahn dengan indegree dan DFS dengan postorder.
- Bedakan urutan topologis yang sah dari urutan terkecil secara leksikografis.

## Prasyarat

- [Graph](../../level-2/unit-03-graph/README.md): edge berarah, adjacency list, dan vertex terisolasi.
- [Heap & Priority Queue](../../level-2/unit-02-heap-priority-queue/README.md): mengambil kandidat terkecil lewat min-heap.
- [Stack & Queue](../../level-1/unit-05-stack-queue/README.md): antrean untuk kandidat siap ketika urutan terkecil tidak diminta.
- [Depth-First Search](../../level-2/unit-05-dfs/README.md): status belum dikunjungi, aktif, dan selesai.
- [String](../../level-1/unit-03-string/README.md): membandingkan teks sebagai rune, bukan byte.

## DAG dan urutan sah

Edge `u → v` berarti `u` harus muncul sebelum `v`. **Urutan topologis** memuat setiap vertex tepat sekali dan memenuhi semua edge. Contohnya, jika `u` adalah mata kuliah prasyarat `v`, keduanya harus dijadwalkan dalam urutan itu. Vertex terisolasi tetap dijadwalkan meskipun tidak memiliki aturan posisi.

```text
0 ─┐
   ├─→ 2 ─→ 3
1 ─┘
```

Baik `[0 1 2 3]` maupun `[1 0 2 3]` sah: tidak ada edge yang mengatur posisi relatif `0` dan `1`. Sebaliknya, jika ada siklus `0 → 1 → 0`, masing-masing harus datang lebih dahulu daripada yang lain. Tidak ada urutan sah. Graf berarah tanpa siklus disebut **DAG** (*directed acyclic graph*); hanya DAG yang memiliki urutan topologis.

## Kahn dan himpunan vertex siap

**Indegree** adalah jumlah edge masuk. Selama algoritma Kahn berjalan, indegree yang tersimpan untuk vertex tersisa menghitung edge dari vertex yang **belum** dikeluarkan. Vertex dengan indegree nol siap: semua prasyaratnya sudah terpenuhi. Saat mengeluarkan `u`, kurangi indegree tujuan dari setiap edge keluar `u`; tujuan baru masuk himpunan siap saat hitungannya menjadi nol. Jika edge paralel dipertahankan, hitung dan kurangi semuanya dengan cara yang sama. Jika himpunan siap kosong tetapi masih ada vertex tersisa, setiap vertex tersisa punya pendahulu tersisa. Mengikuti pendahulu terus-menerus pada graf terbatas akhirnya mengulang vertex: ada siklus. Ini juga menjelaskan mengapa Kahn tidak akan buntu di DAG.

Antrean biasa cukup bila hanya perlu urutan yang sah atau ingin tahu apakah ada siklus. Jika diminta urutan **leksikografis terkecil** (nilai terkecil pada posisi pertama yang berbeda), pilih kandidat terkecil dari **semua** vertex yang sedang siap dengan min-heap. Vertex yang belum siap tidak bisa mengisi posisi berikutnya. Di DAG, memilih satu vertex siap tetap menyisakan DAG, jadi pilihan terkecil itu dapat dilanjutkan sampai selesai.

### Jejak Kahn

Untuk graf di atas, tulis himpunan siap sebagai daftar terurut agar mudah dibaca; array internal heap tidak harus terurut penuh.

| Baru dikeluarkan | Perubahan indegree | Siap berikutnya |
| --- | --- | --- |
| Belum ada | `indegree = [0 0 2 1]` | `{0, 1}` |
| `0` | `2`: 2 → 1 | `{1}` |
| `1` | `2`: 1 → 0 | `{2}` |
| `2` | `3`: 1 → 0 | `{3}` |
| `3` | Tidak ada edge keluar | `{}` |

Urutannya `[0 1 2 3]`. Jika hanya ada edge `0 → 1` dan vertex `2` terisolasi, mula-mula `0` dan `2` siap. Sesudah `0`, kandidat baru `1` langsung mengalahkan `2`; mengurutkan kandidat **hanya di awal** tidak cukup.

## DFS dan postorder terbalik

Pada DFS, tandai vertex **aktif** saat masuk dan **selesai** setelah semua tetangganya diproses. Edge menuju vertex aktif menutup siklus karena vertex itu masih berada pada jalur rekursi. Edge menuju vertex selesai tidak menutup siklus dengan sendirinya.

Simpan vertex saat selesai (*postorder*), bukan saat pertama masuk. Untuk setiap edge `u → v` di DAG, `v` sudah selesai ketika `u` dicatat: DFS menuntaskan `v` dari `u` atau telah menuntaskannya dalam kunjungan lain. Maka `v` ada sebelum `u` di postorder; balik slice agar `u` tampil sebelum `v`. Mulai DFS dari setiap vertex yang belum dikunjungi agar seluruh komponen tercakup. Jika terdeteksi siklus, buang postorder parsial.

## Constraint beda pertama dan prefix

Daftar kata yang sudah terurut dapat menjadi sumber edge. Bandingkan **pasangan bersebelahan** sebagai urutan rune:

- `za, zb`: lewati `z` yang sama. Beda pertama memberi `a → b`. Rune `z` tetap menjadi vertex walaupun tidak masuk edge itu. Rune setelah beda pertama tidak menambah aturan: posisi kedua kata sudah diputuskan.
- `ab, abc`: kata pertama merupakan prefix yang lebih pendek. Urutannya valid tanpa edge baru.
- `abc, ab`: kata yang lebih panjang mendahului prefix-nya. Tidak ada alfabet yang bisa membuat ini sah; menemukan siklus saja tidak cukup untuk mengenali kasus ini.

Kumpulkan semua rune sebelum mengurutkan graf. Aturan `a → b` yang muncul dari beberapa pasangan berarti satu constraint yang sama. Jika beberapa rune siap, kode poin Unicode terkecil menentukan posisi berikutnya; ini bukan urutan kamus berdasarkan bahasa.

## Kompleksitas

`V` adalah jumlah vertex dan `E` adalah jumlah edge yang disimpan. Big O mengukur pertumbuhan biaya, bukan detik. Tabel memasukkan graf kerja dan hasil dalam ruang; bila adjacency list sudah tersedia, state tambahannya O(V).

| Pendekatan | Waktu kasus terburuk | Ruang |
| --- | --- | --- |
| Kahn dengan antrean FIFO | O(V+E): tiap vertex dan edge diproses paling banyak sekali | O(V+E) |
| Kahn dengan min-heap | O(V+E+V·log(V+1)): tiap vertex masuk dan keluar heap paling banyak sekali | O(V+E) |
| DFS dengan postorder terbalik | O(V+E): termasuk membalik postorder; stack bisa sedalam V | O(V+E) |

## Contoh

### 01 — Kahn

[Lihat `main.go`](contoh/01-kahn/main.go). Jalankan dari root:

```sh
go run ./level-3/unit-04-topological-sort/contoh/01-kahn
```

```text
[0 1 2 3]
```

Setiap `[2]int` menyimpan `[asal, tujuan]`. Program membangun adjacency list dan indegree dari pasangan tersebut, lalu memakai `container/heap`. `Less` menentukan bahwa angka terkecil berada di puncak. Panggilan `heap.Push` dan `heap.Pop` mengatur ulang heap; metode `Push` dan `Pop` pada tipe slice hanya menambah dan melepas elemen di ujung slice untuk pustaka. Receiver berupa pointer karena kedua metode itu mengubah panjang slice. Hasil mengikuti [jejak Kahn](#jejak-kahn).

### 02 — DFS postorder

[Lihat `main.go`](contoh/02-dfs-postorder/main.go). Jalankan dari root:

```sh
go run ./level-3/unit-04-topological-sort/contoh/02-dfs-postorder
```

```text
urutan DFS: [1 0 2 3]
siklus: true
```

Pada DAG yang sama, DFS mulai dari indeks terkecil dan mengikuti tetangga sesuai urutan edge. Cabang `0 → 2 → 3` selesai dengan urutan `3, 2, 0`. Dari vertex `1`, tetangga `2` sudah selesai; catat `1` sehingga postorder `[3 2 0 1]`. `slices.Reverse` membalik slice hasil menjadi `[1 0 2 3]`. Urutan itu sah, tetapi tidak leksikografis terkecil. Pada graf kedua (`0 → 1 → 0`), kunjungan dari `1` menemukan `0` masih aktif; program mencetak penanda siklus dan tidak mencetak urutan parsial.

## Kesalahan umum

- Membalik arah edge `[kuliah, prasyarat]`. Yang harus tampil lebih dahulu adalah prasyarat. Periksa arah pada jejak; membalik **semua** edge tidak mengubah ada atau tidaknya siklus, jadi tes boolean saja tidak membuktikan arahnya benar.
- Menganggap semua tetangga yang sudah pernah dikunjungi DFS sebagai tanda siklus. Bedakan status aktif dari selesai.
- Mengembalikan prefix hasil Kahn sebagai urutan sah ketika komponen lain masih bersiklus.
- Hanya memasukkan rune yang muncul di edge, atau menambah edge dari setiap perbedaan dalam dua kata.

## Latihan

Urutan belajar: `01`, `02`, `03`.

1. [Urutan topologis](latihan/01-urutan-topologis/README.md) — **Mudah**. Lacak indegree dan pilih vertex siap terkecil: [jejak Kahn](#jejak-kahn) dan [contoh min-heap](#01--kahn).
2. [Jadwal kuliah](latihan/02-jadwal-kuliah/README.md) — **Menengah**. Ubah prasyarat menjadi edge dan periksa siklus di seluruh graf: [DAG dan urutan sah](#dag-dan-urutan-sah) serta [Kahn dengan antrean](#kahn-dan-himpunan-vertex-siap).
3. [Alfabet asing](latihan/03-alfabet-asing/README.md) — **Sulit**. Bentuk graf rune dari [beda pertama dan prefix](#constraint-beda-pertama-dan-prefix), lalu terapkan [pemilihan kandidat terkecil](#01--kahn).
