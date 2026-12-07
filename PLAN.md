# Materi Struktur Data dan Algoritma Go

## Context

Buat materi berbahasa Indonesia untuk seluruh 24 topik pengguna, dibagi Level 1 (8 unit), Level 2 (9 unit), dan Level 3 (7 unit). Setiap unit memiliki teori, contoh program Go yang bisa dijalankan beserta penjelasannya, serta soal, template jawaban Go, dan pengujian terpisah per soal. Implementasi dibagi menjadi 24 fase, tepat satu unit per fase; satu eksekusi hanya menyelesaikan fase aktif sampai terverifikasi, bukan seluruh kurikulum. Saat eksplorasi awal direktori proyek kosong; belum ada konvensi, kode, modul Go, atau perintah pemeriksaan proyek yang perlu dipertahankan.

## Temuan dan keputusan

- Direktori proyek kosong; seluruh path di bawah adalah file baru yang akan dibuat, bukan file yang sudah ditemukan.
- Go tersedia: `go version go1.27.4-X:nodwarf5 linux/amd64`. Gunakan satu modul `module datastructure` dengan `go 1.22`, hanya standard library, tanpa unduhan dependency.
- Pengguna memilih teori bertahap dari dasar, jumlah contoh/soal sesuai kebutuhan dan relevansi, dan sedikitnya satu soal sulit di setiap unit. Setiap unit memiliki dua contoh dan tiga latihan inti; `03-...` tetap **Sulit**. Contoh ketiga hanya pada Fase 03, 06, 07, 15, 16; latihan `04-...` hanya pada Fase 08 dan 16, berlabel **Menengah (penguatan)**. Latihan tambahan opsional bagi peserta, tetapi file, tes, dan verifikasinya wajib dibuat pada fase terkait; jangan menambah soal pengisi. Total rencana: **53 contoh, 74 latihan**, bukan syarat verifikasi satu fase.
- Pengguna memilih tes langsung FAIL sampai jawaban benar. Tidak ada penanda SKIP, solusi lengkap, kunci jawaban tersembunyi, atau implementasi algoritma di template.
- Pemeriksaan AI dilakukan melalui asisten yang membaca file jawaban dan hasil tes; tidak membuat layanan AI, API key, atau klaim penilaian otomatis atas kualitas algoritma.

## Pelaksanaan per unit

**Fase aktif pertama untuk implementasi kurikulum: Fase 01 — Level 1, Unit 1 (Time & Space Complexity / Big O).** Persetujuan revisi cakupan ini hanya mengubah rencana, bukan permintaan menjalankan Fase 01. Ketika implementasi diminta, satu eksekusi hanya menjalankan fase aktif; Fase 02–24 tetap roadmap dan spesifikasi siap pakai.

Setiap fase menghasilkan satu unit lengkap: README teori, dua contoh dan tiga latihan inti (`03-...` **Sulit**), ditambah contoh/latihan yang ditetapkan pada tabel, beserta penjelasan/output, soal, template jawaban, dan tes setiap latihan. Latihan `04-...` **Menengah (penguatan)** opsional untuk peserta, bukan opsional untuk pembuatan/verifikasi fase. Scope fase mencakup folder unit pada tabel dan penambahan tautan unit tersebut pada README root. Fase 01 juga membuat `go.mod` dan README root; tidak ada fase setup terpisah.

| Fase | Unit / topik | Folder yang dikerjakan | Contoh | Latihan |
| --- | --- | --- | --- | --- |
| 01 | L1 U1 — Time & Space Complexity (Big O) | `level-1/unit-01-big-o` | 2 | 3 |
| 02 | L1 U2 — Array & Dynamic Array | `level-1/unit-02-array-dynamic-array` | 2 | 3 |
| 03 | L1 U3 — String | `level-1/unit-03-string` | 3 | 3 |
| 04 | L1 U4 — Hash Map & Hash Set | `level-1/unit-04-hash-map-hash-set` | 2 | 3 |
| 05 | L1 U5 — Stack & Queue | `level-1/unit-05-stack-queue` | 2 | 3 |
| 06 | L1 U6 — Linked List | `level-1/unit-06-linked-list` | 3 | 3 |
| 07 | L1 U7 — Recursion | `level-1/unit-07-recursion` | 3 | 3 |
| 08 | L1 U8 — Sorting & Searching | `level-1/unit-08-sorting-searching` | 2 | 4 |
| 09 | L2 U1 — Tree & Binary Search Tree | `level-2/unit-01-tree-bst` | 2 | 3 |
| 10 | L2 U2 — Heap & Priority Queue | `level-2/unit-02-heap-priority-queue` | 2 | 3 |
| 11 | L2 U3 — Graph | `level-2/unit-03-graph` | 2 | 3 |
| 12 | L2 U4 — Breadth-First Search (BFS) | `level-2/unit-04-bfs` | 2 | 3 |
| 13 | L2 U5 — Depth-First Search (DFS) | `level-2/unit-05-dfs` | 2 | 3 |
| 14 | L2 U6 — Two Pointers | `level-2/unit-06-two-pointers` | 2 | 3 |
| 15 | L2 U7 — Sliding Window | `level-2/unit-07-sliding-window` | 3 | 3 |
| 16 | L2 U8 — Prefix Sum | `level-2/unit-08-prefix-sum` | 3 | 4 |
| 17 | L2 U9 — Divide and Conquer | `level-2/unit-09-divide-and-conquer` | 2 | 3 |
| 18 | L3 U1 — Dynamic Programming | `level-3/unit-01-dynamic-programming` | 2 | 3 |
| 19 | L3 U2 — Greedy Algorithm | `level-3/unit-02-greedy` | 2 | 3 |
| 20 | L3 U3 — Backtracking | `level-3/unit-03-backtracking` | 2 | 3 |
| 21 | L3 U4 — Topological Sort | `level-3/unit-04-topological-sort` | 2 | 3 |
| 22 | L3 U5 — Dijkstra's Algorithm | `level-3/unit-05-dijkstra` | 2 | 3 |
| 23 | L3 U6 — Trie | `level-3/unit-06-trie` | 2 | 3 |
| 24 | L3 U7 — Union Find | `level-3/unit-07-union-find` | 2 | 3 |

### Batas dan urutan setiap eksekusi

1. Kerjakan fase menurut urutan tabel. Fase berikutnya memakai module dan pola file yang dibuat Fase 01, tetapi tidak mengimpor kode/jawaban unit sebelumnya. Jangan mengerjakan beberapa unit secara paralel.
2. Pada awal fase, baca README root dan spesifikasi unit terkait di plan ini; jangan mengubah isi kurikulum atau menebak API dari judul fase saja.
3. Buat materi, contoh, soal, template, dan tes hanya untuk unit aktif, sesuai kolom `Contoh`/`Latihan`: dua contoh dan tiga latihan inti, contoh ketiga hanya Fase 03/06/07/15/16, latihan keempat hanya Fase 08/16. Tambahan tetap wajib dibuat/diverifikasi walau latihan penguatan opsional bagi peserta. Jangan membuat folder, kerangka Go, atau README kosong bagi unit mendatang.
4. README root tetap menampilkan semua 24 topik. Gunakan kolom `Fase`, `Unit`, `Status`: unit yang sudah tersedia bertaut dan berstatus `Tersedia`; unit mendatang berupa teks tanpa tautan dan berstatus `Direncanakan`. Status menyatakan kesiapan materi, bukan apakah peserta sudah menjawab latihan. README unit hanya menautkan prasyarat/unit yang sudah ada; sebut unit mendatang sebagai teks.
5. Selesaikan seluruh edit fase, termasuk tautan/status unit aktif di README root, lalu jalankan verifikasi khusus unit aktif pada bagian Verification. Jangan menjalankan tes seluruh repo atau menuntut jumlah package akhir kurikulum sudah ada.
6. Setelah pemeriksaan sesuai ekspektasi, laporkan unit yang tersedia, perintah yang dijalankan dan hasilnya, serta nama fase selanjutnya; berhenti. Tidak meneruskan fase tanpa permintaan pengguna. Template latihan yang memang FAIL tidak menghalangi fase selesai; error kompilasi, contoh salah, atau tes yang tidak sesuai kontrak harus diperbaiki terlebih dahulu.
7. Jika pengguna kemudian meminta `lanjut`, kerjakan fase pertama setelah unit terakhir yang sudah berstatus `Tersedia`, satu fase saja. Jangan mengulang fase terdahulu, menimpa jawaban peserta, atau menandai fase mendatang sudah tersedia.


## Approach

### 1. Bangun kerangka belajar dan konvensi eksekusi

Pada Fase 01 buat `go.mod`, README root, dan hanya folder unit Big O. Pada Fase 02–24 pertahankan module dan tambahkan hanya folder unit aktif. Folder level adalah `level-1`, `level-2`, `level-3`; folder unit menggunakan nama persis pada tabel fase dan judul kurikulum di bawah. Unit tidak mengimpor unit lain, sehingga setiap soal dan contoh bisa dipelajari serta dijalankan secara mandiri.

Setiap unit memiliki dua contoh dan tiga latihan inti. Direktori tambahan hanya dibuat bila ditetapkan untuk fase itu:

```text
README.md
contoh/01-<slug-contoh>/main.go
contoh/02-<slug-contoh>/main.go
contoh/03-<slug-contoh>/main.go           # hanya Fase 03, 06, 07, 15, 16
latihan/01-<slug-soal>/README.md
latihan/01-<slug-soal>/main.go
latihan/01-<slug-soal>/jawaban.go
latihan/01-<slug-soal>/jawaban_test.go
latihan/02-<slug-soal>/README.md
latihan/02-<slug-soal>/main.go
latihan/02-<slug-soal>/jawaban.go
latihan/02-<slug-soal>/jawaban_test.go
latihan/03-<slug-soal>/README.md          # Sulit
latihan/03-<slug-soal>/main.go
latihan/03-<slug-soal>/jawaban.go
latihan/03-<slug-soal>/jawaban_test.go
latihan/04-<slug-soal>/README.md          # hanya Fase 08, 16; Menengah (penguatan)
latihan/04-<slug-soal>/main.go
latihan/04-<slug-soal>/jawaban.go
latihan/04-<slug-soal>/jawaban_test.go
```

Semua file Go memakai `package main`. Contoh adalah program lengkap, deterministik, tanpa input interaktif; `go run ./<path-contoh>` mencetak hasil yang juga dicantumkan di penjelasannya. Slug contoh ditentukan persis di kurikulum, bukan dibuat berdasarkan judul bebas.

`jawaban.go` berisi tipe yang diperlukan, signature persis yang ditentukan di kurikulum, komentar kontrak, komentar kosong untuk analisis waktu dan ruang, dan satu `panic("belum dikerjakan")` pada setiap fungsi/metode yang harus dikerjakan. Tipe pendukung dan field yang diperlukan diberikan lengkap, bukan latihan terselubung; jangan memberikan algoritma jawabannya. Constructor struktur data juga tetap merupakan pekerjaan peserta. Sediakan struct container dengan field private yang diperlukan sebagaimana disebutkan di kurikulum.

