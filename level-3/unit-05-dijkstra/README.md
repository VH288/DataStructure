# Level 3 · Unit 05 — Dijkstra's Algorithm

[Peta belajar](../../README.md)

## Tujuan belajar

- Bedakan jalur dengan edge paling sedikit dari jalur dengan biaya paling kecil.
- Telusuri perubahan jarak dan kenali entri min-heap yang tidak berlaku lagi.
- Gunakan jarak akhir untuk menghitung waktu tiba atau menyusun kembali satu jalur terpendek.

## Prasyarat

- [Graph](../../level-2/unit-03-graph/README.md): arah edge dan cara membaca adjacency list.
- [Breadth-First Search](../../level-2/unit-04-bfs/README.md): mengapa antrean FIFO menemukan jumlah langkah minimum.
- [Heap & Priority Queue](../../level-2/unit-02-heap-priority-queue/README.md): mengambil kandidat berprioritas terkecil dengan `container/heap`.

## Biaya jalur, bukan jumlah langkah

Anggap bobot edge sebagai waktu perjalanan satu arah. Biaya sebuah jalur adalah **jumlah bobot** semua edge yang dilalui. Pada graf berikut, `0 → 1 → 3` memerlukan dua langkah dan biaya `4 + 1 = 5`. Memutar lewat `0 → 2 → 1 → 3` justru lebih cepat: tiga langkah, tetapi biayanya `1 + 2 + 1 = 4`.

| Dari | Ke | Bobot |
| --- | --- | --- |
| 0 | 1 | 4 |
| 0 | 2 | 1 |
| 2 | 1 | 2 |
| 1 | 3 | 1 |
| 2 | 3 | 5 |

BFS memproses graf per **jumlah langkah**. Jika semua bobot sama, jalur dengan langkah paling sedikit juga berbiaya minimum; kalikan jumlah langkah dengan bobot untuk mendapat biayanya. Jika bobot berbeda seperti di atas, urutan FIFO tidak cukup. **Dijkstra** memilih vertex berdasarkan **total biaya sementara dari sumber**, bukan urutan penemuan atau bobot satu edge terakhir.

Graf latihan berarah, dengan vertex `0` sampai `n-1`. Di Go, satu `[3]int` berisi `[asal, tujuan, bobot]`, sedangkan `[][3]int` adalah slice berisi edge tersebut. Simpan edge hanya pada daftar keluar milik asal. Dua edge dari asal ke tujuan yang sama boleh berbeda bobot; self-loop juga boleh. Semua bobot **nonnegatif**, termasuk nol.

## Relaksasi dan entri kedaluwarsa

`dist[v]` menyimpan biaya terkecil **yang sudah ditemukan** dari sumber ke `v`. Mula-mula hanya sumber yang punya rute: diam di tempat berbiaya `0`. Contoh memakai `-1` untuk vertex yang belum tercapai. Itu penanda, bukan jarak negatif: jangan menambah bobot ke penanda ini (atau ke sentinel tak hingga).

Ketika memproses vertex `u` dengan jarak `d`, edge `u → v` berbobot `w` menawarkan biaya `d + w`. Jika `v` belum tercapai atau tawaran ini **lebih kecil** daripada `dist[v]`, perbarui jaraknya. Operasi membandingkan dan memperbaiki jarak ini disebut **relaksasi**. Pada graf di atas, tawaran pertama untuk `1` adalah `4`, tetapi lewat `2` biayanya menjadi `1 + 2 = 3`.

Min-heap menyimpan pasangan `(vertex, jarak saat dimasukkan)` dengan prioritas pada jarak terkecil. Pada versi *lazy*, dorong entri baru setiap kali jarak membaik; tidak perlu mencari dan menghapus entri lama di tengah heap. Saat mengambil entri, bandingkan jarak tersimpannya dengan `dist[vertex]`. Jika berbeda, itu **entri kedaluwarsa** (*stale entry*): lewati tanpa memindai tetangganya lagi.

