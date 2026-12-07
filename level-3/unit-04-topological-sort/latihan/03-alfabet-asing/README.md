# Latihan 03 — Alfabet asing

Tingkat: **Sulit**

[Kembali ke materi Topological Sort](../../README.md) · [Peta belajar](../../../../README.md)

## Soal

Kamu menerima daftar kata dalam urutan kamus dari suatu alfabet yang belum dikenal. Tentukan urutan semua huruf yang bisa menjelaskan daftar tersebut, atau laporkan bahwa aturannya bertentangan.

```go
func AlienOrder(words []string) (string, bool)
```

- Daftar berisi paling banyak 10.000 kata, masing-masing paling banyak 1.000 rune. Bandingkan rune, bukan byte; huruf besar dan kecil berbeda, tanpa normalisasi Unicode. Kata boleh kosong atau berulang. Jangan ubah `words`.
- Untuk setiap pasangan kata **bersebelahan**, hanya beda rune pertama yang memberi edge dari rune kata pertama ke rune kata kedua. Jika tidak ada beda pada bagian yang sama panjang, kata yang lebih pendek harus datang lebih dahulu; dua kata identik sah. Hitung constraint duplikat sekali.
- Kembalikan string yang memuat setiap rune yang muncul **tepat sekali** dan `true`. Jika beberapa rune siap, pilih yang kode poin Unicode-nya terkecil pada tiap langkah. Rune tanpa edge tetap masuk hasil.
- Jika ada siklus atau kata yang lebih panjang mendahului prefix-nya, kembalikan `("", false)`. Daftar kosong (termasuk nil) menghasilkan `("", true)`.

| `words` | Hasil |
| --- | --- |
| `["wrt","wrf","er","ett","rftt"]` | `("wertf", true)` |
| `["abc","ab"]` | `("", false)` |
| `["ab","abc"]` | `("abc", true)` |
| `["z","x","z"]` | `("", false)` |
| `[]` | `("", true)` |
| `["ab","ab"]` | `("ab", true)` |
| `["😊a","😊b"]` | `("ab😊", true)` |
| `["za","zb","ca","cb"]` | `("abzc", true)` |

**Target kompleksitas:** `O(W + T + (U+E)·log(U+1))` waktu dan `O(T+U+E)` ruang, dengan `W` jumlah kata, `T` total rune, `U` jumlah rune unik, dan `E` jumlah constraint unik. Jika semua kata tidak kosong, `W` sudah tercakup oleh `T`. Menyimpan hanya representasi rune dari pasangan yang sedang dibandingkan menghindari alokasi per kata dalam satu tabel besar.

## Petunjuk

1. Ikuti [jejak beda pertama dan prefix](../../README.md#constraint-beda-pertama-dan-prefix). Pisahkan pengumpulan vertex dari penemuan edge: di mana rune yang tidak menghasilkan constraint akan dicatat?
2. Pada `za, zb, ca, cb`, constraint `a → b` muncul dua kali. Apa yang harus kamu cek sebelum mengubah indegree `b`?
3. Adaptasi aturan pemilihan dari [contoh Kahn](../../README.md#01--kahn). Bagaimana mengetahui bahwa masih ada rune tersisa jika heap kosong? Mengapa pemeriksaan itu belum cukup untuk menangani `abc, ab`?

## Mengerjakan dan menguji

Isi hanya [`jawaban.go`](jawaban.go): ganti `panic("belum dikerjakan")` dan jelaskan kompleksitas waktu dan ruang dalam komentar. Jalankan dari root proyek:

```sh
go run ./level-3/unit-04-topological-sort/latihan/03-alfabet-asing
go test ./level-3/unit-04-topological-sort/latihan/03-alfabet-asing -v
```

Setelah jawaban benar, demo mencetak `wertf true`. Sebelum diisi, demo sengaja panic dan tes sengaja FAIL dengan `jawaban panic: belum dikerjakan`. Tes memeriksa perilaku, bukan membuktikan kompleksitas.