`main.go` menjalankan contoh input valid pertama dalam spesifikasi soal dan mencetak hasil menggunakan `fmt.Println`; untuk soal ber-API struktur data, jalankan urutan operasi pertama yang tercantum. Program akan panic sebelum jawaban dikerjakan; jelaskan bahwa ini disengaja. Untuk nilai pointer, cetak nilainya melalui traversalnya, bukan alamat memori. `go test ./<path-soal> -v` adalah cara utama mengeksekusi dan memeriksa jawaban per pertanyaan.

`jawaban_test.go` memakai `testing`, table-driven tests, `t.Run`, dan perbandingan isi. Pointer identity hanya diperiksa jika identitas menjadi kontrak, seperti reverse linked list in-place. Tes tidak mengandung algoritma solusi; expected output ditulis literal. Untuk hasil slice/map, nil dan kosong setara kecuali soal menguji pointer nil secara eksplisit. Urutan hasil deterministik hanya bila kontrak meminta; `ShortestPath` menerima lebih dari satu jalur optimum. Setiap soal memiliki kasus normal, batas, dan kasus jebakan yang relevan, minimal empat subtest; jika API beroperasi pada state, subtest mencakup beberapa urutan operasi dan fixture baru per subtest.

Gunakan helper `assertEqual[T comparable]` per file tes untuk skalar/struct comparable, `slices.Equal` untuk slice elemen comparable, pembanding per-row untuk nested slice, dan panjang+lookup untuk map. Jangan `reflect.DeepEqual` secara mentah untuk slice karena kontrak menyetarakan nil dengan kosong. Untuk setiap subtest, bungkus isi dengan helper lokal `func runCase(t *testing.T, fn func())` yang `defer`/`recover` dan `t.Fatalf("jawaban panic: %v", r)` bila panic terjadi. Tujuannya melaporkan template kosong sebagai FAIL yang terbaca dan tetap menjalankan subtest berikutnya, bukan menyembunyikan error. Jangan menggunakan `t.Skip`. Helper tes tidak berisi implementasi algoritma latihan.

Larangan mutasi input berlaku untuk argumen data; metode struktur data boleh mengubah state receiver sesuai API. Untuk Queue berbasis head-index, tambahkan kompaksi di Enqueue hanya bila head>0 dan head>=len(data)/2: geser bagian aktif dengan `copy`, potong panjang slice, lalu reset head sebelum append. Dengan demikian antrean yang tidak pernah kosong tidak menyimpan seluruh riwayat; Enqueue tetap amortized O(1), Dequeue O(1). Tidak ada alias backing array yang diekspos oleh API.

### 2. Tulis materi dan instruksi yang dapat digunakan pemula

Setiap `README.md` unit berbahasa Indonesia, dengan urutan: tujuan belajar, prasyarat yang ditautkan relatif, teori dari dasar, diagram ASCII kecil bila membantu, penelusuran manual, tabel kompleksitas operasi, seluruh contoh sesuai kolom fase beserta penjelasan dan output aktual, kesalahan umum, lalu tautan seluruh latihan dengan tingkat kesulitan. Paket inti dua contoh/tiga latihan; tambahan hanya sesuai penetapan fase. Jika ada latihan tambahan, tampilkan urutan belajar `01, 02, 04 (penguatan), 03`; unit lain `01, 02, 03`. Di samping setiap tautan latihan, sebut konsep dan tautkan langsung bagian teori/jejak/contoh unit yang membekalinya. Prasyarat unit lama hanya untuk teknik yang sudah diajarkan di sana, bukan jawaban latihan; jangan menuntut pola unit mendatang. Teori menjelaskan alasan dan batasan, bukan hanya definisi. Kenalkan sintaks Go yang dipakai saat pertama muncul: package/main, fungsi, slice vs array, map, struct/pointer, receiver, rekursi, dan standard library terkait. Jelaskan bahwa Big O mengukur pertumbuhan, bukan detik, dan sebutkan worst/average/amortized saat relevan.

Tiap README soal memuat konteks masalah, tingkat, signature, kontrak input/output, contoh konkret, batasan, sasaran kompleksitas, petunjuk bertahap tanpa solusi, instruksi mengisi hanya `jawaban.go`, dan perintah `go run` serta `go test` yang benar dari root. Penanda **Sulit** wajib pada `03-...` di setiap unit; `04-...` wajib **Menengah (penguatan)** dan opsional untuk peserta, tetapi seluruh file, tes, dan verifikasinya wajib. Kesulitan bersifat relatif terhadap materi/prasyarat. Minta peserta menjelaskan kompleksitas di komentar template; tes hanya menilai perilaku, bukan membuktikan Big O.

Pada Fase 01, README root memuat peta seluruh 24 unit dalam tiga level dengan status/tautan sesuai aturan fase, langkah awal `go version`, perintah contoh konkret unit pertama, konvensi FAIL awal, cara memilih satu soal, dan petunjuk review AI. Fase berikutnya hanya menambahkan tautan/status unit yang baru disiapkan; jangan menulis ulang petunjuk atau mengubah jawaban peserta. Prompt review AI menyebut path soal dan jawaban, meminta kebenaran, edge case, kompleksitas, idiomatic Go, serta petunjuk dulu alih-alih membocorkan solusi kecuali diminta. Jelaskan bahwa tes hijau bukan bukti kompleksitas dan asisten memerlukan akses file atau salinan kode/output.

Jangan membuat runner generik, CLI baru, script instalasi, bank solusi, atau ketergantungan pihak ketiga: `go run`, `go test`, dan navigasi Markdown sudah mencukupi. Di direktori kosong tidak ada implementasi/utilitas proyek untuk digunakan ulang; reuse dibatasi pada standard library dan pola file di atas.

### 3. Spesifikasi unit Level 1 — Fase 01–08

Urutan unit di bawah merupakan urutan belajar. Setiap poin latihan menentukan slug folder, API, perilaku, kasus wajib, dan target kompleksitas. Lengkapi dengan sedikitnya empat kasus konkret per soal sesuai kontrak umum, bukan hanya contoh utama.

Kontrak lintas-unit: slice nil diperlakukan sebagai kosong; fungsi tidak mengubah input kecuali dinyatakan in-place. Indeks selalu berbasis nol. String diproses sebagai rune, case-sensitive, tanpa normalisasi Unicode; jelaskan bahwa satu rune belum tentu satu karakter visual/grapheme. Secara default panjang koleksi paling banyak 10.000, nilai int di rentang -1.000 sampai 1.000, dan string paling banyak 1.000 rune. Batas yang lebih khusus di bawah menggantikannya. Angka di luar kontrak bukan sasaran validasi; penanganan invalid yang disebutkan eksplisit tetap wajib. Input tes kecil dan deterministik; jangan menguji performa dengan timeout atau benchmark.

#### `level-1/unit-01-big-o`

Teori: ukuran input, O(1)/O(log n)/O(n)/O(n log n)/O(n²), mengabaikan konstanta, loop berurutan vs bersarang, auxiliary space vs output space, serta waktu vs ruang.

Contoh `01-linear-dan-kuadratik`: untuk `[2,4,6]`, cetak `jumlah: 12`, `kunjungan linear: 3`, `pasangan berurutan: 9`; tampilkan dua loop yang benar-benar menghitung kunjungan. `02-logaritmik-dan-ruang`: bagi 16 menjadi 8,4,2,1, cetak `langkah: 4`, lalu bandingkan penjumlahan tanpa salinan dan dengan salinan slice; keduanya mencetak jumlah 12 tetapi analisis auxiliary space berbeda.

Penelusuran manual — **Akses, halving, dan pasangan**: satu akses indeks slice adalah O(1); loop atas n elemen yang masing-masing menjalankan halving loop adalah O(n log n). Ini jejak teori, bukan contoh runnable baru. Untuk 4 indeks, kelompokkan pasangan `i<j` sebagai `3+2+1+0`; minta peserta menurunkan hitungan langsung tanpa memberikan rumus tertutup. Rujukan `CountPairs`: bagian jejak ini, agar soal menguji penalaran pertumbuhan, bukan tebakan rumus.

- `01-jumlah-linear` — `Sum(nums []int) int`: `[2,-1,4] → 5`; nil/kosong → 0, semua negatif, satu elemen. O(n) waktu/O(1) ruang.
- `02-hitung-pembagian` — `HalvingSteps(n int) int`: n di 0..1.000.000; hitung pembagian integer dengan 2 sampai n <= 1. `16 → 4`, `7 → 2`, `0/1 → 0`. O(log n)/O(1).
- `03-hitung-pasangan` (**Sulit**) — `CountPairs(n int64) int64`: n di `0..1_000_000`; hitung pasangan indeks i<j tanpa membangkitkan pasangan. `5 → 10`, `0/1 → 0`, `2 → 1`, `1.000.000 → 499999500000`. Target O(1)/O(1); rujuk jejak **Akses, halving, dan pasangan**: materi menguraikan loop O(n²), latihan meminta peserta menurunkan hitungan langsung dan menjelaskan perbedaannya.

#### `level-1/unit-02-array-dynamic-array`

Teori: array `[N]T`, slice `[]T`, len/cap, backing array dan aliasing, append/amortisasi, akses/insert/delete, serta kapan harus menyalin.

Contoh `01-array-dan-slice`: array `[10,20,30]`, slice dua elemen pertama, ubah elemen pertama menjadi 99; cetak array `[99 20 30]`, len slice 2 dan cap 3. `02-append-dan-salinan`: slice berkapasitas eksplisit 2, append elemen ketiga, tunjukkan len 3 tanpa mengasumsikan kebijakan pertumbuhan bawaan Go; gunakan `copy` untuk menunjukkan salinan independen.

Penjelasan `02-append-dan-salinan` — **Geser, resize, dan rotasi**: sisip `15` ke `[10,20,30]` pada indeks 1, geser suffix menjadi `[10,15,20,30]`; hapus `20` dengan geser ke kiri menjadi `[10,15,30]`. Bedakan operasi ini dari resize yang menggandakan kapasitas pada latihan `DynamicArray`, bukan janji pertumbuhan `append` Go. Rotasi berulang setiap `len(nums)`; cek kosong sebelum modulo. Rujukan `RotateRight` dan `DynamicArray`: bagian jejak ini serta teori len/cap dan salinan.

