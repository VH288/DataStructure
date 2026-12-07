# 03 — Palindrom terpanjang

**Sulit** · [Kembali ke Unit String](../../README.md#latihan)

Cari bagian teks terpanjang yang terbaca sama dari kiri dan kanan. Jika ada beberapa jawaban sepanjang sama, tampilkan yang muncul paling awal.

## Kontrak

```go
func LongestPalindrome(s string) string
```

- `s` adalah string UTF-8 valid berisi paling banyak 200 rune.
- Kembalikan substring palindrom **kontigu**: semua rune dari awal hingga akhir kandidat harus bersebelahan di `s`. Panjang diukur dalam rune.
- Jika panjang maksimum seri, pilih kandidat dengan indeks awal terkecil. Bandingkan rune persis, peka kapitalisasi dan tanpa normalisasi.
- Untuk string kosong, kembalikan `""`.

| `s` | Hasil |
| --- | --- |
| `"babad"` | `"bab"` |
| `"cbbd"` | `"bb"` |
| `"😊a😊"` | `"😊a😊"` |
| `""` | `""` |
| `"Aa"` | `"A"` |
| `"ab😊"` | `"a"` |

## Sasaran dan petunjuk

Target: waktu worst-case `O(r²)` dan ruang `O(r)` untuk representasi `r` rune. Hindari membangun string baru untuk setiap kandidat.

1. Lihat [contoh ekspansi pusat](../../README.md#03--ekspansi-pusat). Pada input `"abba"`, pusat seperti apa yang harus diperiksa?
2. Setelah ekspansi berhenti, tentukan batas kandidat dari posisi kedua indeks. Apakah indeks yang membuat ekspansi berhenti masih termasuk kandidat?
3. Bandingkan kandidat dengan yang terbaik sejauh ini. Informasi apa yang cukup disimpan agar aturan seri tetap benar dan teks hasil baru dibentuk di akhir?

## Mengerjakan dan memeriksa

Ubah hanya `jawaban.go` dan jelaskan biaya waktu dan ruang di komentar template. Dari [root proyek](../../../../README.md):

```sh
go run ./level-1/unit-03-string/latihan/03-palindrom-terpanjang
go test ./level-1/unit-03-string/latihan/03-palindrom-terpanjang -v
```

Demo memakai `"babad"` dan mencetak `bab` setelah dikerjakan. Sebelumnya, demo sengaja panic dan tes sengaja FAIL dengan `jawaban panic: belum dikerjakan`. Tes tidak mengukur kompleksitas.
