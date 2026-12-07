# Unit 02 — Heap & Priority Queue

## Tujuan belajar

- Petakan node complete binary tree ke indeks slice tanpa pointer per node.
- Jaga aturan min-heap dengan sift-up dan sift-down.
- Gunakan `container/heap` untuk mengambil task berdasarkan prioritas dan aturan seri.
- Pilih isi heap sesuai masalah: batas nilai terbesar atau kandidat dari beberapa list terurut.

## Prasyarat

- [Level 1, Unit 01 — Big O](../../level-1/unit-01-big-o/README.md): bedakan pertumbuhan logaritmik dan linear.
- [Level 1, Unit 02 — Array & Dynamic Array](../../level-1/unit-02-array-dynamic-array/README.md): gunakan indeks, `len`, `cap`, dan `append`.
- [Level 2, Unit 01 — Tree & Binary Search Tree](../unit-01-tree-bst/README.md): kenali root, parent, dan anak. Aturan BST tidak dipakai di sini.

## Teori

### Bentuk heap dan pemetaan indeks

Binary heap punya dua aturan yang berbeda: **bentuk** tree dan **urutan** nilainya. Bentuknya adalah *complete binary tree*: semua tingkat selain yang terakhir penuh, dan tingkat terakhir diisi dari kiri tanpa celah. Dengan menyimpan node tingkat demi tingkat dari kiri ke kanan, posisi node dalam slice sudah menentukan link-nya.

```text
       1 (0)
      /     \
   5 (1)   2 (2)
   /
8 (3)

slice: [1 5 2 8]    angka dalam kurung: indeks
```

Untuk node di indeks `i`, anak kiri ada di `2*i + 1`, anak kanan di `2*i + 2`, dan parent di `(i - 1) / 2` dengan pembagian integer. Rumus parent hanya berlaku untuk `i > 0`; anak hanya ada jika indeksnya kurang dari `len(data)`.

Dalam **min-heap**, parent tidak lebih besar dari setiap anaknya, sehingga minimum selalu ada di root (indeks `0`). Dalam **max-heap**, aturannya dibalik sehingga maksimum ada di root. Nilai boleh sama. Heap bukan slice terurut: `5` muncul sebelum `2` pada diagram karena keduanya bersaudara, bukan pasangan parent dan anak. Tidak seperti BST, heap tidak memberi aturan yang mengizinkan pencarian nilai sembarang dengan membuang satu subtree.

### Sift-up dan sift-down

- **Sisip (`Push`)**: tambahkan nilai ke ujung slice agar bentuk tree tetap lengkap. Jika nilai itu melanggar aturan terhadap parent, tukar keduanya. Ulangi ke atas (*sift-up*) sampai posisi benar atau mencapai root.
- **Ambil minimum (`Pop`)**: simpan nilai root, pindahkan elemen terakhir ke root, lalu pendekkan slice. Jika masih ada anak yang lebih kecil, tukar dengan **anak terkecil** dan lanjutkan ke bawah (*sift-down*). Memilih anak kiri tanpa membandingkan anak kanan bisa langsung melanggar aturan terhadap anak kanan.
- **Lihat minimum (`Peek`)**: baca root tanpa menghapusnya. Periksa panjang lebih dulu sebelum membaca indeks `0`; pada API latihan, hasil `(0, false)` berarti kosong, bukan nilai minimum `0`.

Setiap perbaikan mengikuti satu jalur. Bentuk tree lengkap membatasi panjang jalur karena kapasitas node per tingkat berlipat dua. Pada satu elemen, `Pop` membuat heap kosong tanpa perlu sift-down.

### Priority queue dan `container/heap`

Antrean biasa mendahulukan elemen yang masuk lebih dulu. **Priority queue** mendahulukan elemen yang dianggap paling penting oleh aturan pembanding. Pada contoh task di unit ini, angka prioritas lebih kecil didahulukan. Jika angkanya sama, bandingkan `ID` secara leksikografis (`<` pada string Go). Heap tidak otomatis menjaga urutan masuk untuk nilai yang setara.

Pustaka standar `container/heap` mengatur perpindahan elemen lewat `heap.Interface`. Tipe koleksi menyediakan `Len() int`, `Less(i, j int) bool`, `Swap(i, j int)`, `Push(x any)`, dan `Pop() any`. `Less` harus mengatakan apakah elemen `i` didahulukan dari elemen `j` secara konsisten. Nilai setara tidak dianggap lebih kecil (`Less` bernilai `false` untuk keduanya).

Jalankan `heap.Init(&q)` jika slice awal sudah berisi data yang belum memenuhi aturan heap. Untuk operasi berikutnya, panggil **`heap.Push(&q, x)` dan `heap.Pop(&q)`**, bukan langsung `q.Push(x)` dan `q.Pop()`: metode `Push` hanya menambahkan ke ujung, dan metode `Pop` hanya mengambil dari ujung setelah pustaka memindahkan root ke sana. Jangan panggil `heap.Pop` ketika kosong.

`any` menerima nilai bertipe apa pun. Pada contoh, `x.(task)` membaca `x` sebagai `task`; tipe yang salah akan panic. Receiver `*taskQueue` pada kedua metode yang mengubah panjang slice memungkinkan pembaruan panjang terlihat oleh pemanggil.

## Penelusuran manual