**Mengapa pengambilan minimum aman?** Misalkan entri yang masih berlaku untuk `u` baru diambil, tetapi ada rute ke `u` yang lebih murah. Pada rute itu, lihat vertex pertama yang belum difinalkan. Pendahulunya sudah diproses, jadi relaksasi sudah menawarkan biaya paling banyak sebesar biaya prefix sampai vertex tersebut. Karena sisa perjalanan tidak berbobot negatif, prefix itu sudah lebih murah daripada jarak `u`. Kandidat yang lebih murah itu seharusnya diambil lebih dahulu. Jadi jarak `u` sudah final. Sumber menjadi titik awal argumen dengan biaya `0`.

Kita boleh berhenti untuk **satu target** ketika entri target yang masih berlaku diambil, bukan ketika target pertama kali ditemukan. Jika ada edge negatif, biaya prefix bisa lebih besar daripada biaya akhirnya; argumen minimum tadi runtuh. Edge negatif berada di luar kontrak unit ini, bukan kasus yang didukung diam-diam.

## Jejak dari sumber 0

Baca pasangan sebagai `(vertex, jarak)`. Saat jarak seri, contoh heap mengambil indeks vertex terkecil supaya jejaknya tetap. Aturan seri ini tidak diperlukan untuk mendapat biaya minimum.

| Entri diambil | Apa yang terjadi | `dist` setelah langkah |
| --- | --- | --- |
| Belum ada | Masukkan `(0,0)` | `[0 -1 -1 -1]` |
| `(0,0)` | Tawarkan `4` ke `1` dan `1` ke `2` | `[0 4 1 -1]` |
| `(2,1)` | Perbaiki `1` lewat `2`; temukan `3` dengan biaya `6` | `[0 3 1 6]` |
| `(1,3)` | Ke `3`, tawaran `3 + 1 = 4` mengalahkan `6` | `[0 3 1 4]` |
| `(1,4)` | Kedaluwarsa: jarak `1` sekarang `3` | `[0 3 1 4]` |
| `(3,4)` | Jarak `3` final; tidak ada edge keluar | `[0 3 1 4]` |
| `(3,6)` | Kedaluwarsa: jarak `3` sekarang `4` | `[0 3 1 4]` |

### Dari jarak ke waktu jaringan

Jika sinyal boleh menyebar melalui beberapa edge sekaligus, setiap vertex menerima sinyal pada waktu sebesar **jarak minimumnya sendiri**. Untuk mengetahui kapan **semua** sudah menerima, ambil waktu terlama di antara waktu tiba itu, bukan jumlahnya. Pada graf di atas jawabannya `4`, bukan bobot edge terbesar `5` atau tawaran sementara terbesar `6`. Jika ada satu vertex dengan jarak `-1`, sinyal tidak pernah mencapai semuanya. Jarak `0` berbeda: sinyal sudah sampai tanpa menghabiskan waktu.

## Kompleksitas operasi

`V` menyatakan jumlah vertex, `E` jumlah edge (termasuk yang paralel), dan `P` jumlah vertex pada jalur keluaran. Big O membandingkan pertumbuhan biaya, bukan detik.

| Pekerjaan | Waktu kasus terburuk | Ruang yang dipakai |
| --- | --- | --- |
| Bangun adjacency list dan siapkan jarak | O(V+E) | O(V+E) |
| Dijkstra dengan min-heap lazy, termasuk persiapan | O((V+E) log(V+E)) | O(V+E) untuk graf, jarak, dan heap |
| Dijkstra dengan pemindaian minimum tanpa heap (contoh 02) | O(V²+E) | O(V) di luar adjacency list |
| Periksa seluruh waktu tiba sesudah Dijkstra | O(V) | O(1) tambahan |
| Ikuti parent dan balik satu jalur | O(P) | O(P) hasil, di luar tabel parent O(V) |

Dengan heap, setiap vertex yang tercapai memindai edge keluarnya sekali. Tiap perbaikan datang dari satu edge yang dipindai, jadi ada paling banyak `E+1` entri yang pernah dimasukkan, termasuk sumber. Entri lama ikut dihitung; ukuran heap tidak harus terbatas pada `V`. Operasi heap memerlukan paling banyak O(log(E+2)) per entri untuk menata posisinya (`append` amortized O(1)). Ini memberi O(V+E+(E+1) log(E+2)) waktu, yang biasa diringkas seperti pada tabel.

## Contoh

### 01 — Relaksasi

