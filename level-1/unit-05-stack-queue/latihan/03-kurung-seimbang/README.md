# 03 — Kurung seimbang

**Tingkat: Sulit.**

Periksa apakah semua kurung dalam sebuah teks berpasangan dan tersarang dengan benar. Kurung bisa muncul di antara huruf atau operator, seperti pada ekspresi `a+(b)`.

```go
func IsBalanced(s string) bool
```

## Kontrak

- Hanya `(`, `)`, `[`, `]`, `{`, dan `}` yang diperhitungkan. Abaikan rune lainnya, termasuk spasi dan emoji.
- Setiap penutup harus cocok dengan pembuka terbaru yang belum berpasangan. Penutup tanpa pembuka, tipe yang berbeda, atau pembuka yang tersisa menghasilkan `false`.
- String kosong dan teks tanpa kurung menghasilkan `true`. Panjang input paling banyak 1.000 rune.

## Contoh

| Input | Hasil | Alasan |
| --- | --- | --- |
| `"{[()]}"` | `true` | Semua pasangan menutup dari yang terdalam. |
| `"([)]"` | `false` | `)` muncul saat pembuka terakhir adalah `[`. |
| `"a+(b)"` | `true` | Semua rune selain kurung diabaikan. |
| `""` | `true` | Tidak ada kurung yang belum berpasangan. |

Demo memakai baris pertama dan mencetak `true` setelah jawaban benar.

## Sasaran dan petunjuk

Target: `O(n)` waktu dan `O(n)` ruang tambahan pada kasus terburuk, dengan `n` jumlah rune input. `range` memindai UTF-8; setiap rune memakai paling banyak empat byte.

1. Telusuri [kecocokan stack](../../README.md#kompaksi-queue-dan-kecocokan-stack). Mengapa menghitung jumlah kurung per jenis tidak cukup?
2. Pikirkan apa yang perlu disimpan saat bertemu pembuka, dan apa yang wajib diperiksa sebelum mengambil puncak saat bertemu penutup.
3. Setelah semua rune diproses, apa yang ditunjukkan oleh stack yang belum kosong?

Soal ini mandiri: gunakan slice sebagai stack lokal, tanpa mengimpor atau menyelesaikan soal `01`. Ubah hanya `jawaban.go`, termasuk komentar kompleksitas waktu dan ruang. Tes memeriksa perilaku, bukan membuktikan Big O. Jalankan dari [root proyek](../../../../README.md):

```sh
go run ./level-1/unit-05-stack-queue/latihan/03-kurung-seimbang
go test ./level-1/unit-05-stack-queue/latihan/03-kurung-seimbang -v
```

Sebelum jawaban diisi, demo sengaja panic dan tes sengaja FAIL dengan `jawaban panic: belum dikerjakan`. Kembali ke [materi unit](../../README.md).
