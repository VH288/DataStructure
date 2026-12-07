# Unit 03 — String

## Tujuan belajar

- Bedakan byte, rune, dan karakter yang terlihat di layar.
- Pilih cara membaca, membalik, atau membangun string tanpa merusak teks UTF-8.
- Telusuri ekspansi dari pusat untuk mengenali palindrom ganjil dan genap.

## Prasyarat

- [Unit 01 — Big O](../unit-01-big-o/README.md): bedakan waktu, ruang kerja, dan ruang keluaran.
- [Unit 02 — Array & Dynamic Array](../unit-02-array-dynamic-array/README.md): pahami indeks dan slice.

## Teori

### String, byte, dan rune

String Go adalah deretan byte yang tidak bisa diubah (*immutable*). `s = "baru"` mengganti nilai variabel `s`, tetapi `s[0] = 'G'` tidak bisa dikompilasi. Teks pada unit ini adalah UTF-8 valid: satu *code point* Unicode disimpan dalam satu sampai empat byte. Go menyebut nilai code point sebagai `rune` (alias `int32`); `byte` adalah alias `uint8`.

`len(s)` menghitung byte, dan `s[i]` mengakses satu byte, bukan satu rune. `for i, r := range s` mendekode rune berurutan: `i` adalah **offset byte** tempat `r` mulai. Jika hanya perlu jumlah rune, `utf8.RuneCountInString` dari pustaka standar `unicode/utf8` menghitungnya tanpa membuat slice.

Satu rune belum tentu satu karakter visual (*grapheme*). `"é"` bisa berupa satu rune `U+00E9`, sedangkan `"e\u0301"` berupa dua rune yang bisa tampak sama. Latihan membandingkan rune apa adanya: peka huruf besar/kecil dan tanpa normalisasi Unicode. Membalik rune tidak menjamin aksen gabungan tetap menempel pada huruf semula.

### Slice rune dan strings.Builder

`rs := []rune(s)` mendekode string menjadi slice yang dapat diubah dan diakses menurut **indeks rune**. `string(rs)` mengodekan slice itu kembali ke UTF-8. Jika perlu mengambil rentang rune, `rs[awal:akhir]` mencakup `awal` tetapi tidak `akhir`. Jangan memakai batas itu langsung pada `s`, karena indeks string dihitung dalam byte.

Untuk merakit banyak potongan teks, `strings.Builder` menyediakan buffer yang bisa bertumbuh. `WriteString` menambahkan string, `WriteRune` menambahkan satu rune dalam UTF-8, dan `String` mengambil hasil. Nilai awal `var b strings.Builder` langsung bisa digunakan. Penggabungan `s += bagian` dalam loop dapat menyalin ulang awalan yang terus membesar; builder menghindari penyalinan seluruh awalan pada setiap tambahan. Untuk sedikit potongan tetap, `+` tetap mudah dibaca.

## Penelusuran manual

Pada `"Go😊"`, tiga rune menempati enam byte:

```text
Indeks byte:  0   1   2   3   4   5
Byte (hex):  47  6f  f0  9f  98  8a
Rune:         G   o  [     😊     ]
Indeks rune:  0   1        2
```

`range` membaca `G` di offset 0, `o` di 1, dan `😊` di 2. Ia tidak berhenti di 3, 4, atau 5 karena ketiganya meneruskan rune emoji. Setelah dikonversi, `rs[2]` adalah `😊`; pada string asli, `s[2]` hanya byte `0xf0`.

## Kompleksitas operasi

`b` adalah jumlah byte masukan dan `r` jumlah runenya. Untuk UTF-8 valid, `r ≤ b ≤ 4r`. Big O mengukur pertumbuhan biaya, bukan detik.

