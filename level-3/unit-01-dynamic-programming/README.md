# Level 3 · Unit 01 — Dynamic Programming

[Kembali ke peta belajar](../../README.md)

## Tujuan belajar

Merumuskan apa yang disimpan dalam satu *state*, menjelaskan mengapa transisinya benar, lalu memilih cara menghitung jawaban tanpa mengulang pekerjaan. Pada akhir unit, kamu bisa menentukan baris atau nilai mana yang masih perlu disimpan.

## Prasyarat

- [Recursion](../../level-1/unit-07-recursion/README.md): mengikuti panggilan sampai kasus dasar dan kembali ke pemanggil.
- [Hash Map & Hash Set](../../level-1/unit-04-hash-map-hash-set/README.md): memeriksa apakah hasil sudah ada dalam `map`.
- [String](../../level-1/unit-03-string/README.md): membedakan indeks byte dari urutan rune.

## Dari pertanyaan ke state

Dalam merge sort, dua bagian yang diurutkan menempati rentang berbeda. Pada Fibonacci, menghitung `F(5)` memerlukan `F(4)` dan `F(3)`, padahal `F(4)` juga memerlukan `F(3)`. Ini *overlapping subproblems*: pertanyaan yang sama muncul lewat lebih dari satu jalur. Dynamic programming (DP) memakai kembali jawabannya. Syaratnya: dua riwayat yang diwakili state yang sama harus memiliki jawaban submasalah yang sama.

Sebelum menulis loop atau fungsi rekursif, jawab lima pertanyaan:

1. **State:** apa arti satu entri? Contohnya, «jumlah koin minimum untuk membentuk nilai `x` tepat», bukan sekadar «koin».
2. **Kasus dasar:** pertanyaan mana yang sudah bisa dijawab tanpa transisi? Bedakan jawaban nol dari tidak ada jawaban.
3. **Transisi:** lihat langkah terakhir. Pilihan apa saja yang mungkin, dan bagaimana tiap pilihan memakai jawaban yang lebih kecil? Untuk mencari minimum, bandingkan semua pilihan yang sah; mengambil pilihan yang tampak terbaik sekarang (*greedy*) belum tentu benar.
4. **Urutan:** ketika sebuah entri dihitung, semua entri yang dibacanya harus sudah diketahui.
5. **Hasil dan ruang:** entri mana menjawab pertanyaan semula? Kapan sebuah nilai terakhir kali dibaca? Hapus hanya nilai yang tidak akan diperlukan lagi.

### Memoization, tabulation, dan rolling state

*Memoization* berjalan dari pertanyaan akhir ke kasus dasar (*top-down*). Rekursi menentukan state yang diperlukan; cache menyimpan hasilnya. Di Go, `nilai, ada := memo[n]` membedakan entri yang berisi nol dari entri yang tidak ada. Cache dibagi oleh seluruh panggilan dalam satu perhitungan.

*Tabulation* berangkat dari kasus dasar (*bottom-up*) dan mengisi tabel dalam urutan dependensi. Jika jawaban berikutnya hanya membaca dua nilai terakhir, tabel bisa diganti dua variabel (*rolling state*). Ini menghemat ruang, bukan jumlah transisi. Nilai baru harus dihitung sebelum nilai lama yang dibutuhkannya ditimpa.

## Penelusuran manual

### State amount dan LCS prefix

**Koin.** Dengan nominal `[2]`, setiap langkah terakhir harus menambah 2 pada suatu jumlah yang sudah bisa dibentuk. Isi state menurut jumlah menaik karena setiap nominal positif.

| Jumlah | Hasil | Alasan |
| --- | --- | --- |
| 0 | 0 | Tidak perlu koin. |
| 1 | Tak terjangkau | Koin terkecil sudah terlalu besar. |
| 2 | 1 | Tambahkan 2 pada jumlah 0. |
| 3 | Tak terjangkau | Pendahulunya, 1, tidak bisa dibentuk. |
| 4 | 2 | Tambahkan 2 pada jumlah 2; nominal boleh dipakai lagi. |

Dengan lebih dari satu nominal, bandingkan kandidat dari **semua pendahulu yang terjangkau**. Misalnya, untuk `[1,3,4]` dan jumlah 6, memilih 4 lebih dulu memerlukan dua koin 1 lagi; dua koin 3 justru lebih sedikit.

**LCS** (*longest common subsequence*). Subsequence boleh melewati rune, tetapi tidak boleh menukar urutannya; substring harus bersebelahan. State `(i,j)` adalah panjang subsequence bersama terpanjang untuk `i` rune pertama dari `a` dan `j` rune pertama dari `b`. Perhatikan prefix `"ab"` dan `"ac"`:

| Prefix a ＼ Prefix b | kosong | a | ac |
| --- | --- | --- | --- |
| kosong | 0 | 0 | 0 |
| a | 0 | 1 | 1 |
| ab | 0 | 1 | 1 |