- `01-nilai-maksimum` — `Max(nums []int) (int, bool)`: `[3,-2,7] → (7,true)`; kosong → `(0,false)`, negatif saja, duplikat maksimum. O(n)/O(1).
- `02-rotasi-array` — `RotateRight(nums []int, k int) []int`: k>=0; `[1,2,3,4,5],2 → [4,5,1,2,3]`; kosong, k=0, k>len, satu elemen. Tidak mengubah input; O(n) waktu/O(n) output.
- `03-dynamic-array` (**Sulit**) — berikan `type DynamicArray struct { data []int; size int }`; `data` memiliki panjang kapasitas penyimpanan, `size` panjang logis. API `NewDynamicArray() *DynamicArray`, `(*DynamicArray).Len() int`, `.Cap() int`, `.Append(value int)`, `.Get(index int) (int, bool)`. Constructor menyiapkan kapasitas 1; penuh → kapasitas tepat dua kali sebelumnya dan isi tetap. Urutan Append(10),Append(20),Append(30) → Len=3,Cap=4,Get(1)=(20,true); indeks negatif/di luar panjang → `(0,false)`. Tes constructor kosong, batas kapasitas 1/2/4/8, preservasi data, dan indeks invalid. Append amortized O(1), Get O(1), ruang O(n). Zero value tidak diwajibkan; gunakan constructor.

#### `level-1/unit-03-string`

Teori: string immutable, byte vs rune/UTF-8, indexing/range, konversi `[]rune`, `strings.Builder`, perbedaan karakter visual.

Contoh `01-byte-dan-rune`: `"Go😊"` mencetak `byte: 6` dan `rune: 3`, lalu indeks byte hasil range. `02-membangun-string`: `strings.Builder` menyusun `"Halo, Go!"` tanpa penggabungan berulang dalam loop.

Contoh `03-ekspansi-pusat`: lakukan ekspansi dari **satu** pusat yang sudah ditentukan pada masing-masing string: `a😊a` di indeks rune 1, dan `b😊😊c` di sela indeks 1/2. Cetak dua baris persis `ganjil: a😊a` lalu `genap: 😊😊`. Jelaskan pemeriksaan batas indeks, pusat ganda untuk panjang genap, perbandingan panjang kandidat, dan memilih awal terkecil saat seri. Program hanya demonstrasi pusat tersebut, bukan implementasi API latihan atau pencarian seluruh pusat. Rujukan untuk `LongestPalindrome`: bagian contoh ini; latihan tetap menuntut penjelajahan pusat sendiri.

- `01-hitung-rune` — `CountRunes(s string) int`: `"Go😊" → 3`; kosong0, ASCII, `"你好" → 2`. O(byte input)/O(1).
- `02-balik-string` — `Reverse(s string) string`: `"Go😊" → "😊oG"`; kosong, satu rune, spasi, non-ASCII. O(r) waktu dan ruang.
- `03-palindrom-terpanjang` (**Sulit**) — `LongestPalindrome(s string) string`: substring kontigu, ikatan dipilih yang mulai paling awal. `"babad" → "bab"`, `"cbbd" → "bb"`, `"😊a😊" → seluruh string`, kosong → `""`. Maksimal 200 rune; target ekspansi pusat O(r²)/O(r) untuk representasi rune.

#### `level-1/unit-04-hash-map-hash-set`

Teori: map, comma-ok, set dengan `map[T]struct{}`, average O(1) bukan jaminan worst-case, iterasi map tidak berurutan, memori tambahan.

Contoh `01-frekuensi`: hitung `"banana"`, cetak frekuensi dalam urutan a,b,n: 3,1,2; jangan mencetak map langsung sebagai kontrak urutan. `02-deduplikasi`: `[3,1,3,2,1] → [3,1,2]` dengan set dan urutan kemunculan.

Penelusuran manual — **Complement sebelum insert**: `target=6`, `[3,3]`; pada elemen pertama complement belum ada, simpan indeks 0; pada elemen kedua ditemukan indeks 0. Gunakan comma-ok sehingga indeks 0 sah, cek complement sebelum memasukkan elemen aktif, dan simpan indeks pertama untuk aturan seri. Rujukan `TwoSum`: bagian jejak ini.

- `01-frekuensi-angka` — `Frequencies(nums []int) map[int]int`: `[2,1,2] → {1:1,2:2}`; kosong, negatif, semua sama. O(n) waktu/O(u) ruang; map nil/kosong setara.
- `02-elemen-unik` — `Unique(nums []int) []int`: `[3,1,3,2,1] → [3,1,2]`; kosong, semua sama, sudah unik; pertahankan urutan. O(n)/O(u).
- `03-two-sum` (**Sulit**) — `TwoSum(nums []int, target int) (int, int, bool)`: indeks berbeda i<j, pilih j terkecil lalu i terkecil. `[2,7,11,15],9 → (0,1,true)`; `[3,3],6 → (0,1,true)`; tanpa pasangan/kosong → `(-1,-1,false)`; tes negatif dan kandidat ganda. Target O(n)/O(n).

#### `level-1/unit-05-stack-queue`

Teori: LIFO/FIFO, penggunaan slice, retensi backing array pada dequeue, head-index vs menggeser semua elemen, underflow dengan bool.

Contoh `01-stack`: push 10,20 lalu pop mencetak 20,10. `02-queue`: enqueue 10,20 lalu dequeue mencetak 10,20 dengan head-index.

Penjelasan contoh — **Kompaksi queue dan kecocokan stack**: dari `[10 20 30 40]` ambil dua sehingga head 2; sebelum append `50`, kompaksi bagian aktif menjadi `[30 40]` dan reset head, lalu append. Pada stack untuk `([)]`, `)` tidak cocok dengan puncak `[`. Rujukan `Queue` (interleaving) dan `IsBalanced`: bagian jejak ini.

- `01-stack` — `type Stack struct { data []int }`; zero value siap pakai. API `(*Stack).Push(value int)`, `.Pop() (int,bool)`, `.Peek() (int,bool)`, `.Len() int`. Urutan Push(10),Push(20),Peek→20,true; Pop→20,true lalu10,true; kosong→0,false. Uji stack kosong, isi ulang, peek tidak menghapus, Len. Push amortized O(1), lainnya O(1).
- `02-queue` — `type Queue struct { data []int; head int }`; zero value siap pakai. API `(*Queue).Enqueue(value int)`, `.Dequeue() (int,bool)`, `.Len() int`. Enqueue10,20; Dequeue→10,true lalu20,true, kosong0,false. Setelah habis, reset slice/head agar antrean yang dipakai ulang tidak menahan semua riwayat. Tes kosong, interleaving, isi ulang, Len; tidak mengetes layout private. Enqueue amortized O(1), dequeue O(1), jangan menyalin seluruh antrean tiap dequeue.
- `03-kurung-seimbang` (**Sulit**) — `IsBalanced(s string) bool`: `"{[()]}" → true`, `"([)]" → false`, `"a+(b)" → true`, kosong true; karakter selain `()[]{}` diabaikan. Uji penutup tanpa pembuka dan pembuka tersisa. O(n)/O(n).

#### `level-1/unit-06-linked-list`

Teori: node dan pointer/nil, head, traversal, insert/delete, array vs list, list asiklik vs siklus. Pada setiap soal berikan tipe lokal `type Node struct { Value int; Next *Node }`; jangan membuat paket shared.

Contoh `01-bangun-dan-traversal`: bangun `10→20→30`, cetak `[10 20 30]`. `02-sisip-dan-hapus`: sisipkan 15 setelah10 dan hapus20, hasil `[10 15 30]`.

Penelusuran manual — **Simpan link sebelum reverse**: pada `1→2→3`, simpan `Next` sebelum mengubah link; sesudah iterasi pertama bagian selesai `1→nil`, bagian tersisa `2→3`. Rujukan `Reverse` in-place: bagian jejak ini.

Contoh `03-dua-kecepatan`: bangun `1→2→3→4→2` (nilai sebagai label node), mulai slow/fast di node 1 dan tampilkan pasangan setelah tiap langkah: `2 3`, `3 2`, `4 4`, satu baris per pasangan; berhenti pada pertemuan. Guard sebelum melangkah adalah `fast != nil && fast.Next != nil`; pertemuan berarti pointer yang sama, bukan nilai sama. Dalam penjelasan saja, putus link terakhir dan telusuri rantai asiklik: pasangan pertama 2/3, langkah berikutnya slow di 3 dan fast nil, sehingga berhenti. Program hanya menelusuri fixture siklik ini, tidak mengimplementasikan fungsi deteksi umum. Rujukan untuk `HasCycle`: bagian contoh dua kecepatan ini.

- `01-dari-slice` — `FromSlice(values []int) *Node`: `[1,2,3]` menghasilkan rantai nilai yang sama, kosong→nil, satu elemen dan duplikat. O(n) waktu/ruang.
- `02-balik-linked-list` — `Reverse(head *Node) *Node`: `1→2→3` menjadi `3→2→1`; in-place dengan node yang sama, ekor.Next=nil, input asiklik. Nil dan satu node ditangani. O(n)/O(1). Tes boleh memeriksa identitas node karena ini bagian kontrak in-place.
- `03-deteksi-siklus` (**Sulit**) — `HasCycle(head *Node) bool`: asiklik false, ekor tersambung ke node kedua true, self-loop true, nil false. Tidak mengubah link; target Floyd O(n)/O(1). Fixture tes membangun node eksplisit dan tidak men-traverse siklus tanpa batas.

#### `level-1/unit-07-recursion`

Teori: base case, recursive case, call stack dan kedalaman, trace panggilan, rekursi vs iterasi, branching sederhana. Preview pilihan/batal-pilih untuk soal sulit; pendalaman backtracking tetap di Level 3.

Contoh `01-faktorial-trace`: faktorial4=24 dan urutan panggil/kembali ditunjukkan deterministik. `02-jumlah-rekursif`: jumlah `[2,3,4]` dengan indeks, bukan menyalin slice tiap panggilan, output9.

Contoh `03-cabang-dan-pruning`: jelajahi string biner panjang 3 tanpa substring `11`, pilihan `0` sebelum `1`, cetak `[000 001 010 100 101]`. Tunjukkan cabang `011` dan awalan `11` yang dipotong, base case panjang 3, serta pemulihan state setelah cabang selesai. Program hanya demonstrasi biner ini, tidak mengimplementasikan API latihan. Rujukan untuk `GenerateParentheses`: bagian contoh cabang/pruning ini.

- `01-faktorial` — `Factorial(n int) int64`: n0..20; `5→120`, `0/1→1`, `20→2432902008176640000`. Gunakan rekursi; O(n) waktu/stack.
- `02-jumlah-digit` — `DigitSum(n int) int`: n0..1.000.000; `1203→6`, `0→0`, satu digit, trailing zero. Rekursif, O(log n) waktu/stack.
- `03-kombinasi-kurung` (**Sulit**) — `GenerateParentheses(n int) []string`: n0..8; n2→`["(())","()()"]`, n0→`[""]`, n1 dan n3 wajib dites. Kembalikan semua kombinasi valid, tanpa duplikat, urutan leksikografis (coba '(' sebelum ')'). Kaitkan dengan contoh `03-cabang-dan-pruning`: invariant `0 <= tutup <= buka <= n`, base case lengkap panjang `2*n`. Jelaskan output-sensitive time O(Cn·n) dan O(n) stack di luar output; `Cn` adalah jumlah keluaran (bilangan Catalan ke-n), bukan angka yang harus dihitung program.

