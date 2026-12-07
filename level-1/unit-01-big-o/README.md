# Unit 01 — Time & Space Complexity (Big O)

## Tujuan belajar

- Tentukan ukuran input `n` sebelum menganalisis biaya program.
- Bedakan pertumbuhan konstan, logaritmik, linear, linearitmik, dan kuadratik.
- Hitung langkah dari perulangan berurutan dan bersarang, lalu pisahkan ruang kerja dari ruang untuk hasil.

## Prasyarat

Belum ada unit prasyarat. Siapkan Go dan terminal lewat [panduan mulai di README utama](../../README.md#mulai-belajar). Jalankan semua perintah di bawah dari direktori proyek.

## Ukuran input dan pertumbuhan

Tentukan apa yang bertambah. Untuk `nums []int`, pilih `n = len(nums)`, yaitu jumlah elemen. Untuk proses yang membagi sebuah bilangan, `n` dapat berarti **nilai** bilangan awal, bukan panjang sebuah slice atau jumlah digitnya. Analisis di sini menganggap operasi dasar pada bilangan bulat Go, seperti penjumlahan dan pembagian, memerlukan biaya konstan per operasi.

Big O menyatakan **batas atas laju pertumbuhan** biaya saat input membesar, bukan jumlah detik. Misalnya, untuk `'3n + 5'` operasi, faktor `3` dan tambahan tetap `5` tidak mengubah laju pertumbuhan: tulis `O(n)`. Untuk biaya `n² + n`, suku `n²` mendominasi, jadi tulis `O(n²)`. Saat beberapa batas benar, pilih batas yang paling ketat yang bisa kamu jelaskan.

### Loop berurutan dan bersarang

- **Berurutan:** satu loop mengunjungi `n` elemen, lalu loop lain mengunjungi `n` elemen. Jumlah kunjungan `n + n = 2n`, jadi `O(n)`.
- **Bersarang:** loop luar berjalan `n` kali dan loop dalam selalu berjalan `n` kali pada setiap putaran luar. Jumlah kunjungan `n × n`, jadi `O(n²)`.
- Jangan langsung mengalikan `n` dengan `n` hanya karena ada dua loop. Hitung berapa kali loop dalam benar-benar berjalan; bisa saja batasnya menyusut atau bahkan tidak bergantung pada `n`.

### Ruang kerja dan ruang keluaran

**Auxiliary space** adalah memori kerja tambahan di luar input dan keluaran, seperti penghitung, salinan sementara, atau tumpukan pemanggilan fungsi. Jika program membuat slice untuk dikembalikan, ukur **output space** itu terpisah. Misalnya, membangun hasil yang berisi `n` elemen butuh `O(n)` ruang keluaran meskipun hanya memakai `O(1)` ruang kerja di luar hasil.

Waktu dan ruang tidak selalu bergerak bersama. Menjumlahkan data langsung dan menjumlahkannya lewat salinan sama-sama `O(n)` waktu, tetapi salinan sementara menambah `O(n)` ruang kerja. Pada tugas lain, memakai memori tambahan bisa menghindari penghitungan ulang; sebutkan biaya yang berubah dan alasannya.

### Kasus yang dianalisis

Big O dapat membatasi biaya **worst-case** (kasus termahal untuk ukuran tertentu) atau **average-case** (rata-rata di bawah asumsi distribusi input). **Amortized** mengukur biaya per operasi sepanjang rangkaian operasi, bukan rata-rata atas input acak. Di unit ini, analisis waktu memakai worst-case. Contoh: pencarian yang berhenti ketika menemukan target bisa berhenti pada elemen pertama, tetapi tetap `O(n)` pada kasus terburuk.

## Akses, halving, dan pasangan

1. **Akses.** Pada slice `[2, 4, 6]`, `nums[1]` langsung mengambil `4` karena indeks dimulai dari `0`. Satu akses indeks yang valid berbiaya `O(1)`; Go tidak perlu berjalan dari elemen pertama.
2. **Halving.** `16 → 8 → 4 → 2 → 1` memerlukan empat pembagian. Jumlah pembagian bertambah satu ketika `16` digandakan menjadi `32`. Jika sebuah loop memproses `n` elemen dan pada *setiap* putaran memulai ulang proses membagi `n` hingga `1`, biayanya `O(n log n)`.
3. **Pasangan.** Untuk empat indeks `0` sampai `3`, hitung pasangan yang memenuhi `i < j` berdasarkan indeks pertama:

   | `i` | Pilihan `j` | Banyaknya |
   | --- | --- | --- |
   | 0 | 1, 2, 3 | 3 |
   | 1 | 2, 3 | 2 |
   | 2 | 3 | 1 |
   | 3 | — | 0 |

   Jejaknya `3 + 2 + 1 + 0`. Membangkitkan pasangan dengan loop bersarang tetap `O(n²)` walau tidak mengunjungi setiap kombinasi. Jika yang diperlukan hanya jumlahnya, coba cari cara menurunkan hitungan langsung tanpa mengulang untuk setiap indeks. Bagaimana pengaruh syarat `i < j` terhadap pasangan yang dihitung?

## Tabel kompleksitas

| Operasi | Waktu | Ruang kerja tambahan | Alasan |
| --- | --- | --- | --- |
| Mengakses satu indeks slice | `O(1)` | `O(1)` | Tidak memindai elemen lain. |
| Membagi `n` dengan 2 sampai `n <= 1` | `O(log n)` | `O(1)` | Sisa masalah berkurang menjadi paling banyak setengah tiap langkah. |
| Memindai `n` elemen | `O(n)` | `O(1)` | Satu kunjungan per elemen dan jumlah penghitung tetap. |
| Mengulang halving atas `n` pada setiap elemen | `O(n log n)` | `O(1)` | `n` putaran, masing-masing melakukan halving dengan penghitung yang dipakai ulang. |
| Mengunjungi semua pasangan berurutan tanpa menyimpannya | `O(n²)` | `O(1)` | `n` pilihan untuk masing-masing dari dua posisi. |

## Contoh program

### 01 — Linear dan kuadratik

[Sumber `main.go`](contoh/01-linear-dan-kuadratik/main.go)

```sh
go run ./level-1/unit-01-big-o/contoh/01-linear-dan-kuadratik
```

```text
jumlah: 12
kunjungan linear: 3
pasangan berurutan: 9
```

`package main` menandai program yang dapat dijalankan. Go memulai dari `func main()`, fungsi tanpa parameter dan tanpa nilai balik. `import "fmt"` menyediakan `fmt.Println` untuk mencetak hasil. `:=` mendeklarasikan variabel lokal sekaligus mengisi nilai awal; `++` menambah satu.

`[]int{2, 4, 6}` membuat *slice* berisi tiga bilangan bulat. Array seperti `[3]int{2, 4, 6}` punya panjang sebagai bagian dari tipenya; panjang tidak menjadi bagian dari tipe slice `[]int`. `for _, nilai := range nums` mengambil elemen berurutan; `_` mengabaikan indeks. Loop linear menambahkan nilai dan mencatat kunjungan. Loop bersarang `for range nums` tidak perlu nilai atau indeksnya: setiap iterasi luar menjalankan tiga iterasi dalam. Hasilnya sembilan, termasuk saat kedua posisi sama dan saat urutan posisi dibalik. Ini berbeda dari syarat `i < j` pada latihan 03.

### 02 — Logaritmik dan ruang tambahan

[Sumber `main.go`](contoh/02-logaritmik-dan-ruang/main.go)

```sh
go run ./level-1/unit-01-big-o/contoh/02-logaritmik-dan-ruang
```

```text
langkah: 4
jumlah tanpa salinan: 12
jumlah dengan salinan: 12
```

`for sisa > 1` mengulang selama kondisi benar. `sisa /= 2` memperbarui `sisa` dengan pembagian integer; bila hasilnya tidak bulat, bagian pecahan dibuang. Mulai dari `16`, hasil pembagiannya berturut-turut `8`, `4`, `2`, dan `1`.

Pada bagian penjumlahan, `make([]int, len(nums))` membuat slice baru sepanjang input, lalu `copy` mengisi elemen-elemennya dari `nums`. Fungsi `jumlah(nums []int) int` menerima satu slice dan mengembalikan satu `int` lewat `return`. Kedua pemanggilan menghasilkan `12`. Untuk input `n` elemen, menjumlahkan langsung memakai `O(n)` waktu dan `O(1)` auxiliary space. Membuat salinan lalu menjumlahkannya juga `O(n)` waktu, tetapi memakai `O(n)` auxiliary space untuk salinan yang tidak dikembalikan sebagai hasil.

## Kesalahan umum

- Menebak Big O dari waktu eksekusi satu input kecil. Analisis pertumbuhan ketika input membesar.
- Menulis `O(n²)` untuk dua loop berurutan atau `O(n)` untuk dua loop bersarang tanpa menghitung iterasi.
- Menganggap slice baru sebesar input tidak memakai ruang tambahan hanya karena tidak terlihat sebagai loop dalam kode pemanggil.
- Menulis `O(log n)` untuk pengulangan yang hanya mengurangi `1` tiap langkah. Pengurangan satu demi satu memerlukan `O(n)` langkah; membagi dua jauh lebih cepat untuk `n` besar.

## Latihan

Urutan belajar: **01, 02, 03**. Isi hanya `jawaban.go` pada soal yang dipilih. Untuk tiap soal, tulis alasan kompleksitas di template; tes memeriksa perilaku, bukan membuktikan Big O.

1. **Mudah** — [01 Jumlah linear](latihan/01-jumlah-linear/README.md): pemindaian satu kali dan penghitung tetap; baca [Linear dan kuadratik](#01--linear-dan-kuadratik).
2. **Menengah** — [02 Hitung pembagian](latihan/02-hitung-pembagian/README.md): pembagian integer dan kondisi berhenti; baca [Logaritmik dan ruang tambahan](#02--logaritmik-dan-ruang-tambahan).
3. **Sulit** — [03 Hitung pasangan](latihan/03-hitung-pasangan/README.md): hitung tanpa membangkitkan pasangan; pelajari jejak [Akses, halving, dan pasangan](#akses-halving-dan-pasangan).

[Kembali ke peta belajar](../../README.md#peta-belajar)
