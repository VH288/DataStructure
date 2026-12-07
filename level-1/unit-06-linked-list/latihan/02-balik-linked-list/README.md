# 02 — Balik linked list

**Tingkat: Menengah.**

Balik urutan sebuah rantai dengan menyambungkan kembali node yang sudah ada. Ini berbeda dari mencetak nilai dalam urutan terbalik: link pada rantai asli harus berubah.

```go
func Reverse(head *Node) *Node
```

## Kontrak

- Input adalah list asiklik. Panjang maksimal 10.000 node dan setiap nilai dari −1.000 sampai 1.000. Tipe `Node` sudah tersedia di template.
- Ubah link di tempat dan kembalikan head baru. Gunakan node yang sama, tanpa menukar nilai antarnode atau menggantinya dengan node baru.
- Head lama menjadi ekor dengan `Next == nil`. Untuk input nil, kembalikan nil. Untuk satu node, kembalikan node itu.

## Contoh

| Input | Hasil |
| --- | --- |
| `1 → 2 → 3 → nil` | `3 → 2 → 1 → nil` |
| `nil` | `nil` |
| `7 → nil` | Node `7` yang sama, tetap menuju nil. |
| `4a → 4b → nil` | `4b → 4a → nil`; huruf membedakan node bernilai sama. |

Demo memakai baris pertama dan mencetak `[3 2 1]` setelah jawaban benar.

## Sasaran dan petunjuk

Target: `O(n)` waktu dan `O(1)` ruang tambahan.

1. Ikuti [jejak menyimpan link sebelum reverse](../../README.md#simpan-link-sebelum-reverse) untuk iterasi pertama.
2. Gambar bagian yang sudah dibalik dan bagian yang belum diproses. Pointer mana yang perlu tetap bisa menjangkau masing-masing bagian?
3. Periksa hasil untuk dua node bernilai sama. Apakah urutan identitas node benar-benar terbalik?

Ubah hanya `jawaban.go`, termasuk komentar kompleksitas waktu dan ruang. Tes memeriksa perilaku, bukan membuktikan Big O. Jalankan dari [root proyek](../../../../README.md):

```sh
go run ./level-1/unit-06-linked-list/latihan/02-balik-linked-list
go test ./level-1/unit-06-linked-list/latihan/02-balik-linked-list -v
```

Sebelum jawaban diisi, demo sengaja panic dan tes sengaja FAIL dengan `jawaban panic: belum dikerjakan`. Kembali ke [materi unit](../../README.md).
