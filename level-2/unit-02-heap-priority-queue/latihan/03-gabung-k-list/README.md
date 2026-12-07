# 03 — Gabung k list

**Tingkat: Sulit.**

Gabungkan beberapa list bilangan yang masing-masing sudah terurut. Gunakan priority queue untuk memilih elemen berikutnya, bukan mengumpulkan seluruh elemen lalu mengurutkannya.

```go
func MergeKSorted(lists [][]int) []int
```

## Kontrak

- Tiap list sudah terurut menaik (boleh ada nilai yang sama). Gabungkan seluruh elemennya ke satu slice terurut menaik, dengan semua duplikat dipertahankan.
- Input `nil`, slice luar kosong, atau semua list kosong menghasilkan slice kosong; `nil` dan `[]int{}` dianggap setara sebagai hasil kosong.
- Ada paling banyak 10.000 list, dengan paling banyak 10.000 elemen per list dan nilai dari −1.000 sampai 1.000. List kosong boleh berada di posisi mana pun. Jangan ubah slice luar maupun isinya.
- Priority queue menyimpan kandidat berupa nilai, indeks list, dan indeks elemen. Saat beberapa kandidat bernilai sama, kamu boleh mengambil salah satunya lebih dulu: yang dikembalikan hanya nilai.

## Contoh

| `lists` | Hasil |
| --- | --- |
| `[[1,4],[1,3],[2,6]]` | `[1,1,2,3,4,6]` |
| `[[1,4],[],[2,6]]` | `[1,2,4,6]` |
| `[[-5,-4,2],[-4,-4,0,3],[-1]]` | `[-5,-4,-4,-4,-1,0,2,3]` |
| `nil`, `[]`, atau `[[],[],[]]` | `[]` |
| `[[-2,0,0,7]]` | `[-2,0,0,7]` |

Demo memakai baris pertama dan mencetak `[1 1 2 3 4 6]` setelah jawaban benar.

## Sasaran dan petunjuk

Target: `O(k + N log(k+1))` waktu dan `O(k)` ruang tambahan di luar hasil `O(N)`, dengan `k = len(lists)` dan `N` jumlah seluruh elemen. Suku `k` menghitung pemindaian awal, termasuk list kosong.

1. Lanjutkan [jejak kandidat list](../../README.md#heap-batas-dan-kandidat-list). Kandidat mana yang tersedia sebelum pengambilan pertama? Mengapa elemen di belakang kandidat itu belum perlu ikut antre?
2. Template memberi tipe `candidate` dan `candidateHeap`. Pakai [contoh `container/heap`](../../README.md#02--priority-queue) sebagai pola adapter untuk kandidat; urutkan menurut nilai, bukan indeks.
3. Setelah mengambil satu nilai, tentukan indeks yang maju dan kapan list itu tidak lagi menyumbang kandidat. Uji penalaranmu saat ukuran list berbeda atau ketika dua kandidat bernilai sama.

Ubah hanya `jawaban.go`, termasuk komentar kompleksitas waktu dan ruang. Tes memeriksa perilaku, bukan membuktikan Big O. Jalankan dari [root proyek](../../../../README.md):

```sh
go run ./level-2/unit-02-heap-priority-queue/latihan/03-gabung-k-list
go test ./level-2/unit-02-heap-priority-queue/latihan/03-gabung-k-list -v
```

Sebelum jawaban diisi, demo sengaja panic dan tes sengaja FAIL dengan `jawaban panic: belum dikerjakan`. Kembali ke [materi unit](../../README.md).
