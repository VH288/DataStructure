# Level 3 · Unit 02 — Greedy Algorithm

[Peta belajar](../../README.md)

## Tujuan belajar

- Bedakan keputusan lokal dari hasil optimal secara keseluruhan.
- Gunakan *exchange argument* untuk membenarkan pemilihan aktivitas yang selesai paling awal.
- Kenali kapan aturan greedy gagal, serta bagaimana waktu seri dan batas jangkauan memengaruhi keputusan.

## Prasyarat

- [Array & Dynamic Array](../../level-1/unit-02-array-dynamic-array/README.md) dan [Sorting & Searching](../../level-1/unit-08-sorting-searching/README.md): salinan slice dan pengurutan.
- [Two Pointers](../../level-2/unit-06-two-pointers/README.md) dan [Breadth-First Search (BFS)](../../level-2/unit-04-bfs/README.md): pemindaian searah dan lapisan berjarak sama.
- [Dynamic Programming](../unit-01-dynamic-programming/README.md): membandingkan beberapa pilihan melalui state.

## Teori

Greedy membuat pilihan yang tampak paling baik **sekarang** dan tidak membatalkannya nanti. Kriteria lokal harus sesuai dengan tujuan global. Misalnya, agar jumlah aktivitas yang muat pada satu jadwal maksimal, kriterianya adalah waktu **selesai** paling awal di antara aktivitas yang masih bisa dipilih, bukan waktu mulai paling awal atau durasi tersingkat.

*Greedy-choice property* berarti ada setidaknya satu solusi optimal yang diawali oleh pilihan greedy. Jika setelah mengambilnya bagian sisa tetap merupakan masalah yang sama, alasan tersebut bisa diterapkan lagi. Cara membuktikan bahwa satu pilihan aman adalah *exchange argument*: ambil sebuah solusi optimal, tukar salah satu pilihannya dengan pilihan greedy, lalu tunjukkan bahwa solusi tetap valid dan nilainya tidak berkurang.

DP tidak memerlukan satu pilihan lokal yang selalu aman: ia membandingkan pilihan yang relevan melalui nilai submasalah. Dengan koin `1, 3, 4` dan target `6`, mengambil nominal terbesar yang muat menghasilkan `4 + 1 + 1` (3 koin), sedangkan `3 + 3` hanya memerlukan 2. Satu contoh lawan cukup untuk menolak aturan tersebut sebagai strategi umum *coin change*.

## Penelusuran manual

### Platform half-open

Interval `[start,end)` mencakup waktu mulai tetapi tidak mencakup waktu selesai. Kereta pada `[1,3)` dan `[3,4)` dapat memakai platform yang sama: saat waktu `3`, platform dari keberangkatan sudah bebas sebelum kedatangan diproses.

| Waktu | Kejadian | Platform terpakai setelah kejadian |
| --- | --- | --- |
| 1 | Kedatangan pertama | 1 |
| 3 | Keberangkatan pertama | 0 |
| 3 | Kedatangan kedua | 1 |
| 4 | Keberangkatan kedua | 0 |

Puncaknya 1. Secara umum, puncak okupansi adalah batas bawah: setiap kereta aktif perlu platform sendiri. Batas itu juga cukup karena setiap kedatangan dapat mengambil platform bebas selama jumlah kereta aktif tidak melebihi puncak. Setelah kedua daftar waktu terurut, dua indeks cukup untuk membaca kejadian berikutnya tanpa membuat daftar gabungan.

### Lapisan lompatan

Angka pada indeks `i` adalah jarak **maksimum** dari `i`, bukan jarak wajib. Pada `[2,3,1,1,4]`, tujuan ada di indeks `4`:

| Batas lompatan | Indeks yang baru terjangkau | Jangkauan terjauh dari indeks itu |
| --- | --- | --- |
| 0 | `0` | `0 + 2 = 2` |
| 1 | `1, 2` | `max(1 + 3, 2 + 1) = 4` |
| 2 | `3, 4` | Tujuan sudah terjangkau |

Indeks yang bisa dicapai dengan **paling banyak** sejumlah lompatan membentuk prefix: jika suatu posisi bisa meloncat sampai sebuah ujung, ia juga bisa mendarat sebelum ujung itu. Maka satu batas kanan cukup untuk mewakili semua posisi yang tercapai, dan memindai hanya bagian yang baru tercapai akan menemukan batas lapisan berikutnya. Ini seperti BFS, tetapi tidak perlu menyimpan antrean atau membangun edge. Jika batas tidak maju sebelum tujuan tercapai, tidak ada posisi baru yang bisa membuka jalan.

## Kompleksitas

`n` adalah jumlah aktivitas, kereta, atau elemen. Pada contoh koin, `d` adalah jumlah nominal yang sudah terurut dan `k` jumlah koin yang dicetak.

