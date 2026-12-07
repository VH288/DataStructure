# 03 — Kombinasi kurung

**Tingkat: Sulit.**

Buat semua susunan seimbang dari `n` pasang kurung. Pasangan boleh bersarang seperti `(())` atau berdampingan seperti `()()`.

```go
func GenerateParentheses(n int) []string
```

## Kontrak

- `n` adalah bilangan bulat dari `0` sampai `8`, inklusif. Nilai di luar rentang bukan bagian soal.
- Setiap hasil berisi tepat `n` karakter `(` dan `n` karakter `)`. Pada setiap awalan, jumlah penutup tidak boleh melebihi jumlah pembuka.
- Kembalikan semua susunan valid, tanpa duplikat, dalam urutan leksikografis (`(` sebelum `)`).
- Untuk `n = 0`, kembalikan satu susunan kosong, `[]string{""}`, bukan slice kosong. Gunakan rekursi bercabang dengan pruning.

## Contoh

| Input `n` | Hasil |
| --- | --- |
| `2` | `["(())", "()()"]` |
| `0` | `[""]` |
| `1` | `["()"]` |
| `3` | `["((()))", "(()())", "(())()", "()(())", "()()()"]` |

Demo memakai baris pertama dan `fmt.Println` mencetak `[(()) ()()]` setelah jawaban benar.

## Sasaran dan petunjuk

Target: `O(Cn · n)` waktu dan `O(n)` stack serta buffer kerja di luar output untuk `n ≥ 1`. `Cn` adalah jumlah hasil (bilangan Catalan ke-`n`), bukan angka yang perlu dihitung program. Menyimpan setiap hasil sepanjang `2*n` memerlukan total `O(Cn · n)` ruang output. Untuk `n = 0`, waktunya dan ruangnya konstan.

1. Ikuti [contoh cabang dan pruning](../../README.md#03--cabang-dan-pruning). Tentukan informasi yang perlu dibawa untuk menjaga invariant `0 ≤ tutup ≤ buka ≤ n` tanpa membaca ulang seluruh awalan.
2. Untuk tiap pilihan berikutnya, tanyakan apakah invariant masih benar. Coba `(` sebelum `)`, dan pertimbangkan kapan awalan sepanjang `2*n` harus disimpan.
3. Jika memakai buffer bersama, batalkan pilihan setelah cabang selesai. Pastikan hasil yang disimpan tidak berubah saat buffer dipakai untuk cabang berikutnya.

Ubah hanya `jawaban.go`, termasuk komentar kompleksitas waktu dan ruang. Tes memeriksa perilaku, bukan membuktikan Big O. Jalankan dari [root proyek](../../../../README.md):

```sh
go run ./level-1/unit-07-recursion/latihan/03-kombinasi-kurung
go test ./level-1/unit-07-recursion/latihan/03-kombinasi-kurung -v
```

Sebelum jawaban diisi, demo sengaja panic dan tes sengaja FAIL dengan `jawaban panic: belum dikerjakan`. Kembali ke [materi unit](../../README.md).