[`main.go`](contoh/01-relaksasi/main.go) membangun adjacency list dari edge pada tabel. `Less` membandingkan jarak yang tersimpan di entri, bukan membaca `dist` yang terus berubah. Panggil `heap.Push` dan `heap.Pop` agar pustaka menata heap; metode `Push`/`Pop` pada `*minHeap` mengubah panjang slice dari ujungnya. Jalankan dari root:

```sh
go run ./level-3/unit-05-dijkstra/contoh/01-relaksasi
```

```text
0 -> 1: -1 menjadi 4
0 -> 2: -1 menjadi 1
2 -> 1: 4 menjadi 3
2 -> 3: -1 menjadi 6
1 -> 3: 6 menjadi 4
lewati 1: jarak lama 4, sekarang 3
lewati 3: jarak lama 6, sekarang 4
jarak: [0 3 1 4]
```

### 02 — Rekonstruksi jalur

[`main.go`](contoh/02-rekonstruksi-jalur/main.go) memakai graf yang sama. Agar perubahan parent mudah dilihat, contoh kecil ini mencari jarak minimum dengan memindai slice, tanpa heap. Pemilihannya tetap berdasarkan jarak seperti pada Dijkstra; untuk target kompleksitas latihan, gunakan min-heap seperti contoh 01.

```sh
go run ./level-3/unit-05-dijkstra/contoh/02-rekonstruksi-jalur
```

```text
jalur: [0 2 1 3]
biaya: 4
```

### Parent hanya saat jarak membaik

Saat `3` pertama ditemukan dari `2`, `parent[3] = 2` mencatat rute berbiaya `6`. Tawaran lewat `1` berbiaya `4`, sehingga **jarak dan parent** berubah bersama: sekarang `parent[3] = 1`. Menelusuri parent dari target menghasilkan `3, 1, 2, 0`; `slices.Reverse` membalik slice itu menjadi jalur dari sumber. Tidak perlu menyimpan salinan seluruh jalur di setiap entri heap.

Jangan menimpa parent pada biaya **seri**. Misalnya `0 → 1` berbobot `1`, sedangkan `1 → 2` dan `2 → 1` masing-masing berbobot `0`. Setelah `parent[1] = 0` dan `parent[2] = 1`, tawaran balik dari `2` ke `1` tetap berbiaya `1`. Jika diterima, `parent[1] = 2` dan penelusuran mundur akan berputar `1, 2, 1, …`. Dengan perbaikan ketat, parent menunjuk ke vertex yang sudah diproses lebih dahulu. Jika ada beberapa jalur optimum, `ShortestPath` boleh mengembalikan salah satunya; tidak ada aturan harus memilih indeks terkecil.

## Kesalahan umum

- Menandai vertex final saat **dimasukkan** ke heap: itu membekukan biaya `4` untuk `1` sebelum rute berbiaya `3` ditemukan.
- Membaca bobot `0` sebagai tanda tidak ada edge, atau `dist[v] == 0` sebagai tanda belum dikunjungi. Sumber dan tetangga berbiaya nol sama-sama bisa punya jarak nol.
- Menambah edge balik yang tidak tercantum. Adanya rute `0 → 3` tidak memberi rute `3 → 0`.
- Mengembalikan biaya yang sudah diperbaiki tetapi jalurnya masih mengikuti parent lama. Jumlah bobot jalur harus cocok dengan biaya yang dilaporkan.

## Latihan

Urutan belajar: `01`, `02`, `03`.

1. [Semua jarak](latihan/01-semua-jarak/README.md) — **Mudah**. Pisahkan vertex tak terjangkau dari jarak nol, lalu ikuti [relaksasi dan entri kedaluwarsa](#relaksasi-dan-entri-kedaluwarsa) pada [jejak dari sumber 0](#jejak-dari-sumber-0).
2. [Network delay](latihan/02-network-delay/README.md) — **Menengah**. Tentukan waktu tiba terakhir tanpa mengabaikan vertex terisolasi: [dari jarak ke waktu jaringan](#dari-jarak-ke-waktu-jaringan).
3. [Jalur terpendek](latihan/03-jalur-terpendek/README.md) — **Sulit**. Kembalikan rute beserta biayanya dan hindari siklus berbobot nol saat merekonstruksi: [parent hanya saat jarak membaik](#parent-hanya-saat-jarak-membaik).