Baris dan kolom kosong bernilai 0. Pada sel `a/a`, rune terakhir cocok: perpanjang hasil diagonal dengan satu rune. Pada `ab/ac`, `b` dan `c` berbeda, jadi setidaknya salah satu rune terakhir tidak dipakai. Ambil maksimum dari atas (`a/ac`) dan kiri (`ab/a`), bukan jumlah keduanya. Jawaban di kanan bawah adalah 1.

Isi dari atas ke bawah, tiap baris dari kiri ke kanan. Diagonal dan atas berada pada baris sebelumnya; kiri berada pada baris aktif. Setelah baris aktif lengkap, tukar peran kedua baris; kolom prefix kosong harus tetap nol. Jadikan string yang lebih pendek sebagai sumbu kolom untuk memperkecil kedua baris. Di Go, `[]rune(s)` menyediakan indeks rune tetapi juga membuat salinan; satu rune belum tentu satu karakter visual.

## Kompleksitas

Hitung banyaknya state berbeda dikali biaya mengevaluasi satu state. Big O menyatakan pertumbuhan, bukan waktu dalam detik. Untuk koin, `A` adalah jumlah tujuan dan `k` banyaknya nominal; untuk LCS, `m` dan `n` adalah panjang dalam rune.

| Perhitungan | Waktu | Ruang tambahan |
| --- | --- | --- |
| Fibonacci dengan memoization | O(n) rata-rata, dengan akses map rata-rata O(1) | O(n) cache dan stack |
| Fibonacci dengan rolling state | O(n) | O(1) |
| Tangga dengan tabel biaya tiba | O(n) | O(n) |
| Minimum koin dengan tabulasi | O(A·k) untuk A,k positif | O(A) tabel |
| LCS dengan dua baris | O(mn) untuk tabel, ditambah O(m+n) membaca string | O(min(m,n)) state DP, terpisah dari O(m+n) untuk konversi rune |

## Contoh yang bisa dijalankan

Jalankan dari root proyek. Kedua program memakai `package main`; Go menjalankan fungsi `main`, dan `fmt.Println` mencetak hasilnya.

### 01 — Memoization

[Program Fibonacci](contoh/01-memoization/main.go) memakai `make(map[int]int64)` untuk menyimpan hasil berdasarkan indeks. Pada pohon panggilan `F(5)`, cabang `F(4)` sudah menyimpan `F(3)`; saat cabang kedua meminta `F(3)`, fungsi membacanya tanpa menghitung `F(2)` dan `F(1)` lagi. Kasus dasar `F(0)=0` dan `F(1)=1` langsung kembali. Pada indeks 10, hasilnya `34 + 21`.

```sh
go run ./level-3/unit-01-dynamic-programming/contoh/01-memoization
```

```text
55
```

### 02 — Tabulation

[Program biaya tangga](contoh/02-tabulation/main.go) memakai biaya `[10,15,20]`. Boleh mulai di indeks 0 atau 1 dan melangkah satu atau dua posisi. Bayar saat **meninggalkan** anak tangga. Karena itu biaya *tiba* di kedua posisi awal adalah 0. `make([]int, len(biaya)+1)` membuat tabel berisi nol, termasuk satu posisi untuk puncak di luar tangga.

Untuk tiba di indeks 2, pilih `min(0+15, 0+10) = 10`. Untuk tiba di puncak (indeks 3), pilih `min(10+20, 0+15) = 15`. Fungsi bawaan `min` memilih biaya yang lebih kecil. Hasilnya bukan biaya tiba di anak tangga terakhir: rute termurah justru melompat dari indeks 1 langsung ke puncak.

```sh
go run ./level-3/unit-01-dynamic-programming/contoh/02-tabulation
```

```text
15
```

## Kesalahan umum

- Membuat cache baru di tiap pemanggilan: dua cabang kembali menghitung state yang sama.
- Menganggap nilai awal nol berarti suatu jumlah dapat dibentuk tanpa koin. Hanya jumlah nol yang punya arti itu.
- Memakai `len(s)` sebagai jumlah rune atau membaca diagonal LCS dari baris yang sudah ditimpa. Keduanya mengubah arti state.

## Latihan

Urutan belajar: **01, 02, 03**. Isi hanya `jawaban.go` pada latihan pilihanmu. Sebelum diisi, tes sengaja FAIL dan demo latihan sengaja panic.

1. [Fibonacci — Mudah](latihan/01-fibonacci/README.md): ganti cache dengan dua nilai terakhir; lihat [rolling state](#memoization-tabulation-dan-rolling-state).
2. [Coin Change — Menengah](latihan/02-coin-change/README.md): bedakan nol dari jumlah yang tidak terjangkau pada [jejak koin](#state-amount-dan-lcs-prefix).
3. [Longest Common Subsequence — **Sulit**](latihan/03-longest-common-subsequence/README.md): pilih dependensi diagonal, atas, atau kiri dari [tabel prefix LCS](#state-amount-dan-lcs-prefix).
