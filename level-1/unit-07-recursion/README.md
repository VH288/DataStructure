# Unit 07 — Recursion

## Tujuan belajar

- Tentukan kondisi berhenti dan pastikan tiap panggilan bergerak mendekatinya.
- Telusuri panggilan dan pengembalian nilai, lalu hitung kedalaman stack.
- Bedakan rekursi satu cabang dari pencarian bercabang yang memotong pilihan tidak valid.

## Prasyarat

- [Unit 01 — Big O](../unit-01-big-o/README.md): bedakan pertumbuhan waktu, ruang tambahan, dan ruang output.
- [Unit 02 — Array & Dynamic Array](../unit-02-array-dynamic-array/README.md): pahami indeks, panjang slice, dan backing array.
- [Unit 05 — Stack & Queue](../unit-05-stack-queue/README.md): pahami urutan LIFO; call stack bekerja dengan urutan yang sama.

## Teori

### Base case dan recursive case

**Rekursi** terjadi ketika fungsi memanggil dirinya sendiri untuk menyelesaikan bagian masalah yang lebih kecil. **Base case** memberi hasil langsung tanpa panggilan baru. **Recursive case** memanggil fungsi yang sama dengan keadaan yang lebih dekat ke base case, lalu memakai hasilnya. Dalam Go, panggil fungsi itu dengan namanya seperti fungsi biasa. `return` hanya mengakhiri panggilan yang sedang berjalan, bukan semua panggilan fungsi tersebut.

Mulai dari dua pertanyaan: kapan jawabannya sudah diketahui, dan apa yang pasti berkurang di tiap langkah? Pada faktorial, `0! = 1` dan `1! = 1`. Untuk `n > 1`, sisakan masalah `n-1` lalu kalikan hasilnya dengan `n`. Jika langkah tidak mendekati base case, program bisa terus memanggil fungsi sampai kehabisan stack.

### Call stack dan kedalaman

Setiap panggilan aktif memiliki **frame** yang menyimpan keadaan panggilan, misalnya argumen lokal dan titik untuk melanjutkan eksekusi. Pemanggil menunggu; fungsi yang dipanggil selesai lebih dulu (LIFO). **Kedalaman** adalah jumlah frame aktif pada saat yang sama, bukan jumlah panggilan dari awal hingga akhir. Jangan menganggap Go akan menghilangkan frame dari panggilan rekursif, bahkan jika panggilan itu berada di akhir fungsi.

Rekursi cocok jika masalah mudah dinyatakan sebagai submasalah. Untuk rantai satu cabang seperti menjumlahkan slice, loop juga bisa memproses elemen satu kali sambil menyimpan indeks dan total saja. Loop dan rekursi bisa sama-sama `O(n)` waktu, tetapi loop memakai `O(1)` ruang tambahan sementara rantai rekursifnya memakai `O(n)` stack.

### Cabang, pruning, dan pilihan

Satu panggilan boleh mencoba beberapa pilihan secara berurutan. Bayangkan setiap keadaan sebagai simpul dan pilihan sebagai cabang. Jumlah simpul yang dikunjungi bisa jauh lebih besar daripada kedalaman stack: setelah satu anak selesai, frame anaknya tidak lagi aktif saat saudara berikutnya dicoba.

**Pruning** berarti tidak meneruskan cabang yang mustahil menghasilkan jawaban valid. Potong hanya jika menambah pilihan selanjutnya tidak bisa memperbaiki keadaan itu. Jika cabang berbagi buffer kerja, lakukan **pilih**, **jelajahi**, lalu **batalkan pilihan** sebelum mencoba cabang lain. Ini pengantar; Backtracking dibahas lebih dalam di Level 3.

## Penelusuran manual

### Turun dan kembali dari faktorial

```text
panggil:  4! → 3! → 2! → 1!
kembali:  1  → 2  → 6  → 24
```

Saat `1!` aktif, ada empat frame. Frame untuk `2!` masih harus mengalikan hasil dengan `2`. Setelah menerima `2`, frame `3!` menghasilkan `6`; frame `4!` lalu menghasilkan `24`.

### Mengecilkan sisa pekerjaan

Pada slice `[2, 3, 4]`, indeks `0 → 1 → 2 → 3` membuat panjang bagian yang belum diproses turun dari tiga menjadi nol. Saat indeks sama dengan `len(nums)`, tidak ada elemen lagi untuk dibaca. Untuk bilangan desimal `1203`, pembagian bilangan bulat `1203 / 10` memberi `120` (digit terakhir dibuang), sedangkan `1203 % 10` memberi `3` (digit terakhir). Nol di ujung tetap digit, meski tidak menambah jumlah.

## Kompleksitas

Big O mengukur pertumbuhan, bukan detik. Untuk rekursi, hitung pekerjaan total seluruh panggilan dan ukur stack dari kedalaman maksimum. Ruang tambahan berikut tidak menghitung hasil yang dikembalikan.

| Pola | Waktu | Ruang tambahan |
| --- | --- | --- |
| Faktorial dengan satu panggilan per penurunan `n` | `O(n)` | `O(n)` stack |
| Jumlah slice sepanjang `n` dengan indeks rekursif | `O(n)` | `O(n)` stack |
| Jumlah slice dengan loop | `O(n)` | `O(1)` |
| Jumlah digit dengan satu panggilan per digit (`d` digit) | `O(d)` | `O(d)` stack |
| Kombinasi `n` pasang kurung dengan pruning awalan tak valid | `O(Cn · n)` | `O(n)` stack dan buffer kerja; output `O(Cn · n)` |