#### `level-1/unit-08-sorting-searching`

Teori: linear/binary search, syarat sorted, invariants batas, stabilitas sort, bubble/insertion O(n²), pengantar sort O(n log n), `sort.Ints` dan mutasi.

Contoh `01-insertion-sort`: urutkan `[5,2,4,1] → [1 2 4 5]` dengan insertion sort. Pada penjelasan, telusuri stabilitas `(2,A),(1,B),(2,C) → (1,B),(2,A),(2,C)`: kunci sama tidak saling dilewati. Bedakan stabilitas dari mutasi: contoh boleh mengurutkan slice kerja, sedangkan latihan mengembalikan salinan. `02-binary-search`: pada `[1,3,5,7]`, target5→indeks2 dan target4→-1.

Penjelasan contoh — **Batas kiri dan merge**: pada binary search `[1,2,2,4]`, midpoint yang cocok belum memastikan kemunculan pertama; simpan kandidat dan teruskan pencarian ke kiri. Untuk merge `[1,3]` dan `[2,3]`, pertama ambil 1, kemudian 2, lalu kedua 3; ketika satu input habis, salin sisa input lain, jangan membuang duplikat. Rujukan `BinarySearch` dan `MergeSorted`: bagian jejak ini.

- `01-linear-search` — `LinearSearch(nums []int, target int) int`: `[4,2,4],4→0`; pertama yang cocok, kosong/tidak ada→-1, negatif. O(n)/O(1).
- `02-binary-search` — `BinarySearch(nums []int, target int) int`: input ascending, cari indeks kemunculan pertama. `[1,2,2,4],2→1`; kosong/tidak ada→-1, pertama/terakhir. O(log n)/O(1).
- `03-gabung-terurut` (**Sulit**) — `MergeSorted(a, b []int) []int`: `[1,3,3],[2,3] → [1,2,3,3,3]`; input ascending, pertahankan seluruh duplikat. Kosong salah satu/keduanya, negatif, input tidak berubah. O(n+m) waktu/output.
- `04-insertion-sort-stabil` (**Menengah (penguatan)**) — berikan `type Item struct { Key int; ID string }` dan `func InsertionSort(items []Item) []Item`. Kembalikan salinan terurut ascending berdasarkan `Key`, stabil untuk kunci sama; `ID` hanya penanda, tidak ikut dibandingkan. Jangan ubah atau alias input; gunakan insertion sort, bukan fungsi sort pustaka. Batas jumlah/nilai mengikuti kontrak umum. Kasus wajib: `[{2,"A"},{1,"B"},{2,"C"}] → [{1,"B"},{2,"A"},{2,"C"}]`; nil/kosong → kosong; sudah terurut dengan kunci sama dan ID bukan urutan alfabet, misalnya `[{1,"Z"},{1,"A"},{2,"B"}]` tetap; terbalik dengan kunci negatif, misalnya `[{2,"A"},{0,"B"},{-1,"C"}] → [{-1,"C"},{0,"B"},{2,"A"}]`. Verifikasi input tetap, lalu ubah satu elemen hasil dan pastikan input tidak berubah (backing array independen). Target O(n²) worst-case waktu, O(n) output dan O(1) auxiliary di luar salinan. `main.go` memakai kasus pertama dan `fmt.Println` menghasilkan `[{1 B} {2 A} {2 C}]`. Rujukan belajar: penjelasan stabilitas `01-insertion-sort` dan teori salinan/backing array unit Array.

### 4. Spesifikasi unit Level 2 — Fase 09–17

Prasyarat Level 1 ditautkan sesuai penggunaan: pointer/rekursi untuk tree, array untuk heap, map/queue/stack untuk graph. Unit Graph memperkenalkan traversal secara ringkas; dua unit berikutnya mengajarkannya mendalam sehingga urutan daftar pengguna tetap dipertahankan.

#### `level-2/unit-01-tree-bst`

Teori: root/leaf/height, binary tree vs BST, preorder/inorder/postorder, BST tidak selalu seimbang, biaya O(h). Berikan tipe lokal `type Node struct { Value int; Left, Right *Node }` di setiap soal. Semua tree asiklik; BST strict, tanpa nilai duplikat.

Contoh `01-traversal-tree`: root2 dengan anak1 dan3; cetak preorder `[2 1 3]`, inorder `[1 2 3]`, postorder `[1 3 2]`. `02-operasi-bst`: insert5,3,7,4 dan pencarian4/6→true/false, inorder `[3 4 5 7]`; insert duplikat diabaikan.

Penelusuran manual — **Batas leluhur BST**: root `5`, anak kanan `7`, anak kiri dari `7` bernilai `4`. Walau `4<7`, node itu berada di subtree kanan `5` sehingga wajib `>5`; hubungan lokal saja tidak cukup. Rujukan `IsValidBST`: bagian jejak ini.

- `01-tinggi-tree` — `Height(root *Node) int`: tinggi dihitung dalam jumlah node, tree contoh→2, nil→0, satu node→1, rantai3 node→3. O(n) waktu/O(h) stack.
- `02-cari-bst` — `ContainsBST(root *Node, target int) bool`: BST root5, kiri3, kanan7; cari7 true,4 false; nil false, root, nilai negatif. O(h) waktu/O(1) ruang untuk versi iteratif.
- `03-validasi-bst` (**Sulit**) — `IsValidBST(root *Node) bool`: nil true; root5,left3,right7 true; root5,right7,left child dari7 bernilai4 false meskipun hubungan lokal tampak benar; duplikat false; rantai valid. Validasi batas seluruh subtree, O(n)/O(h).

#### `level-2/unit-02-heap-priority-queue`

Teori: complete binary tree dalam array, indeks parent/children, heap bukan array terurut, sift-up/down, min/max heap, kontrak `container/heap.Interface`.

Contoh `01-min-heap-manual`: masukkan5,2,8,1 lalu pop mencetak `[1 2 5 8]` dengan implementasi heap manual yang dijelaskan. `02-priority-queue`: `container/heap` mengurutkan task prioritas1 lalu2; ikatan dipilih ID leksikografis. Tipe task memuat ID string dan Priority int, sehingga urutan deterministik.

Penelusuran manual — **Heap batas dan kandidat list**: heap berukuran batas 2 saat memproses `3,2,5` memiliki puncak 2 setelah dua elemen, lalu 3 sesudah 5 mengganti batas. Untuk `[[1,4],[],[2,6]]`, kandidat awal 1 dan 2; pop 1 memasukkan 4 dari list yang sama, list kosong tidak memasukkan apa pun. Rujukan `KthLargest` dan `MergeKSorted`: bagian jejak ini.

- `01-min-heap` — `type MinHeap struct { data []int }`, zero value siap. API `(*MinHeap).Push(value int)`, `.Pop() (int,bool)`, `.Peek() (int,bool)`, `.Len() int`. Push5,2,8,1 lalu Pop→1,2,5,8; kosong0,false; tes duplikat, negatif, interleaving, peek tanpa hapus. Push/Pop O(log n), Peek/Len O(1), ruang O(n). Latihan implementasi manual, bukan `container/heap`.
- `02-terbesar-ke-k` — `KthLargest(nums []int, k int) (int,bool)`: `[3,2,1,5,6,4],2→(5,true)`; duplikat dihitung sebagai posisi terpisah; k<=0/k>len/kosong→0,false. Gunakan min-heap k elemen dengan `container/heap`; O(n log(k+1)), ruang O(k), termasuk k=1. Rujuk jejak **Heap batas dan kandidat list**.
- `03-gabung-k-list` (**Sulit**) — `MergeKSorted(lists [][]int) []int`: `[[1,4],[1,3],[2,6]]→[1,1,2,3,4,6]`; kosong, list kosong di tengah, duplikat dan negatif. Setiap list ascending; gunakan priority queue berisi nilai+indeks list+indeks elemen, bukan mengurutkan semua elemen. O(k+N log(k+1)) waktu, O(k) auxiliary di luar output, k jumlah list dan N jumlah elemen; mencakup list-list kosong. Rujuk jejak **Heap batas dan kandidat list**.

#### `level-2/unit-03-graph`

Teori: vertex/edge, directed/undirected, weighted/unweighted, adjacency list/matrix, self-loop, multiedge, isolated vertex, connected component. Vertex 0..n-1. Untuk fungsi yang menerima n dan edges, n>=0 dan endpoint valid adalah prasyarat.

Contoh `01-adjacency-list`: n4, edges(0,1),(1,2), vertex3 terisolasi; cetak baris0..3 agar urutan pasti. `02-directed-dan-undirected`: edge0→1, tunjukkan berbeda dengan0↔1 dan matriks masing-masing.

Penelusuran manual — **Komponen dengan stack**: definisikan visited sebagai penanda vertex sudah ditemukan, memakai stack Level 1. Pada n=4, edge `(0,1),(1,2)`, start 0 mengunjungi 0/1/2; scan berikutnya melewati vertex 1 dan 2 yang sudah visited; vertex 3 memulai komponen kedua. Rujukan `CountComponents`: bagian jejak ini, bukan BFS/DFS Level 2 yang belum tersedia. Sertakan pseudocode singkat:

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

- `01-bangun-graph` — `BuildUndirected(n int, edges [][2]int) [][]int`: `n=3,[(0,1),(1,2)]→[[1],[0,2],[1]]`. Outer len tepat n, tetangga mengikuti urutan edges, parallel edges dipertahankan, self-loop menambahkan dua entri. Tes n0, vertex terisolasi, duplicate, self-loop. O(V+E) waktu/ruang.
- `02-periksa-edge` — `HasEdge(adj [][]int, u, v int) bool`: `[[1],[]],0,1→true`, arah sebaliknya false; kosong atau u/v di luar rentang false, row kosong, self-loop. O(deg(u))/O(1).
- `03-komponen-terhubung` (**Sulit**) — `CountComponents(n int, edges [][2]int) int`: graph undirected `n5,[(0,1),(1,2),(3,4)]→2`; n0→0, n3 tanpa edge→3, cycle dan self-loop. Gunakan visited dan traversal; O(V+E) waktu/ruang.

#### `level-2/unit-04-bfs`

Teori: eksplorasi per lapisan, queue dan mark visited saat enqueue, shortest path hanya untuk edge bobot sama, jarak vs urutan traversal.

Contoh `01-traversal-lapisan`: adj `[[1,2],[0,3],[0],[1]]`, start0→`[0 1 2 3]`. `02-jarak-tak-berbobot`: graph yang sama jarak dari0→`[0 1 1 2]`; jelaskan parent/rekonstruksi tanpa menambah soal terselubung.

Penelusuran manual — **Grid sebagai implicit graph**: tanpa menyalin grid, node `(r,c)` menghasilkan empat kandidat tetangga saat di-pop. Dari `(0,0)` pada `[[0,0,1],[1,0,0]]`, hanya `(0,1)` sah (dalam batas dan jalan). Tandai visited saat enqueue, bukan menunggu pop. Rujukan `GridDistance`: bagian jejak ini.