| Operasi | Waktu | Ruang |
| --- | --- | --- |
| `len(s)` atau akses `s[i]` yang valid | `O(1)` | `O(1)` |
| Telusuri semua rune dengan `range` | `O(b)` | `O(1)` ruang kerja |
| `[]rune(s)` atau `string(rs)` | `O(r)` | `O(r)` untuk hasil |
| Bangun string dari `p` potongan, total `B` byte, dengan builder | `O(p+B)` total dengan pertumbuhan buffer teramortisasi | `O(B)` untuk buffer hasil |
| Ekspansi dari satu pusat | `O(r)` worst-case | `O(1)` ruang kerja setelah konversi rune |

## Contoh

Jalankan perintah berikut dari [root proyek](../../README.md).

### 01 — Byte dan rune

[`main.go`](contoh/01-byte-dan-rune/main.go) memakai `len` untuk byte dan `utf8.RuneCountInString` untuk rune. `range` menunjukkan offset setiap rune, bukan nomor urutnya.

```sh
go run ./level-1/unit-03-string/contoh/01-byte-dan-rune
```

```text
byte: 6
rune: 3
0: G
1: o
2: 😊
```

### 02 — Membangun string

[`main.go`](contoh/02-membangun-string/main.go) menulis tiga potongan ke satu builder, lalu mencetak hasilnya. `WriteString` menambahkan spasi dan tanda baca persis seperti yang ada dalam potongan.

```sh
go run ./level-1/unit-03-string/contoh/02-membangun-string
```

```text
Halo, Go!
```

### 03 — Ekspansi pusat

[`main.go`](contoh/03-ekspansi-pusat/main.go) memperlihatkan satu pusat tetap per string. Palindrom adalah teks yang terbaca sama dari kedua arah. Untuk panjang ganjil, pusatnya satu rune; untuk panjang genap, pusatnya di antara dua rune yang bersebelahan.

| String | Indeks rune kiri/kanan | Yang terjadi |
| --- | --- | --- |
| `a😊a` | `1/1`, lalu `0/2` | Kedua pasangan cocok. Langkah berikutnya, `-1/3`, melewati batas. |
| `b😊😊c` | `1/2`, lalu `0/3` | Pasangan emoji cocok, tetapi `b` dan `c` berbeda. |

Periksa batas sebelum membaca kedua indeks. Saat berhenti, kedua indeks menunjuk ke luar rentang yang cocok. Jika membandingkan kandidat dari pusat berbeda, ukur panjangnya dalam rune; jika panjang sama, pilih indeks awal terkecil. Contoh ini tidak mencari kandidat dari semua pusat.

```sh
go run ./level-1/unit-03-string/contoh/03-ekspansi-pusat
```

```text
ganjil: a😊a
genap: 😊😊
```

## Kesalahan umum

- Menganggap `len(s)` adalah jumlah karakter, atau memakai offset dari `range s` untuk mengakses `[]rune(s)`.
- Membalik byte atau memotong string di tengah urutan UTF-8, sehingga hasilnya bukan teks UTF-8 valid.
- Membandingkan rune dengan mengabaikan kapitalisasi atau menganggap dua bentuk Unicode yang tampak sama pasti setara.
- Hanya mencoba pusat ganjil, atau menimpa kandidat paling awal dengan kandidat sepanjang sama yang mulai lebih akhir.

## Latihan

Urutan belajar: `01`, `02`, `03`.

| Latihan | Tingkat | Bekal |
| --- | --- | --- |
| [01 — Hitung rune](latihan/01-hitung-rune/README.md) | Mudah | Byte vs rune dan [contoh pembacaan UTF-8](#01--byte-dan-rune). |
| [02 — Balik string](latihan/02-balik-string/README.md) | Menengah | Indeks rune dan [konversi slice rune](#slice-rune-dan-stringsbuilder). |
| [03 — Palindrom terpanjang](latihan/03-palindrom-terpanjang/README.md) | **Sulit** | Pusat ganjil/genap, batas, dan seri pada [contoh ekspansi pusat](#03--ekspansi-pusat). |