`Cn` adalah jumlah kombinasi valid (bilangan Catalan ke-`n`), bukan nilai yang perlu dihitung program. Untuk kurung, setiap awalan valid bisa dilengkapi: tambahkan pembuka yang belum dipakai, lalu tutup semuanya. Karena setiap awalan yang dikunjungi berada pada setidaknya satu jalur keluaran dengan panjang `2*n`, jumlah kunjungannya paling banyak sebanding dengan total panjang jalur keluaran. Menyimpan setiap string juga memerlukan `O(n)` waktu per hasil. Batas pertumbuhan ini untuk `n ≥ 1`; `n = 0` menghasilkan satu string kosong dengan biaya konstan.

## Contoh

Jalankan perintah berikut dari [root proyek](../../README.md). Ketiga program mandiri.

### 01 — Faktorial trace

[`main.go`](contoh/01-faktorial-trace/main.go) mencetak pesan saat memasuki fungsi dan sebelum tiap `return`. Baris `panggil` muncul saat frame ditumpuk; baris `kembali` menunjukkan hasil dari frame yang selesai. Fungsi dipanggil dengan `4` agar jejaknya mudah diikuti.

```sh
go run ./level-1/unit-07-recursion/contoh/01-faktorial-trace
```

```text
panggil: 4
panggil: 3
panggil: 2
panggil: 1
kembali dari 1: 1
kembali dari 2: 2
kembali dari 3: 6
kembali dari 4: 24
faktorial: 24
```

### 02 — Jumlah rekursif

[`main.go`](contoh/02-jumlah-rekursif/main.go) menjumlahkan `[2, 3, 4]`. Setiap panggilan memakai slice yang sama dan menerima indeks baru, tanpa menyalin elemen. Base case diperiksa sebelum membaca `nums[i]`. Saat stack menyusut, hasil suffix bertambah dari `0` menjadi `4`, `7`, lalu `9`.

```sh
go run ./level-1/unit-07-recursion/contoh/02-jumlah-rekursif
```

```text
9
```

### 03 — Cabang dan pruning

[`main.go`](contoh/03-cabang-dan-pruning/main.go) menjelajahi string biner panjang tiga tanpa substring `11`, mencoba `0` sebelum `1`. Saat awalan `01`, pilihan `1` yang akan membuat `011` dipotong. Saat awalan `1`, pilihan `1` juga dipotong sebelum awalan `11` berkembang menjadi cabang yang lebih panjang. Base case adalah buffer sepanjang tiga.

Program memakai `[]byte` karena `0` dan `1` masing-masing satu byte. Fungsi lokal `visit` memakai `path` dari fungsi yang melingkupinya. `append` memilih satu digit; sesudah anak kembali, `path[:len(path)-1]` mengembalikan panjang buffer ke keadaan sebelumnya. Pada base case, `string(path)` menyimpan isi saat itu sebagai string agar pilihan berikutnya tidak mengubah hasil terdahulu.

```sh
go run ./level-1/unit-07-recursion/contoh/03-cabang-dan-pruning
```

```text
[000 001 010 100 101]
```

Pada latihan Kombinasi Kurung, awalan harus selalu menjaga `0 ≤ tutup ≤ buka ≤ n`: jumlah penutup tidak boleh melebihi pembuka, dan jumlah pembuka dibatasi jumlah pasangan. Awalan yang sudah punya penutup tanpa pasangan tidak bisa diperbaiki dari kanan. Saat panjang mencapai `2*n` dengan invariant tersebut, kedua jumlah pasti sama dengan `n`. Contoh biner hanya menunjukkan pola cabang, pruning, dan pemulihan buffer; aturan pilihan kurung berbeda.

## Kesalahan umum

- Tidak menulis base case, atau memakai argumen yang tidak bergerak ke arahnya.
- Membaca elemen sebelum memeriksa apakah indeks sudah mencapai panjang slice.
- Membuang nilai `return` dari panggilan anak saat masih perlu menggabungkan hasilnya.
- Menyamakan jumlah seluruh panggilan dengan jumlah frame aktif.
- Lupa mengembalikan panjang buffer setelah satu cabang, atau menyimpan buffer yang masih akan diubah sebagai hasil.

## Latihan

Urutan belajar: `01`, `02`, `03`.

| Latihan | Tingkat | Bekal |
| --- | --- | --- |
| [01 — Faktorial](latihan/01-faktorial/README.md) | Mudah | Base case dan hasil yang naik kembali pada [jejak faktorial](#turun-dan-kembali-dari-faktorial). |
| [02 — Jumlah digit](latihan/02-jumlah-digit/README.md) | Menengah | Pelepasan digit dengan pembagian dan sisa bagi pada [jejak sisa pekerjaan](#mengecilkan-sisa-pekerjaan). |
| [03 — Kombinasi kurung](latihan/03-kombinasi-kurung/README.md) | **Sulit** | Pruning awalan dan pemulihan buffer pada [contoh cabang dan pruning](#03--cabang-dan-pruning). |