- `01-urutan-bfs` — `BFSOrder(adj [][]int, start int) []int`: contoh di atas; ikuti urutan tetangga yang diberikan, hanya komponen start. Start invalid/kosong→kosong; cycle, duplicate edge tidak menggandakan output, isolated. O(V+E) waktu/O(V) ruang.
- `02-jarak-terpendek` — `ShortestDistance(adj [][]int, start, target int) int`: contoh di atas0→3 adalah2; start=target valid→0; unreachable/indeks invalid→-1, directed edge dihormati. O(V+E)/O(V).
- `03-jalur-grid` (**Sulit**) — `GridDistance(grid [][]int, start, target [2]int) int`: rectangular grid 0=jalan,1=dinding; empat arah, jarak jumlah langkah. `[[0,0,1],[1,0,0]],(0,0),(1,2)→3`; kosong, titik invalid/terblokir, tak terjangkau→-1; start=target terbuka→0. Grid tidak diubah; O(RC) waktu/ruang. Row tidak sama panjang di luar kontrak.

#### `level-2/unit-05-dfs`

Teori: rekursif/stack eksplisit, preorder, visited, perbedaan visited permanen dan active recursion stack, DFS tidak menjamin shortest path.

Contoh `01-dfs-rekursif`: adj `[[1,2],[3],[],[]]`, mulai0→`[0 1 3 2]`. `02-dfs-iteratif`: graph yang sama, gunakan frame `(vertex, indeksTetanggaBerikutnya)` untuk meniru stack rekursif: tandai saat masuk frame, proses satu tetangga sesuai urutan, pop setelah semua tetangga selesai. Pertahankan output `[0 1 3 2]`; jangan push semua tetangga sekaligus dan menandainya terlalu dini.

Penjelasan contoh — **Frame, preorder, dan status aktif**: pada `[[1,2,3],[3],[],[]]`, push semua tetangga sekaligus dan penandaan terlalu dini bisa menghasilkan `[0 1 2 3]`, bukan preorder `[0 1 3 2]`. Kontraskan edge ke node selesai pada diamond `0→1,0→2,1→3,2→3` (3 selesai sebelum edge `2→3`) dengan edge ke node aktif pada `0→1→2→0`, yang menandakan siklus. Rujukan `DFSOrder` dan `HasDirectedCycle`: bagian jejak ini dan contoh frame iteratif.

- `01-urutan-dfs` — `DFSOrder(adj [][]int, start int) []int`: preorder mengikuti urutan tetangga; contoh di atas. Kosong/start invalid→kosong, cycle, isolated, disconnected. O(V+E)/O(V).
- `02-keterjangkauan` — `HasPath(adj [][]int, start, target int) bool`: pada contoh0→3 true,2→3 false; valid start=target true; invalid/kosong false. Directed adjacency dihormati. O(V+E)/O(V).
- `03-siklus-directed` (**Sulit**) — `HasDirectedCycle(adj [][]int) bool`: `[[1],[2],[0]]→true`; DAG diamond false, self-loop true, cycle di komponen selain0 true, kosong false. Gunakan tiga warna/active stack; O(V+E)/O(V).

#### `level-2/unit-06-two-pointers`

Teori: pointer dari kedua ujung atau searah, invariant, perlunya sorting pada pola tertentu, pointer scan tidak sama dengan nested loop O(n²).

Contoh `01-pasangan-terurut`: `[1,2,4,6,9]`, target10→nilai1 dan9 dengan two pointers. `02-palindrom`: palindrome rune `"katak"` true dan `"Go"` false tanpa membalik string.

Penelusuran manual — **Read/write dan satu indeks tetap**: pada `[1,1,2]`, read melewati duplikat 1 dan write menempatkan 2 sehingga prefix unik `[1,2]`. Pada data terurut `[-2,-1,0,1,2]`, tetapkan satu indeks bernilai `-2`, lalu pasangan `0,2` melengkapinya menjadi nol. Bedakan skip nilai duplikat saat mencari 3Sum dari penghapusan fisik input. Rujukan `RemoveDuplicates` dan `ThreeSum`: bagian jejak ini.

- `01-kuadrat-terurut` — `SortedSquares(nums []int) []int`: input ascending `[-4,-1,0,3,10]→[0,1,9,16,100]`; kosong, negatif semua, duplikat. O(n) waktu/output.
- `02-hapus-duplikat` — `RemoveDuplicates(nums []int) int`: ascending, in-place, `[1,1,2,2,3]→k3` dan `nums[:k]=[1,2,3]`; kosong0, semua sama, sudah unik. Abaikan suffix setelah k. O(n)/O(1).
- `03-three-sum` (**Sulit**) — `ThreeSum(nums []int) [][]int`: jumlah0, triplet nilai unik dengan tiap triplet ascending dan hasil lexicographic. `[-1,0,1,2,-1,-4]→[[-1,-1,2],[-1,0,1]]`; `[0,0,0,0]→[[0,0,0]]`, kurang3/kosong/tanpa solusi→kosong. Maksimal200 elemen. Salin lalu sort dan two pointers; input tetap. O(n²) waktu, O(n) auxiliary di luar output.

#### `level-2/unit-07-sliding-window`

Teori: fixed vs variable window, menambah kanan/mengurangi kiri, invariant frekuensi, kenapa sum-window biasa gagal untuk beberapa kondisi jika angka negatif.

Contoh `01-window-tetap`: `[2,1,5,1,3],k3`, jumlah window8,7,9 dan maksimum9. `02-window-unik`: `"abcabcbb"` menghasilkan panjang3 dan jejak pointer/frekuensi.

Contoh `03-frekuensi-kebutuhan`: kebutuhan `AAB`, periksa window `ABA`, lalu lepas `A` di kiri menjadi `BA`; cetak `ABA: true` dan `BA: false`. Jelaskan multiplicity (dua A), dan penghitung jumlah jenis rune yang memenuhi frekuensi hanya berubah saat melintasi batas kebutuhan: A dari 2 ke 1 membuat satu jenis tidak lagi terpenuhi. Sesudah window valid, susutkan dari kiri sambil memperbarui kandidat; seri menyimpan awal terkecil. Program hanya memeriksa satu perpindahan, tidak mencari minimum atau mengimplementasikan API latihan. Rujukan untuk `MinWindow`: bagian contoh frekuensi kebutuhan ini.

- `01-jumlah-window-maksimum` — `MaxWindowSum(nums []int, k int) (int,bool)`: contoh→9,true; semua negatif tetap negatif yang benar; k<=0/k>len/kosong→0,false; k1 dan k=len. O(n)/O(1).
- `02-substring-unik` — `LongestUniqueLength(s string) int`: `"abcabcbb"→3`, `"😊a😊b"→3`, kosong0, semua sama1. Ukur rune, O(r) waktu/O(u) ruang.
- `03-window-minimum` (**Sulit**) — `MinWindow(s, target string) string`: `"ADOBECODEBANC","ABC"→"BANC"`; multiplicity wajib, misalnya `"aaab","aab"→"aab"`; ikatan panjang pilih awal paling kiri; target kosong/tidak ada solusi→`""`; Unicode `"😊a界😊","界😊"→"界😊"`. Target O(r+t) waktu/O(r+t) ruang dengan representasi rune dan map.

#### `level-2/unit-08-prefix-sum`

Teori: prefix dengan sentinel0, range [l,r] inklusif = prefix[r+1]-prefix[l], off-by-one, prefix+map dan prefix awal0 untuk subarray mulai indeks0.

Contoh `01-prefix-dan-range`: `[2,4,1,3]→prefix[0 2 6 7 10]`, range1..3→8.

Contoh `02-prefix-dan-frekuensi`: untuk `[2,-2,3,-3]` dan target `0`, gunakan prefix terdahulu `[0,2,0,3]` serta prefix terakhir `0`. Cetak `awal subarray yang cocok: 2` lalu `frekuensi prefix 0 setelah dicatat: 3`. Angka 2 adalah jumlah awal yang cocok, bukan indeks. Jelaskan `prefix[j]-prefix[i]=target`, sentinel `0` untuk awal indeks 0, frekuensi (bukan sekadar set), dan cek sebelum menyisipkan prefix aktif agar subarray kosong tidak dihitung. Program hanya mendemonstrasikan satu posisi akhir, bukan fungsi penghitung penuh/API latihan. Rujukan untuk `CountSubarraysSum`: bagian contoh prefix dan frekuensi ini.

Contoh `03-prefix-dua-dimensi`: matrix `[[1,2],[3,4]]`, cetak jumlah seluruh matrix `10` lalu baris kedua `7`. Ajarkan tabel `P` berukuran (R+1)×(C+1) dengan baris/kolom sentinel nol, konstruksi `P[i+1][j+1] = matrix[i][j] + P[i][j+1] + P[i+1][j] - P[i][j]`, dan query inklusif `P[r2+1][c2+1] - P[r1][c2+1] - P[r2+1][c1] + P[r1][c1]`. Jelaskan inclusion-exclusion: irisan pojok kiri atas terkurangi dua kali sehingga harus ditambah kembali.

- `01-bangun-prefix` — `PrefixSums(nums []int) []int`: `[2,-1,3]→[0,2,1,4]`, kosong→[0], satu elemen, nol. O(n) waktu/output.
- `02-query-range` — `RangeSums(nums []int, queries [][2]int) []int`: `[2,4,1,3],[(1,3),(0,0)]→[8,2]`; valid0<=l<=r<len merupakan prasyarat; full range, angka negatif, queries kosong termasuk nums kosong. O(n+q) waktu/O(n+q) ruang termasuk output.
- `03-hitung-subarray` (**Sulit**) — `CountSubarraysSum(nums []int, target int) int`: `[1,1,1],2→2`; `[1,-1,0],0→3`; `[0,0,0],0→6`; kosong→0. Subarray kontigu tidak kosong, negatif didukung. Prefix frequency map O(n) waktu/ruang.
- `04-query-submatriks` (**Menengah (penguatan)**) — `func SubmatrixSums(matrix [][]int, queries [][4]int) []int`: query `[r1,c1,r2,c2]` berbasis nol, kedua sudut inklusif. Matriks persegi panjang maksimal 10.000 sel, nilai mengikuti kontrak umum; koordinat valid dan berurutan adalah prasyarat. Jika matriks tidak memiliki sel, hanya query kosong yang valid. Hasil mengikuti urutan query dan mempertahankan duplikat; query kosong → hasil kosong, langsung tanpa membangun prefix. Tidak memutasi argumen. Target O(RC+q) waktu pada matriks bersel, O(RC) auxiliary di luar hasil O(q); jalur query kosong langsung mengembalikan hasil kosong. Kasus wajib: `[[1,2],[3,4]],[(0,0,1,1),(1,0,1,1)] → [10,7]`; `[[2,-3,4],[5,6,-7]],[(0,1,1,2),(1,2,1,2),(0,1,1,2)] → [0,-7,0]`; `nil,nil → []`; `[[],[]],[] → []`; matriks bersel dengan query kosong → `[]`; verifikasi matrix dan queries tetap. `main.go` memakai kasus pertama dan menghasilkan `[10 7]`. Rujukan belajar: sentinel dan inclusion-exclusion pada `03-prefix-dua-dimensi`.