### Heap batas dan kandidat list

**Heap batas.** Cari nilai terbesar ke-2 dari `3, 2, 5`. Setelah membaca `3` dan `2`, kedua nilai masih layak disimpan; puncak min-heap adalah `2`, batas terbawah dari dua nilai terbaik sejauh ini. Saat `5` datang, `5` melewati batas itu, jadi `2` keluar dan puncak baru adalah `3`. Nilai yang tidak melewati batas tidak bisa memperbesar nilai terbesar ke-2. Posisi duplikat tetap dihitung: dua `5` yang masuk pada posisi berbeda dapat sama-sama menempati dua posisi teratas.

**Kandidat list.** Untuk `[[1,4],[],[2,6]]`, kandidat awal adalah `1` dari list indeks `0` dan `2` dari list indeks `2`. List kosong tidak menyumbang kandidat. Setelah mengambil `1`, masukkan `4` dari list indeks `0`, bukan dari list yang berisi `2`. Karena tiap list sudah terurut, elemen setelah kandidatnya tidak mungkin lebih kecil dari kandidat tersebut. Simpan nilai, indeks list, dan indeks elemen agar tahu dari mana kandidat berikutnya berasal. Saat suatu list habis, tidak ada pengganti untuk kandidatnya.

## Kompleksitas operasi

Big O membandingkan pertumbuhan biaya, bukan durasi dalam detik. `n` adalah jumlah elemen yang sedang disimpan. Heap iteratif memakai ruang penyimpanan `O(n)`; di luar slice penyimpanannya, sift-up dan sift-down memakai `O(1)` ruang tambahan.

| Operasi | Waktu | Alasan |
| --- | --- | --- |
| `Peek`, `Len` | `O(1)` | Akses indeks atau panjang slice. |
| `Push` | `O(log(n+1))` untuk sift-up | `append` dapat menyalin `O(n)` elemen saat kapasitas habis, tetapi biayanya `O(1)` secara amortisasi sebelum memperhitungkan sift-up. |
| `Pop` | `O(log(n+1))` terburuk untuk `n >= 1`; kosong `O(1)` pada heap manual | Perbaiki paling banyak satu jalur turun. |
| `heap.Init` | `O(n)` | Mulai dari parent terbawah; sebagian besar node dekat dasar dan tidak bisa turun jauh. |

## Contoh

Jalankan dari [root proyek](../../README.md).

### 01 — Min-heap manual

[`main.go`](contoh/01-min-heap-manual/main.go) menyisipkan `5`, `2`, `8`, lalu `1`. Nilai `1` mulai dari indeks `3`, bertukar dengan `5`, lalu bertukar dengan `2`. Slice heap menjadi `[1 2 8 5]`, bukan `[1 2 5 8]`. Saat `1` diambil, `5` mengisi root dan turun bertukar dengan `2`. Program hanya memanggil `popMin` ketika slice tidak kosong. Ia mengumpulkan minimum dari setiap pengambilan ke slice terpisah; yang terurut adalah hasil pengambilan, bukan slice heap.

```sh
go run ./level-2/unit-02-heap-priority-queue/contoh/01-min-heap-manual
```

```text
[1 2 5 8]
```

### 02 — Priority queue

[`main.go`](contoh/02-priority-queue/main.go) memulai dengan `arsip` (prioritas `2`) dan `laporan` (prioritas `1`), lalu menambahkan `cadangan` (prioritas `1`). `heap.Init` menyiapkan slice awal, dan `heap.Push` memperbaiki posisi task baru. `cadangan` didahulukan dari `laporan` meski masuk belakangan karena `Less` membandingkan `ID` saat prioritas sama. Hasil dicetak sebagai daftar `{ID Priority}`.

```sh
go run ./level-2/unit-02-heap-priority-queue/contoh/02-priority-queue
```

```text
[{cadangan 1} {laporan 1} {arsip 2}]
```

## Kesalahan umum

- Menganggap setiap elemen slice lebih kecil dari tetangga kanannya, padahal aturan heap hanya mengikat parent dan anak.
- Mencari parent root atau membaca anak kanan yang tidak ada.
- Menghapus root dengan menggeser seluruh slice; bentuk tetap lengkap tetapi biaya membesar dan urutan heap belum tentu benar.
- Memakai metode internal `Push` atau `Pop` sebagai pengganti fungsi dari `container/heap`.
- Menyimpan seluruh input saat hanya butuh batas `k`, atau memasukkan seluruh isi list sekaligus saat satu kandidat per list cukup.

## Latihan

Urutan belajar: `01`, `02`, `03`.

| Latihan | Tingkat | Bekal |
| --- | --- | --- |
| [01 — Min-heap](latihan/01-min-heap/README.md) | Mudah | Pemetaan indeks dan [sift-up/sift-down](#sift-up-dan-sift-down) untuk menjaga minimum. |
| [02 — Terbesar ke-k](latihan/02-terbesar-ke-k/README.md) | Menengah | Min-heap sebagai batas dari `k` nilai terbesar pada [jejak heap batas](#heap-batas-dan-kandidat-list). |
| [03 — Gabung k list](latihan/03-gabung-k-list/README.md) | **Sulit** | Kandidat dari tiap list dan asalnya pada [jejak kandidat list](#heap-batas-dan-kandidat-list). |
