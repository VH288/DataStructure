# Unit 03 — Graph

## Tujuan belajar

- Bedakan vertex, edge, arah, dan bobot.
- Pilih adjacency list atau adjacency matrix sesuai operasi yang dibutuhkan.
- Kenali self-loop, parallel edge, vertex terisolasi, dan komponen terhubung.
- Telusuri satu komponen dengan stack tanpa mengunjungi vertex yang sama berulang kali.

## Prasyarat

- [Level 1, Unit 01 — Big O](../../level-1/unit-01-big-o/README.md): bandingkan biaya menurut ukuran graph.
- [Level 1, Unit 02 — Array & Dynamic Array](../../level-1/unit-02-array-dynamic-array/README.md): baca slice dan indeksnya.
- [Level 1, Unit 05 — Stack & Queue](../../level-1/unit-05-stack-queue/README.md): gunakan stack LIFO untuk menyimpan vertex yang belum diproses.

## Teori

### Vertex, edge, arah, dan bobot

**Vertex** (simpul) adalah objek, dan **edge** (sisi) adalah hubungan antarobjek. Misalnya, stasiun dapat menjadi vertex dan jalur kereta menjadi edge. Di unit ini, graph dengan `n` vertex memakai label `0` sampai `n-1`. Untuk API yang menerima `n` dan daftar edge, `n >= 0` dan kedua endpoint setiap edge berada dalam rentang itu adalah prasyarat.

- **Undirected**: edge `0 — 1` bisa dilalui dari kedua arah. **Directed**: edge `0 → 1` tidak menyiratkan edge `1 → 0`.
- **Unweighted**: edge hanya menyatakan hubungan. **Weighted**: setiap edge menyimpan nilai seperti jarak atau biaya. Arah dan bobot adalah dua pilihan terpisah; seluruh program unit ini memakai edge tak berbobot.
- **Self-loop** adalah edge dari vertex ke dirinya sendiri. **Parallel edge** adalah beberapa edge yang menghubungkan endpoint yang sama (dengan arah sama bila directed). Graph dengan parallel edge disebut *multigraph*; unit ini tidak menghapus kemunculan berulang.
- **Vertex terisolasi** tidak memiliki edge yang masuk atau keluar. Pada graph undirected, ia tetap membentuk satu **komponen terhubung** sendiri. Secara umum, satu komponen adalah kelompok maksimal vertex yang saling bisa dicapai lewat edge undirected. Konsep ini tidak langsung diterapkan pada graph directed tanpa menentukan arti keterhubungannya.

### Adjacency list dan matrix

**Adjacency list** menyimpan daftar tetangga untuk tiap vertex. Di Go, `[][]int` adalah slice yang elemennya juga slice: `adj[u]` berisi vertex yang bisa dituju langsung dari `u`. Slice luar punya satu baris untuk tiap vertex, termasuk yang tidak punya tetangga. Baris `nil` dan baris kosong sama-sama tidak memiliki elemen. `[][2]int` adalah slice berisi pasangan endpoint; setiap pasangan adalah array dengan tepat dua elemen.

Untuk edge undirected `(u,v)`, simpan `v` pada baris `u` dan `u` pada baris `v`. Ini dua entri untuk satu edge, termasuk bila `u == v`: self-loop menambahkan dua entri di baris yang sama. Untuk edge directed `u → v`, hanya baris `u` yang menerima entri. Karena itu, baris kosong pada graph directed berarti tidak ada edge **keluar**, bukan pasti terisolasi. Di sini daftar tetangga menyimpan kemunculan menurut urutan edge masukan, tanpa sorting atau deduplikasi.

**Adjacency matrix** memakai tabel `n × n`: nilai `1` di `matrix[u][v]` berarti ada edge dari `u` ke `v`, dan `0` berarti tidak ada. Matriks undirected simetris terhadap diagonal; matriks directed belum tentu. Self-loop menempati diagonal. Matriks `0/1` tidak membedakan satu edge dari beberapa parallel edge; gunakan hitungan jika perlu menyimpan jumlahnya. Pada graph berbobot, representasi harus membedakan edge berbobot nol dari edge yang tidak ada.

## Penelusuran manual

### Komponen dengan stack

```text
0 — 1 — 2     3
```

Mulai pemindaian label dari `0`. Belum ada vertex yang ditemukan, jadi `0` membuka komponen pertama. Setelah `0` diproses, stack berisi `1`; setelah `1` diproses, stack berisi `2`. Edge balik ke `0` atau `1` diabaikan karena vertex itu sudah ditandai. Ketika stack habis, lanjutkan pemindaian label: lewati `1` dan `2`, lalu buka komponen kedua dari `3`. Hasilnya `2` komponen.