#### `level-2/unit-09-divide-and-conquer`

Teori: divide/solve/combine, recurrence dasar, beda dengan DP (subproblem tumpang tindih), merge sort, pembagian indeks yang tidak menyalin tiap tahap bila tidak perlu.

Contoh `01-merge-sort`: `[8,3,2,9,7]→[2 3 7 8 9]` lengkap dengan trace pembagian dan penggabungan. `02-pangkat-cepat`: 2^10→1024, jelaskan membagi eksponen dibanding sepuluh perkalian linear.

Penjelasan `01-merge-sort` — **Inversi silang saat merge**: kedua bagian `[2,4]` dan `[1,3]` sudah terurut (invariant). Mengambil 1 lebih dahulu menyumbang 2 inversi silang karena kedua elemen kiri tersisa lebih besar; kunci setara tidak menambah inversi. Rujukan `CountInversions`: bagian jejak ini.

- `01-pangkat-cepat` — `Power(base int64, exp int) int64`: exp>=0 dan hasil/intermediate muat int64; `2,10→1024`, exp0→1 termasuk0^0, base negatif dengan eksponen ganjil/genap, base0 exp>0→0. Target O(log exp) waktu/O(log exp) stack rekursif.
- `02-merge-sort` — `MergeSort(nums []int) []int`: `[5,1,4,1]→[1,1,4,5]`; kosong, sorted/reversed, negatif; input tetap. O(n log n) waktu/O(n) auxiliary, reuse satu buffer kerja.
- `03-hitung-inversi` (**Sulit**) — `CountInversions(nums []int) int64`: pasangan i<j dengan nums[i]>nums[j]; `[2,4,1,3,5]→3`, `[3,2,1]→3`, duplikat setara bukan inversi, kosong0. Input tetap; merge-count O(n log n)/O(n).

### 5. Spesifikasi unit Level 3 — Fase 18–24

Tautkan Level 1–2 yang benar-benar dibutuhkan. Materi membedakan greedy vs DP, backtracking vs traversal, BFS vs Dijkstra, dan tree biasa vs trie. Jangan mengharuskan jawaban latihan sebelumnya tersedia: contoh dan tipe masing-masing unit mandiri.

#### `level-3/unit-01-dynamic-programming`

Teori: state, transition, base case, urutan perhitungan, overlapping subproblems, memoization vs tabulation, rolling state, cara merumuskan DP sebelum menulis kode.

Contoh `01-memoization`: Fibonacci10→55 dengan cache dan penjelasan pohon subproblem berulang. `02-tabulation`: minimum biaya menaiki tangga dengan biaya `[10,15,20]` dan boleh mulai indeks0/1, hasil15; jelaskan transisi dan state akhir di luar tangga.

Penelusuran manual — **State amount dan LCS prefix**: untuk koin `[2]`, state `0=0`, `1` tak terjangkau, `2=1`, `3` tak terjangkau, `4=2`; tabulasi amount menaik hanya memperpanjang state yang terjangkau. Untuk LCS `"ab"` dan `"ac"`, gunakan tabel prefix kecil berikut; baris/kolom kosong nol, cocok membaca diagonal+1, berbeda mengambil maksimum atas/kiri. Isi baris dari atas dan kolom dari kiri; dua baris/rolling state menyimpan baris sebelumnya dan baris aktif, bukan seluruh tabel. Kedua pola ini berbeda dari Fibonacci; jelaskan state/transisinya tanpa kode solusi. Rujukan `MinCoins` dan `LCSLength`: bagian jejak ini.

| Prefix a \ Prefix b | kosong | a | ac |
| --- | --- | --- | --- |
| kosong | 0 | 0 | 0 |
| a | 0 | 1 | 1 |
| ab | 0 | 1 | 1 |

- `01-fibonacci` — `Fibonacci(n int) int64`: n0..90; `10→55`,0→0,1→1,90→2880067194370816120. Tabulation rolling O(n)/O(1).
- `02-coin-change` — `MinCoins(coins []int, amount int) int`: nominal positif, boleh dipakai berulang, amount0..10.000; `[1,2,5],11→3`, `[2],3→-1`, amount0→0 termasuk coins kosong, kosong+positif→-1. O(amount·len(coins)) waktu/O(amount) ruang.
- `03-longest-common-subsequence` (**Sulit**) — `LCSLength(a, b string) int`: `"abcde","ace"→3`, `"😊a界","😊界"→2`, tanpa kecocokan/kosong→0, rune berulang. Maksimal200 rune per string; bedakan subsequence dengan substring. Target O(mn) waktu/O(min(m,n)) state DP; konversi rune membutuhkan O(m+n) tambahan dan harus disebutkan terpisah, bukan diklaim total O(min).

#### `level-3/unit-02-greedy`

Teori: pilihan lokal, greedy-choice property, exchange argument, greedy tidak universal; contoh coin1,3,4 amount6 menggagalkan ambil koin terbesar.

Contoh `01-pilih-aktivitas`: interval half-open `[(1,3),(2,5),(3,4),(4,7)]`, pilih `(1,3),(3,4),(4,7)`, jumlah3 dengan sort waktu selesai. `02-koin-kanonik`: nominal25,10,5,1 untuk41 menghasilkan25,10,5,1; bandingkan counterexample1,3,4 tanpa mengklaim greedy berlaku untuk semua mata uang.

Penelusuran manual — **Platform half-open dan lapisan lompatan**: `[1,3)` dan `[3,4)` membutuhkan puncak 1 karena departure diproses dahulu pada waktu seri. Pada `[2,3,1,1,4]`, jangkauan pertama berakhir di indeks 2; memindai lapisan berikutnya memperluas hingga indeks 4. Jangkauan maksimal mewakili semua posisi yang dapat dicapai per jumlah lompatan; stagnasi sebelum tujuan berarti tidak terjangkau. Rujukan `MinPlatforms` dan `MinJumps`: bagian jejak ini.

- `01-aktivitas-maksimum` — `MaxActivities(intervals [][2]int) int`: interval [start,end), start<end, aktivitas berdampingan boleh. Contoh di atas→3; kosong0, seluruh overlap1, negatif dan urutan input acak. Salin sebelum sorting; O(n log n) waktu/O(n) salinan.
- `02-platform-minimum` — `MinPlatforms(arrivals, departures []int) int`: panjang sama, setiap arrival<departure, interval half-open sehingga kedatangan tepat saat keberangkatan boleh memakai platform sama. `[1,2,5],[4,3,6]→2`; kosong0, tidak overlap1, semua overlap, tie arrival/departure. Tidak mengubah kedua input; sort salinan dan two pointers, O(n log n)/O(n).
- `03-lompatan-minimum` (**Sulit**) — `MinJumps(nums []int) int`: nilai nonnegatif menyatakan jarak maksimum lompatan; `[2,3,1,1,4]→2`, `[3,2,1,0,4]→-1`; kosong/satu elemen→0, `[0,1]→-1`, overshoot diperbolehkan untuk mencapai indeks terakhir. O(n)/O(1), greedy batas jangkauan.

#### `level-3/unit-03-backtracking`

Teori: search tree, pilih–rekursi–batalkan, pruning, salin state saat menyimpan hasil, mutable slice aliasing, deduplikasi.

Contoh `01-kombinasi-k-elemen`: n4,k2 menghasilkan `[1 2],[1 3],[1 4],[2 3],[2 4],[3 4]`. `02-maze-backtracking`: grid2×2 semua terbuka, mulai kiri-atas ke kanan-bawah, DFS arah kanan lalu bawah lalu kiri lalu atas dan larangan mengunjungi sel dalam path yang sama menghasilkan dua jalur sederhana; cetak koordinat kedua jalur, jelaskan visited di-unmark saat kembali.

Penelusuran manual — **Pruning ratu dan duplikat per kedalaman**: `(0,1)` dan `(1,2)` bentrok karena `row-col` sama; periksa kolom serta dua diagonal `row-col`/`row+col`. Untuk `[1a,1b,2]`, lewati `1b` di kedalaman sama bila `1a` belum dipakai pada jalur aktif; boleh memakainya setelah `1a` dipilih pada posisi sebelumnya. Label a/b hanya membedakan kemunculan, bukan nilai. Rujukan `SolveNQueens` dan `PermuteUnique`: bagian jejak ini.

- `01-subset` — `Subsets(nums []int) [][]int`: input nilai unik; `[1,2]→[[],[1],[1,2],[2]]`; urutan DFS pilih indeks menaik sesuai input, bukan sort input; kosong→`[[]]`, satu nilai, tiga nilai. Maksimal12 elemen. O(n·2^n) termasuk output, O(n) stack.
- `02-permutasi-unik` — `PermuteUnique(nums []int) [][]int`: `[1,1,2]→[[1,1,2],[1,2,1],[2,1,1]]`; output lexicographic, kosong→`[[]]`, semua sama, negatif. Maksimal8 elemen; salin lalu sort untuk melewati duplikat. O(n·n!) batas atas termasuk output, O(n) auxiliary.
- `03-n-queens` (**Sulit**) — `SolveNQueens(n int) [][]string`: n0..8, tiap board berisi n string berkarakter `.`/`Q`; urutan solusi DFS baris dari0 dan kolom ascending. n4 tepat `[[".Q..","...Q","Q...","..Q."],["..Q.","Q...","...Q",".Q.."]]`; n1→`[["Q"]]`, n2/n3→kosong, n0→satu board kosong. O(n!·n²) batas atas termasuk serialisasi solusi; O(n) state pencarian di luar output jika board diserialisasi dari posisi ratu, bukan menyalin seluruh board tiap cabang.

#### `level-3/unit-04-topological-sort`

Teori: DAG, indegree, Kahn vs DFS postorder, tidak semua graph bisa diurutkan, beberapa jawaban sah; pilih urutan lexicographic/smallest-ready agar soal punya hasil deterministik.

Contoh `01-kahn`: n4, edges0→2,1→2,2→3, hasil `[0 1 2 3]` dengan min-heap vertex siap. `02-dfs-postorder`: pada DAG yang sama, DFS mulai vertex indeks terkecil dan menelusuri tetangga sesuai urutan edge menghasilkan postorder `[3 2 0 1]`, dibalik menjadi `[1 0 2 3]`; cetak `urutan DFS: [1 0 2 3]`. Pada graph `0→1→0`, cetak `siklus: true` dan jangan cetak urutan parsial. Jelaskan bahwa DFS ini tidak menjanjikan urutan leksikografis; soal dengan tie-break terkecil memakai Kahn+min-heap.

