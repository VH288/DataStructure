# Unit 06 — Linked List

## Tujuan belajar

- Baca dan bangun singly linked list dengan `struct`, pointer, dan `nil`.
- Sisipkan, hapus, dan balik node dengan mengubah link, bukan menggeser nilai.
- Bedakan rantai asiklik dari rantai bersiklus dan jelaskan biaya setiap operasi.

## Prasyarat

- [Unit 01 — Big O](../unit-01-big-o/README.md): bedakan ruang tambahan dari ruang output.
- [Unit 02 — Array & Dynamic Array](../unit-02-array-dynamic-array/README.md): bandingkan akses indeks dan biaya geser pada slice.

## Teori

### Node, head, dan traversal

Singly linked list terdiri dari **node**. Setiap node menyimpan nilai dan satu link ke node berikutnya; tidak ada link untuk mundur. `head` menunjuk node pertama, dan `head == nil` berarti list kosong.

```go
type Node struct {
	Value int
	Next  *Node
}
```

`struct` mengelompokkan field. `*Node` adalah tipe pointer ke `Node`; nilai awalnya `nil`, artinya tidak menunjuk node apa pun. `&Node{Value: 10}` membuat node bernilai `10` dan menghasilkan pointer ke node itu; `Next` yang tidak diisi tetap `nil`. Jika `p` tidak `nil`, Go mengizinkan `p.Next` sebagai singkatan `(*p).Next`. Menyalin pointer tidak menyalin node: kedua pointer masih bisa merujuk objek yang sama, sehingga perubahan field tampak melalui keduanya.

```text
head → [10] → [20] → [30] → nil
```

**Traversal** berarti mengunjungi node dengan mulai dari `head` lalu mengikuti `Next`. Pada list asiklik, loop bisa berhenti ketika pointer menjadi `nil`. Nilai `0` atau nilai yang berulang tetap sah; akhir list ditandai pointer, bukan nilai.

### Sisip, hapus, dan ubah head

Untuk menyisipkan node setelah node yang sudah diketahui, sambungkan `Next` node baru ke penerus lama sebelum mengalihkan link dari pendahulunya. Untuk menghapus penerus, sambungkan pendahulu langsung ke node sesudah penerus tersebut. Pastikan penerus ada sebelum membaca field-nya. Jika yang disisipkan atau dihapus berada di depan, perbarui `head` karena tidak ada node pendahulu.

Mengubah link pada lokasi yang sudah diketahui tidak menggeser node lain. Namun jika hanya diberi indeks atau nilai yang akan dicari, penelusuran dari `head` umumnya tetap perlu. Slice unggul untuk akses acak dan biasanya lebih ramah cache karena elemennya bersebelahan di backing array. Node list tidak harus bersebelahan dan tiap node membutuhkan ruang untuk menyimpan `Next`.

### List asiklik dan siklus

Rantai **asiklik** mencapai `nil`. Siklus terjadi ketika mengikuti `Next` membawa kita kembali ke node yang pernah dikunjungi; bahkan sebuah node bisa menunjuk dirinya sendiri. Loop yang hanya menunggu `nil` tidak akan selesai pada rantai bersiklus. Bandingkan pointer untuk mengenali node yang sama. Dua node berbeda boleh menyimpan `Value` yang sama.

## Penelusuran manual

### Simpan link sebelum reverse

Pada `1 → 2 → 3 → nil`, mulai dengan bagian selesai kosong dan pointer aktif di node `1`. Simpan `Next` lama (`2`) **sebelum** mengubah link dari `1`. Sesudah iterasi pertama, bagian selesai adalah `1 → nil`, bagian tersisa `2 → 3 → nil`. Jika link lama tidak disimpan, pointer aktif tidak lagi bisa menemukan `2` lewat link itu. Invariant-nya: bagian selesai sudah terbalik dan bagian tersisa tetap dapat dijangkau tanpa menyalin node.

## Kompleksitas operasi

Big O mengukur pertumbuhan biaya, bukan detik. Di sini `n` adalah jumlah node list (untuk siklus, jumlah node berbeda yang terjangkau).