`visited` menandai vertex yang **sudah ditemukan**, bukan hanya yang selesai diproses. Tandai saat memasukkan ke stack agar cycle, self-loop, dan parallel edge tidak menyebabkan vertex yang sama dimasukkan lagi.

```text
bangun adjacency; visited semua false; komponen = 0
untuk setiap vertex s:
  jika visited[s]: lanjut
  komponen++; visited[s] = true; stack = [s]
  selama stack tidak kosong:
    v = pop stack
    untuk setiap tetangga u dari v:
      jika belum visited[u]: visited[u] = true; push u
```

Unit berikutnya membahas traversal dengan queue (BFS), lalu traversal mendalam dengan stack atau rekursi (DFS). Untuk menghitung komponen di sini, urutan kunjungan dalam satu komponen tidak memengaruhi hasil.

## Kompleksitas operasi

`V` adalah jumlah vertex dan `E` jumlah edge masukan. Pada list undirected ada `2E` entri. `deg(u)` di tabel adalah jumlah entri tetangga pada baris `u` (derajat keluar untuk directed). Big O menyatakan pertumbuhan biaya, bukan durasi dalam detik.

| Operasi | Adjacency list | Adjacency matrix |
| --- | --- | --- |
| Bangun dari daftar edge | `O(V + E)` waktu; `append` dihitung secara amortisasi | `O(V² + E)` waktu, termasuk inisialisasi sel |
| Ruang penyimpanan | `O(V + E)` | `O(V²)` |
| Periksa apakah `u → v` ada | Pindai baris `u`: `O(deg(u))`, dengan cek indeks `O(1)` | Akses satu sel: `O(1)` |
| Pindai tetangga `u` | `O(deg(u))` | Pindai `V` sel: `O(V)` |
| Hitung komponen undirected | `O(V + E)` waktu | `O(V²)` waktu |

Penelusuran komponen memakai `O(V)` ruang tambahan di luar representasi graph: satu penanda per vertex dan paling banyak `V` vertex di stack. List menghemat ruang jika graph jarang memiliki edge; matrix berguna bila pengecekan edge langsung lebih penting dan ruang kuadratik masih layak.

## Contoh

Jalankan dari [root proyek](../../README.md).

### 01 — Adjacency list

[`main.go`](contoh/01-adjacency-list/main.go) menampilkan graph dengan empat vertex dan edge undirected `(0,1)` serta `(1,2)`. Baris `1` berisi `0` dan `2`, sedangkan baris `3` tetap ada meski kosong. `range` pada slice mengunjungi indeks `0` sampai `3` secara berurutan.

```sh
go run ./level-2/unit-03-graph/contoh/01-adjacency-list
```

```text
0: [1]
1: [0 2]
2: [1]
3: []
```

### 02 — Directed dan undirected

[`main.go`](contoh/02-directed-dan-undirected/main.go) mencetak dua matriks untuk graph berisi vertex `0` dan `1`. Pada keduanya, sel baris `0`, kolom `1` bernilai `1`. Hanya versi undirected `0 ↔ 1` yang juga mengisi baris `1`, kolom `0` dengan `1`.

```sh
go run ./level-2/unit-03-graph/contoh/02-directed-dan-undirected
```

```text
directed (0 → 1):
[0 1]
[0 0]
undirected (0 ↔ 1):
[0 1]
[1 0]
```

## Kesalahan umum

- Membuat baris hanya untuk vertex yang muncul dalam edge, sehingga vertex terisolasi hilang.
- Menambahkan arah balik pada graph directed, atau hanya satu arah pada graph undirected.
- Mengurutkan atau membuang tetangga duplikat ketika kontrak meminta urutan dan semua kemunculan.
- Menganggap dua baris matriks directed pasti simetris.
- Menjalankan penelusuran dari satu vertex saja untuk menghitung seluruh komponen.

## Latihan

Urutan belajar: `01`, `02`, `03`.

| Latihan | Tingkat | Bekal |
| --- | --- | --- |
| [01 — Bangun graph](latihan/01-bangun-graph/README.md) | Mudah | [Adjacency list](#adjacency-list-dan-matrix): isi dua arah dan pertahankan vertex terisolasi. |
| [02 — Periksa edge](latihan/02-periksa-edge/README.md) | Menengah | [Arah edge](#02--directed-dan-undirected) dan pemindaian satu baris tetangga. |
| [03 — Komponen terhubung](latihan/03-komponen-terhubung/README.md) | **Sulit** | [Komponen dengan stack](#komponen-dengan-stack): tandai saat ditemukan dan lanjutkan ke vertex yang belum dikunjungi. |