Penelusuran manual — **Constraint beda pertama dan prefix**: kata `za,zb` hanya memberi edge `a→b` dari beda pertama, sementara `z` tetap node. Prefix lebih pendek dahulu (`ab,abc`) valid tanpa edge baru; prefix lebih panjang dahulu (`abc,ab`) invalid. Rujukan `AlienOrder`: bagian jejak ini dan contoh `01-kahn` untuk tie-break; contoh DFS memperlihatkan metode pembanding.

- `01-urutan-topologis` — `TopologicalOrder(n int, edges [][2]int) ([]int,bool)`: edges menyatakan from→to, vertex0..n-1 valid, duplicate diperbolehkan. Contoh DAG di atas→([0,1,2,3],true); pilih vertex siap terkecil setiap langkah; cycle→(nil,false), n0→(kosong,true), terisolasi dan self-loop. O((V+E) log V) waktu/O(V+E) ruang dengan priority queue.
- `02-jadwal-kuliah` — `CanFinish(numCourses int, prerequisites [][2]int) bool`: pasangan `[course, prerequisite]`, arah prerequisite→course. `2,[(1,0)]→true`, tambah(0,1)→false; nol course true, disconnected cycle false, duplicate prerequisite tidak mengubah hasil. O(V+E) waktu/ruang.
- `03-alfabet-asing` (**Sulit**) — `AlienOrder(words []string) (string,bool)`: infer order dari pasangan kata bersebelahan yang sudah diurutkan dalam alfabet asing; sertakan setiap rune yang muncul. `["wrt","wrf","er","ett","rftt"]→("wertf",true)`; prefix invalid `["abc","ab"]`→("",false); cycle→("",false); kosong→("",true). Jika banyak order sah, pilih rune terkecil secara codepoint yang indegree0; `["ab","ab"]→("ab",true)`, `["😊a","😊b"]→("ab😊",true)`. Constraint edge duplikat dihitung sekali. O(total rune + (U+E)log U), ruang O(total rune+U+E).

#### `level-3/unit-05-dijkstra`

Teori: weighted shortest path, relaksasi, min-heap distance, stale entry, nonnegative weight termasuk0, BFS untuk bobot seragam; negative edge di luar kontrak, bukan diam-diam didukung.

Untuk ketiga soal: graph directed, n0..1.000, edges maksimal10.000 bertipe `[from,to,weight]`, endpoint valid, weight0..1.000; parallel edges/self-loop diperbolehkan. Hindari penjumlahan sentinel infinity; jangan menambahkan jarak dari vertex tak terjangkau.

Contoh `01-relaksasi`: n4, edges(0,1,4),(0,2,1),(2,1,2),(1,3,1),(2,3,5), source0→dist `[0 3 1 4]`; cetak pembaruan yang dijelaskan termasuk stale heap entry. `02-rekonstruksi-jalur`: graph sama, jalur0→3 adalah `[0 2 1 3]`, biaya4; parent diubah hanya pada perbaikan jarak.

Penjelasan `02-rekonstruksi-jalur` — **Parent hanya saat jarak membaik**: urutan deterministik hanya wajib bila kontrak memintanya; `ShortestPath` menerima lebih dari satu jalur optimum. Parent tidak ditimpa pada jarak seri. Pada edge dua arah berbobot nol, jarak seri dapat membuat parent saling menunjuk jika ditimpa, sehingga rekonstruksi berputar. Rujukan `ShortestPath`: bagian jejak ini.

- `01-semua-jarak` — `ShortestDistances(n int, edges [][3]int, source int) []int`: contoh di atas→[0,3,1,4], unreachable=-1; source invalid→slice panjang n berisi-1, n0→kosong. Tes nol bobot, parallel edge dengan bobot berbeda, vertex terisolasi, stale-entry route. O((V+E)log(V+E)) waktu/O(V+E) ruang untuk heap lazy duplicate entries.
- `02-network-delay` — `NetworkDelay(n int, edges [][3]int, source int) int`: jarak maksimum dari source jika semua vertex terjangkau. n3 edges(0,1,1),(1,2,2),source0→3; disconnected/source invalid/n0→-1; satu vertex tanpa edge→0, bobot0. Kompleksitas sama seperti soal pertama; fungsi mandiri, bukan import jawaban soal lain.
- `03-jalur-terpendek` (**Sulit**) — `ShortestPath(n int, edges [][3]int, source, target int) ([]int,int)`: graph contoh0→3→([0,2,1,3],4); invalid/unreachable→(nil,-1); source=target valid→([source],0). Pada tie, jalur minimum mana pun diterima; tes memvalidasi endpoint, keberadaan setiap edge, dan total biaya memakai bobot terkecil untuk parallel edges, bukan memaksakan satu parent. Tes alternatif setara, zero-weight cycle, dan parent yang harus diperbarui. Target kompleksitas sama ditambah panjang output path; rekonstruksi tidak boleh berputar pada zero-weight cycle.

#### `level-3/unit-06-trie`

Teori: prefix tree, node/edge/rune, terminal flag berbeda dari sekadar prefix, map child, tradeoff memori vs hash lookup, complexitas berdasarkan panjang kata.

Contoh `01-insert-search-prefix`: insert `"go"` dan `"golang"`; search"go" true, search"gol" false, startsWith"gol" true. `02-autocomplete`: kata `"go","golang","gone","java"` dengan prefix"go" mencetak `["go","golang","gone"]` dalam urutan lexicographic menggunakan traversal child rune yang diurutkan.

Penelusuran manual — **Hitungan prefix dan batas segmentasi**: saat menyisipkan `go` dua kali lalu `gone`, penghitung node `go` menjadi 3; penghitungan kemunculan berbeda dari daftar autocomplete. Untuk `"aaaaab"` dengan dictionary `"aaaa","aaa","aab"`, memilih terpanjang dahulu menyisakan `"ab"` dan gagal, tetapi `"aaa" + "aab"` berhasil. Tautkan teori DP Level 3 U1: state adalah batas indeks yang dapat dicapai; dari batas terjangkau, telusuri trie dan tandai batas baru hanya pada node terminal. Segmentasi bukan greedy. Rujukan `CountWithPrefix` dan `CanSegment`: bagian jejak ini, bukan jawaban latihan DP.

- `01-trie-dasar` — `type Trie struct { children map[rune]*Trie; terminal bool }`; API `NewTrie() *Trie`, `(*Trie).Insert(word string)`, `.Search(word string) bool`, `.StartsWith(prefix string) bool`. Constructor dan metode merupakan stub. Urutan insert"go","golang", Search"go"true,Search"gol"false,StartsWith"gol"true. Empty word sah: Search("") hanya true setelah Insert(""); StartsWith("") selalu true. Tes duplicate insert dan Unicode. O(panjang rune) tiap operasi, ruang sesuai total rune node unik; receiver diperoleh dari constructor.
- `02-hitung-prefix` — berikan `type PrefixNode struct { children map[rune]*PrefixNode; count int }`. `CountWithPrefix(words []string, prefix string) int`: `["go","golang","gone","java"],"go"→3`; duplikat dihitung sesuai jumlah kemunculan; prefix kosong→len(words); kosong→0; Unicode. Bangun trie hitungan dalam fungsi; O(total rune+panjang prefix) waktu, O(total rune) ruang.
- `03-segmentasi-kata` (**Sulit**) — berikan `type WordNode struct { children map[rune]*WordNode; terminal bool }`. `CanSegment(s string, dictionary []string) bool`: kata dictionary tidak kosong, duplikat boleh, pemakaian berulang diperbolehkan; `"leetcode",["leet","code"]→true`; `"catsandog",["cats","dog","sand","and","cat"]→false`; s kosong true termasuk dictionary kosong, s nonkosong dengan dictionary kosong false; `"你好你好",["你好"]→true`. Trie+DP, hindari rekursi eksponensial tanpa memo; O(total rune dictionary + r·L) waktu dan O(total rune dictionary+r) ruang, L panjang kata terpanjang.

#### `level-3/unit-07-union-find`

Teori: himpunan terpisah, representative, path compression, union by size, amortized inverse Ackermann bukan O(1) worst-case, bukan pengganti pencarian path graph.

Contoh `01-union-by-size`: n5, Union(0,1),Union(1,2); Connected(0,2)true,Connected(0,4)false, jumlah komponen3. `02-cycle-undirected`: edges(0,1),(1,2),(2,0); edge terakhir menutup cycle.

Penelusuran manual — **Representative tetangga unik**: pada `[[1,1],[1,0]]`, kandidat `(1,1)` bertetangga darat dengan `(0,1)` dan `(1,0)`, keduanya memiliki representative identik. Ukuran komponen 3 dihitung sekali lalu ditambah 1, hasil 4. Rujukan `LargestIsland`: bagian jejak ini untuk mencegah hitung ganda.

- `01-disjoint-set` — `type DisjointSet struct { parent []int; size []int; components int }`. API `NewDisjointSet(n int) *DisjointSet`, `(*DisjointSet).Find(x int) int`, `.Union(a,b int) bool`, `.Connected(a,b int) bool`, `.Components() int`. n>=0, indeks valid; constructor saja untuk n0. Union mengembalikan true hanya bila dua himpunan bergabung; repeated/self union false dan tidak mengurangi jumlah. Tes urutan contoh, n0, redundant union, beberapa komponen; jangan memaksa ID representative tertentu. Constructor O(n), operasi amortized O(alpha(n)), Components O(1).
- `02-edge-redundan` — `FirstRedundantEdge(n int, edges [][2]int) ([2]int,bool)`: graph undirected, endpoint valid. n3,[(0,1),(1,2),(2,0)]→([2,0],true); kembalikan edge pertama sesuai urutan yang menutup cycle; tanpa cycle/kosong→([0,0],false); self-loop dan parallel edge dites. O((V+E)alpha(V)) waktu/O(V) ruang.
- `03-pulau-terbesar` (**Sulit**) — `LargestIsland(grid [][]int) int`: rectangular grid0/1, empat arah, boleh mengubah paling banyak satu0 menjadi1 secara konseptual; input tetap. `[[1,0],[0,1]]→3`, semua1 pada2×2→4, semua0 nonkosong→1, kosong/row panjang0→0. Tes zero yang menyentuh komponen sama dari beberapa arah agar ukurannya tidak dihitung berulang; misalnya `[[1,1],[1,0]]→4`. Maksimal10.000 sel; bangun DSU sel darat lalu gabungkan ukuran representative tetangga yang berbeda. O(RC·alpha(RC)) waktu/O(RC) ruang.

## Verification

Jalankan setelah seluruh edit **fase aktif kurikulum** selesai, dari root proyek, tanpa env var khusus dan tanpa network. Go (1.22 atau lebih baru) dan `jq` adalah prasyarat pemeriksaan yang sudah dipakai di bawah, bukan dependency modul. Isi `fase`, `unit`, dan jumlah yang diharapkan dari kolom `Contoh`/`Latihan` tabel fase; default 2/3 termasuk Fase 01, 3/3 pada Fase 03/06/07/15, 2/4 pada Fase 08, dan 3/4 pada Fase 16. Untuk implementasi pertama gunakan:

```bash
fase=01
unit=level-1/unit-01-big-o
expected_examples=2
expected_exercises=3
case "$fase" in
  03|06|07|15) expected_examples=3 ;;
  08) expected_exercises=4 ;;
  16) expected_examples=3; expected_exercises=4 ;;
esac
shopt -s nullglob
examples=("$unit"/contoh/*/)
exercises=("$unit"/latihan/*/)
if (( ${#examples[@]} != expected_examples || ${#exercises[@]} != expected_exercises )); then
  printf 'ERROR: jumlah direktori tidak sesuai fase %s: contoh %d/%d, latihan %d/%d\n' \
    "$fase" "${#examples[@]}" "$expected_examples" "${#exercises[@]}" "$expected_exercises" >&2
  exit 1
fi
audit=$(mktemp -d)
```

Seluruh perintah di bawah dibatasi ke `unit` tersebut. Tidak menjalankan `go test ./...` dari root, tidak menghitung package seluruh kurikulum, dan tidak memverifikasi unit terdahulu yang jawabannya mungkin sudah diubah peserta. Tolak mismatch jumlah direktori sebelum loop apa pun. Jumlah package unit aktif adalah `expected_examples + expected_exercises`, satu package per folder. Status hijau berlaku untuk kompilasi dan contoh; seluruh latihan kosong, termasuk penguatan, harus FAIL secara terkontrol.

### Kompilasi dan contoh unit aktif

1. Jalankan `go test "./$unit/..." -run '^$' -count=1`: seluruh `expected_examples + expected_exercises` package unit aktif harus berhasil dikompilasi terlebih dahulu. Ini compile-only check, bukan bukti jawaban benar.
2. Jalankan seluruh `expected_examples` contoh:

   ```bash
   for dir in "${examples[@]}"; do
     dir=${dir%/}
     printf '\n== %s ==\n' "$dir"
     go run "./$dir" || exit 1
   done
   ```

   Tepat `expected_examples` eksekusi harus sukses dan sesuai output spesifikasi/README unit, termasuk contoh tambahan. Pada Fase 01, contoh linear menghasilkan jumlah12/kunjungan3/pasangan9 dan contoh logaritmik menghasilkan langkah4. Pada Fase 03, `Go😊` harus menghasilkan6 byte/3 rune serta contoh ekspansi pusat menghasilkan `ganjil: a😊a` dan `genap: 😊😊`; pada Fase 22, graph contoh menghasilkan jarak `[0 3 1 4]` dan jalur `[0 2 1 3]` biaya4. Semua contoh lainnya, termasuk demonstrasi tambahan Fase 06/07/15/16 dan DFS postorder Fase 21, memakai input/output persis di spesifikasi masing-masing. Jangan membuat output bergantung pada alamat pointer, waktu, urutan map, atau kapasitas append bawaan Go.

### FAIL awal dan kasus tepi unit aktif

3. Jalankan tes seluruh `expected_exercises` latihan baru dan pastikan kegagalan sesuai rencana:

   ```bash
   if go test -json "./$unit/latihan/..." -count=1 > "$audit/initial-tests.jsonl"; then
     printf '%s\n' 'ERROR: latihan kosong seharusnya FAIL' >&2
     exit 1
   fi
   jq -s -e --argjson expected "$expected_exercises" '[.[] | select(.Action == "fail" and .Test == null)] | length == $expected' "$audit/initial-tests.jsonl"
   jq -s -e 'all(.[]; .Action != "skip")' "$audit/initial-tests.jsonl"
   jq -s -e 'group_by(.Package) | all(.[]; any(.[]; ((.Output // "") | contains("jawaban panic: belum dikerjakan"))))' "$audit/initial-tests.jsonl"
   ```

   Ketiga assertion jq harus sukses. Pastikan tidak ada build error. Wrapper `runCase` membuat setiap subtest normal/tepi unit aktif dipanggil walaupun jawaban kosong; jangan mengganti assertion dengan SKIP atau mengisi solusi untuk mendapatkan hasil hijau.

4. Jalankan main masing-masing latihan baru untuk memastikan template bisa dieksekusi:

   ```bash
   for dir in "${exercises[@]}"; do
     dir=${dir%/}
     log="$audit/${dir##*/}.log"
     if go run "./$dir" > "$log" 2>&1; then
       printf 'ERROR: template kosong seharusnya panic: %s\n' "$dir" >&2
       exit 1
     fi
     grep -q '^panic: belum dikerjakan' "$log" || exit 1
   done
   ```

   Seluruh `expected_exercises` program harus exit nonzero dengan `panic: belum dikerjakan`, bukan error kompilasi. README menjelaskan perilaku yang sama, termasuk latihan penguatan.

### QA jawaban sementara sesuai fase

5. Bukti referensi berikut hanya dijalankan pada fase yang memuat soalnya, bukan serentak dan bukan menunggu semua unit selesai. Fase lain cukup menjalankan pemeriksaan 1–4 dan kelengkapan unit. Referensi bukan materi/kunci jawaban yang dikirim.

   | Fase | Soal relatif terhadap `$unit/latihan/` | Implementasi referensi dan hasil yang harus diterima tes |
   | --- | --- | --- |
   | 01 | `01-jumlah-linear` | Loop akumulasi; normal/kosong/negatif/satu elemen PASS; `go run .` mencetak5. |
   | 03 | `02-balik-string` | Balik slice rune; seluruh tes termasuk emoji/non-ASCII PASS; `go run .` mencetak `😊oG`. |
   | 05 | `01-stack` | Slice LIFO dengan bool saat kosong; interleaving, isi ulang, Peek/Len PASS. |
   | 08 | `04-insertion-sort-stabil` | Insertion sort pada salinan, bukan sort pustaka; stabilitas tie dengan ID bukan alfabet, negatif, kosong, input tetap dan hasil tidak mengalias input PASS; main menghasilkan `[{1 B} {2 A} {2 C}]`. |
   | 11 | `01-bangun-graph` | Alokasikan n row, append kedua arah sesuai urutan; nil/empty row, self-loop dan duplicate PASS. |
   | 16 | `04-query-submatriks` | Prefix 2D sentinel/inclusion-exclusion; negatif, off-by-one, duplikat, query kosong, nil dan baris kosong, input tetap PASS; main menghasilkan `[10 7]`. |
   | 22 | `03-jalur-terpendek` | Dijkstra heap lazy, parent berubah hanya saat jarak membaik; alternatif setara, zero-weight cycle, unreachable dan source=target PASS. |
   | 24 | `03-pulau-terbesar` | DSU tanah dan deduplikasi representative tetangga; semua0/semua1/kosong/komponen tersentuh berulang PASS. |

   Pada fase dalam tabel, tetapkan `soal` sesuai slug baris. Buat `$audit/reference/go.mod` (`module verification`, `go 1.22`), salin `main.go` dan `jawaban_test.go` dari `"$unit/latihan/$soal"`, dan buat `jawaban.go` referensi baru di direktori sementara tersebut berdasarkan kontrak. Jangan mengubah template di working tree. Setelah referensi selesai ditulis, jalankan `(cd "$audit/reference" && go test . -v -count=1 && go run .)`: tes harus PASS dan main menunjukkan hasil yang sesuai contoh soal.

6. Hanya pada Fase 01, buat `$audit/wrong-sum` dengan go.mod module `verification`, go1.22, salin tes Sum, dan buat `jawaban.go` berisi `package main` dan `func Sum(nums []int) int { return 0 }`. Jalankan `(cd "$audit/wrong-sum" && go test . -count=1)`: harus FAIL karena `[2,-1,4]` semestinya5, tanpa panic/build error. Ini membuktikan tes menolak jawaban salah, bukan hanya mendeteksi penanda template. Referensi QA tidak pernah disalin balik ke proyek; buang direktori sementara setelah bukti dicatat.

### Kelengkapan dan serah-terima fase

7. Periksa hanya unit aktif: satu README materi, `expected_examples` contoh executable, serta `expected_exercises` README soal dan masing-masing main/template/test. `03-...` selalu berlabel **Sulit**; jika ada, `04-...` berlabel **Menengah (penguatan)** dan opsional bagi peserta, dengan file/tes/verifikasi tetap wajib. Periksa navigasi root→unit→contoh/soal→unit/root untuk seluruh item termasuk tambahan. Di samping tiap tautan latihan harus ada konsep dan rujukan langsung ke bagian teori/jejak/contoh yang membekalinya; cek sasaran tautan tersedia, bukan jawaban lama atau pola unit mendatang. README unit memuat urutan belajar `01, 02, 04 (penguatan), 03` bila ada tambahan, selainnya `01, 02, 03`. Root tetap memakai kolom Fase/Unit/Status tanpa kolom jumlah; hanya unit tersedia yang bertaut, unit mendatang teks `Direncanakan`, tanpa placeholder. Jangan membuat dokumen laporan fase baru: gunakan status navigasi README dan laporan chat.
8. Fase selesai bila kompilasi seluruh package PASS, `expected_examples` contoh sukses dengan output benar, `expected_exercises` latihan awal FAIL sesuai penanda, seluruh main template panic sesuai penanda, tautan/rujukan valid, serta QA referensi tambahan PASS bila fase memerlukannya. Laporan menyebut nomor/unit fase yang selesai, perintah dan hasil aktual, dan satu fase berikutnya yang **belum dikerjakan**. Jangan mengklaim seluruh24 unit sudah dibuat atau seluruh tes hijau.

## Assumptions & contingencies

- Materi berbahasa Indonesia, istilah teknis Inggris tetap disebutkan, dan peserta belum diasumsikan menguasai Go. Sediakan pengantar sintaks singkat di README root/unit saat dibutuhkan, bukan bab tambahan di luar24 topik.
- Cakupan akhir tetap seluruh24 topik, tetapi pengiriman dilakukan satu unit per eksekusi. Eksekusi pertama hanya Fase01; fase selanjutnya dimulai atas permintaan pengguna setelah fase sebelumnya selesai diverifikasi. Jangan membagi kerja berdasarkan seluruh folder level atau menjalankan beberapa fase sekaligus. Tidak ada commit kecuali pengguna memintanya.
- Jika Go pada lingkungan eksekusi berbeda dari hasil observasi, gunakan Go1.22 atau lebih baru dan fitur standard library yang tersedia sejak1.22. Jika Go tidak tersedia, tetap siapkan konten tetapi nyatakan verifikasi runtime terblokir oleh toolchain; jangan menginstal Go tanpa permintaan.
- Bila pengguna telah membuat jawaban atau materi sebelum eksekusi, pertahankan file tersebut. Integrasikan hanya file yang masih kosong/belum ada; bila path spesifik bentrok dengan konten pengguna, jangan overwrite atau pindahkan diam-diam: hentikan penulisan pada path bentrok dan minta pilihan penempatan setelah menyelesaikan bagian lain yang tidak bentrok.