| Operasi | Waktu | Ruang tambahan di luar input/output |
| --- | --- | --- |
| Baca head | `O(1)` | `O(1)` |
| Akses indeks atau cari nilai dari head | `O(n)` terburuk | `O(1)` |
| Kunjungi semua node asiklik | `O(n)` | `O(1)` tanpa mengumpulkan hasil |
| Sisip/hapus setelah pendahulu diketahui | `O(1)` | `O(1)` |
| Bangun dari `n` nilai dengan menyimpan pointer node terakhir | `O(n)` | `O(1)` di luar `O(n)` node hasil |
| Balik link di tempat | `O(n)` | `O(1)` |
| Deteksi siklus dengan dua kecepatan | `O(n)` | `O(1)` |

## Contoh

Jalankan perintah berikut dari [root proyek](../../README.md). Setiap contoh punya tipe `Node` sendiri; jalankan dari foldernya tanpa mengimpor contoh atau latihan lain.

### 01 — Bangun dan traversal

[`main.go`](contoh/01-bangun-dan-traversal/main.go) menyambung tiga node bernilai `10`, `20`, dan `30`. Loop mengikuti `Next` dari `head` hingga `nil`. Demo mengumpulkan nilai dalam slice agar bisa dicetak sekaligus; slice hasil membutuhkan `O(n)` ruang, tetapi traversal sendiri cukup menyimpan satu pointer aktif.

```sh
go run ./level-1/unit-06-linked-list/contoh/01-bangun-dan-traversal
```

```text
[10 20 30]
```

### 02 — Sisip dan hapus

[`main.go`](contoh/02-sisip-dan-hapus/main.go) mulai dari `10 → 20 → 30`. Node `15` terlebih dahulu menunjuk ke `20`, lalu `10` menunjuk ke `15`. Untuk melepas `20`, alihkan `Next` pada `15` langsung ke `30`. Kedua edit link konstan karena pendahulunya diketahui; pencetakan hasil tetap menelusuri list.

```sh
go run ./level-1/unit-06-linked-list/contoh/02-sisip-dan-hapus
```

```text
[10 15 30]
```

### 03 — Dua kecepatan

[`main.go`](contoh/03-dua-kecepatan/main.go) menelusuri fixture `1 → 2 → 3 → 4 → 2` (angka adalah label node). Mulai `slow` dan `fast` di node `1`. Setelah tiap iterasi, `slow` sudah maju satu link dan `fast` dua link. Cetak pasangan, lalu berhenti saat pointer keduanya sama. Ini peragaan satu fixture siklik, bukan fungsi deteksi umum.

```sh
go run ./level-1/unit-06-linked-list/contoh/03-dua-kecepatan
```

```text
2 3
3 2
4 4
```

Guard `fast != nil && fast.Next != nil` diperlukan sebelum mencoba dua langkah; Go hanya mengevaluasi kondisi kanan jika kondisi kiri benar. Jika link terakhir diputus, langkah pertama masih menghasilkan posisi `2` dan `3`. Langkah berikutnya menempatkan `slow` di `3` dan `fast` di `nil`, sehingga penelusuran berhenti. Pada siklus, jarak relatif berubah satu posisi setiap langkah, jadi pointer cepat akhirnya menyusul pointer lambat. Bandingkan posisi setelah bergerak: keduanya memang menunjuk `head` sebelum langkah pertama.

## Kesalahan umum

- Membaca `p.Next` tanpa memastikan `p` bukan `nil`.
- Menimpa `Next` lama sebelum menyimpannya dan kehilangan akses ke sisa rantai.
- Menganggap dua `Value` yang sama berarti dua pointer menunjuk node yang sama.
- Mengembalikan head lama setelah membalik list atau membiarkan `Next` ekor baru masih terhubung.
- Menelusuri list yang mungkin bersiklus sampai `nil` tanpa mekanisme berhenti lain.

## Latihan

Urutan belajar: `01`, `02`, `03`.

| Latihan | Tingkat | Bekal |
| --- | --- | --- |
| [01 — Dari slice](latihan/01-dari-slice/README.md) | Mudah | Alokasi node, urutan link, dan `nil` pada [contoh bangun dan traversal](#01--bangun-dan-traversal). |
| [02 — Balik linked list](latihan/02-balik-linked-list/README.md) | Menengah | Pembalikan in-place dengan [jejak menyimpan link lama](#simpan-link-sebelum-reverse). |
| [03 — Deteksi siklus](latihan/03-deteksi-siklus/README.md) | **Sulit** | Guard `nil` dan identitas pointer pada [contoh dua kecepatan](#03--dua-kecepatan). |