| Operasi/strategi | Waktu | Ruang tambahan |
| --- | --- | --- |
| Pilih aktivitas: urutkan berdasarkan waktu selesai lalu pindai | `O(n log n)` | `O(n)` untuk salinan bila input harus dipertahankan; `O(k)` jika menyimpan `k` aktivitas terpilih |
| Hitung platform: urutkan salinan waktu lalu pindai dengan dua indeks | `O(n log n)` | `O(n)` untuk salinan |
| Cari lompatan minimum dengan batas lapisan | `O(n)` | `O(1)` |
| Bentuk daftar koin dengan mengambil nominal terbesar yang masih muat | `O(d + k)` amortized untuk pembuatan daftar | `O(k)` untuk daftar hasil, `O(1)` di luarnya |

## Contoh

### 01 — Pilih aktivitas

[Lihat `main.go`](contoh/01-pilih-aktivitas/main.go). Jalankan dari root proyek:

```sh
go run ./level-3/unit-02-greedy/contoh/01-pilih-aktivitas
```

Output:

```text
aktivitas terpilih: [[1 3] [3 4] [4 7]]
jumlah: 3
```

Program menyimpan setiap interval sebagai `[2]int`: indeks `0` adalah mulai, indeks `1` adalah selesai. `slices.SortFunc` mengurutkan slice itu di tempat; callback `cmp.Compare(a[1], b[1])` memberi nilai negatif, nol, atau positif untuk membandingkan waktu selesai. Setelah `[1,3)` dipilih, `[3,4)` boleh masuk, `[2,5)` tidak, lalu `[4,7)` boleh masuk.

**Mengapa aman?** Ambil jadwal optimal dan bandingkan aktivitas pertamanya dengan aktivitas yang selesai paling awal. Pilihan greedy selesai tidak lebih lambat. Menukarnya tidak menghalangi aktivitas selanjutnya karena semuanya dimulai pada atau sesudah waktu selesai yang lama. Jumlah aktivitas tetap sama. Sesudah pertukaran, terapkan alasan yang sama pada sisa jadwal. Bukti ini berlaku saat yang dimaksimalkan adalah **jumlah** aktivitas, bukan total nilai ketika tiap aktivitas punya bobot berbeda.

### 02 — Koin kanonik

[Lihat `main.go`](contoh/02-koin-kanonik/main.go). Jalankan dari root proyek:

```sh
go run ./level-3/unit-02-greedy/contoh/02-koin-kanonik
```

Output:

```text
koin untuk 41: [25 10 5 1]
```

Nominal `25, 10, 5, 1` dipindai dari terbesar ke terkecil. Loop dalam mengambil nominal yang sama selama masih muat. Untuk `41`, sisanya berturut-turut `16`, `6`, `1`, lalu `0`. Empat koin memang minimum untuk input ini: tanpa `25`, tiga koin bernilai maksimal `30`; dengan `25`, dua koin dari `10, 5, 1` tidak bisa membentuk sisa `16`.

Sistem koin disebut kanonik jika aturan ambil terbesar selalu mencapai jumlah minimum. Hasil `41` menjelaskan satu eksekusi, bukan bukti untuk semua target atau semua sistem; `1, 3, 4` pada bagian teori adalah contoh lawannya.

## Kesalahan umum

- Memilih aktivitas berdasarkan waktu mulai atau durasi tanpa membuktikan kriterianya. `[0,9)` dimulai paling awal tetapi bisa menutup beberapa aktivitas pendek yang tidak saling tumpang tindih.
- Mengurutkan argumen slice langsung saat kontrak melarang mutasi. Contoh mengurutkan data miliknya sendiri; latihan perlu salinan (misalnya `slices.Clone`).
- Membaca kedatangan lebih dulu pada waktu seri. Untuk interval half-open, ini bisa menghasilkan puncak platform yang terlalu tinggi.
- Langsung mendarat sejauh mungkin atau menambah hitungan lompatan setiap kali jangkauan berubah. Yang dihitung adalah perpindahan **lapisan**, bukan setiap perbaikan batas di dalam lapisan.

## Latihan

Urutan belajar: `01`, `02`, `03`.

1. [Aktivitas maksimum](latihan/01-aktivitas-maksimum/README.md) — **Mudah**. Pengurutan waktu selesai dan pilihan aman: [contoh pilih aktivitas](#01--pilih-aktivitas).
2. [Platform minimum](latihan/02-platform-minimum/README.md) — **Menengah**. Dua indeks dan aturan waktu seri: [jejak platform half-open](#platform-half-open).
3. [Lompatan minimum](latihan/03-lompatan-minimum/README.md) — **Sulit**. Jangkauan terjauh, pergantian lapisan, dan stagnasi: [jejak lapisan lompatan](#lapisan-lompatan).
