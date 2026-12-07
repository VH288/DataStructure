# Unit 01 — Tree & Binary Search Tree

## Tujuan belajar

- Kenali root, leaf, subtree, dan tinggi pada binary tree.
- Telusuri node dalam urutan preorder, inorder, dan postorder.
- Gunakan aturan Binary Search Tree (BST) untuk memilih cabang pencarian dan jelaskan kapan pilihan itu menghemat waktu.
- Bedakan mengecek hubungan parent–child dari memvalidasi batas seluruh subtree.

## Prasyarat

- [Level 1, Unit 01 — Big O](../../level-1/unit-01-big-o/README.md): pahami pertumbuhan biaya waktu dan ruang.
- [Level 1, Unit 06 — Linked List](../../level-1/unit-06-linked-list/README.md): baca `struct`, pointer, dan `nil`.
- [Level 1, Unit 07 — Recursion](../../level-1/unit-07-recursion/README.md): gunakan base case dan hitung kedalaman call stack.

## Teori

### Node dan tinggi tree

**Root** adalah node paling atas dan tidak memiliki parent. Setiap node lain memiliki satu parent; tree tidak memiliki siklus. Pada **binary tree**, setiap node punya paling banyak dua anak, di posisi kiri dan kanan. Sebuah node beserta seluruh keturunannya membentuk **subtree**. **Leaf** adalah node tanpa anak.

```go
type Node struct {
	Value       int
	Left, Right *Node
}
```

`Left, Right *Node` mendeklarasikan dua field pointer bertipe sama. `nil` berarti tidak ada anak (atau tree kosong jika pointer root `nil`). Go mengizinkan `root.Left` untuk membaca field melalui pointer, tetapi `root` harus diperiksa sebelum field-nya dibaca. Tiap contoh dan latihan mendefinisikan tipe ini secara mandiri.

```text
      2        ← root
     / \
    1   3      ← dua leaf
```

**Tinggi** `h` di unit ini adalah jumlah node pada jalur terpanjang dari root ke leaf. Tree kosong tingginya `0`, satu node tingginya `1`, dan tree di atas tingginya `2`. Pikirkan setiap anak sebagai root dari persoalan yang lebih kecil: jalur terpanjang dari root hanya bisa turun lewat salah satu anak, tetapi cabang yang lebih panjang belum tentu kiri atau kanan.

### Preorder, inorder, dan postorder

Traversal mengunjungi semua node. Untuk ketiga urutan di sini, subtree kiri selalu ditelusuri sebelum subtree kanan; perbedaannya adalah kapan nilai node aktif dicatat:

- **Preorder:** catat node sebelum kedua subtree (node → kiri → kanan).
- **Inorder:** catat node setelah subtree kiri, sebelum subtree kanan (kiri → node → kanan).
- **Postorder:** catat node setelah kedua subtree (kiri → kanan → node).

Pada traversal rekursif, anak `nil` adalah base case: kembali tanpa mencatat apa pun. Setelah panggilan kiri kembali, eksekusi dilanjutkan pada node yang sama, bukan di anak kiri.

### Aturan BST dan pencarian

Binary tree biasa tidak mengatur urutan nilai. Pada **BST strict**, *semua* nilai dalam subtree kiri lebih kecil daripada node, dan *semua* nilai dalam subtree kanan lebih besar. Aturan ini berlaku di setiap node; duplikat tidak diizinkan. Inorder menghasilkan nilai menaik pada BST karena seluruh nilai kiri dicatat sebelum node, lalu seluruh nilai kanan sesudahnya. Inorder pada binary tree biasa belum tentu terurut.

Untuk mencari pada BST, bandingkan target dengan nilai node aktif: jika sama, target ditemukan; jika lebih kecil, hanya cabang kiri yang mungkin memuatnya; jika lebih besar, hanya cabang kanan. Berhenti saat sampai di `nil`. Versi iteratif cukup memindahkan satu pointer aktif; tidak perlu menyalin node atau membuat stack sendiri.

BST tidak otomatis seimbang. Insert `1`, `2`, `3` secara berurutan tanpa penyeimbangan membentuk rantai kanan. Tree yang seimbang memiliki tinggi `O(log n)`, tetapi pada rantai `h = n`; pencarian pun bisa memeriksa seluruh node.

## Penelusuran manual

### Batas leluhur BST

```text
    5
     \
      7
     /
    4
```

Bergerak ke kanan dari `5` berarti seluruh cabang itu wajib berisi nilai **lebih besar dari 5**. Bergerak ke kiri dari `7` menambah syarat **lebih kecil dari 7**, bukan mengganti syarat sebelumnya. Nilai `4` memang lebih kecil dari parent `7`, tetapi tidak berada dalam rentang terbuka `(5, 7)`. Tree ini bukan BST. Batasnya ketat: nilai `5` di posisi itu juga salah, walaupun parent-nya bernilai lain.

## Kompleksitas operasi

Big O mengukur pertumbuhan biaya, bukan detik. `n` adalah jumlah node, dan `h` adalah tinggi tree dalam jumlah node. Ruang di bawah tidak menghitung input maupun output.

| Operasi | Waktu | Ruang tambahan |
| --- | --- | --- |
| Traversal rekursif atau menghitung tinggi | `O(n)` | `O(h)` stack |
| Pencarian BST iteratif | `O(h)` terburuk | `O(1)` |
| Insert BST rekursif seperti pada contoh | `O(h)` terburuk | `O(h)` stack, di luar node baru |
| Validasi BST dengan batas leluhur | `O(n)` terburuk | `O(h)` stack |

## Contoh

Jalankan perintah berikut dari [root proyek](../../README.md).

### 01 — Traversal tree

[`main.go`](contoh/01-traversal-tree/main.go) memakai root `2` dengan anak `1` dan `3`. Satu fungsi rekursif mengisi tiga slice dalam satu penelusuran: append ke preorder sebelum memanggil kiri, append ke inorder setelah kiri kembali, dan append ke postorder setelah kanan kembali. Ketiga slice hasil memakai `O(n)` ruang; call stack terpisah memakai `O(h)`.

`var walk func(*Node)` mendeklarasikan variabel bertipe fungsi. Setelah diisi, fungsi tersebut bisa memanggil `walk` lagi dan menambahkan nilai ke slice di `main` tanpa menyalinnya pada setiap panggilan.

```sh
go run ./level-2/unit-01-tree-bst/contoh/01-traversal-tree
```

```text
preorder: [2 1 3]
inorder: [1 2 3]
postorder: [1 3 2]
```

### 02 — Operasi BST

[`main.go`](contoh/02-operasi-bst/main.go) menyisipkan `5`, `3`, `7`, lalu `4`. Nilai `4` turun ke kiri dari `5`, lalu ke kanan dari `3`. Insert rekursif mengembalikan pointer root subtree: jika link semula `nil`, pemanggil memasang pointer ke node baru; jika nilai sama, subtree dikembalikan tanpa perubahan. Percobaan menyisipkan `4` lagi tidak membuat node baru.

Demo memakai pencarian rekursif. `switch` tanpa ekspresi memeriksa kondisi setiap `case` dari atas; kasus `nil` ditempatkan sebelum perbandingan yang membaca `root.Value`. Pencarian `4` mengikuti jalur `5 → 3 → 4`, sedangkan `6` mengikuti `5 → 7 → nil`. Inorder kemudian menunjukkan urutan nilai yang tersimpan.

```sh
go run ./level-2/unit-01-tree-bst/contoh/02-operasi-bst
```

```text
cari 4: true
cari 6: false
inorder: [3 4 5 7]
```

## Kesalahan umum

- Menghitung edge, padahal tinggi di unit ini menghitung node.
- Membaca `Value`, `Left`, atau `Right` sebelum memeriksa pointer `nil`.
- Menukar posisi pencatatan pada traversal, misalnya mencatat inorder sebelum subtree kiri.
- Memilih satu cabang pencarian pada binary tree yang belum diketahui sebagai BST.
- Menganggap BST selalu seimbang atau hanya membandingkan setiap node dengan parent saat validasi.

## Latihan

Urutan belajar: `01`, `02`, `03`.

| Latihan | Tingkat | Bekal |
| --- | --- | --- |
| [01 — Tinggi tree](latihan/01-tinggi-tree/README.md) | Mudah | Tinggi berbasis jumlah node dan base case dari [teori node dan tinggi](#node-dan-tinggi-tree). |
| [02 — Cari pada BST](latihan/02-cari-bst/README.md) | Menengah | Memilih satu cabang dan menjaga ruang konstan dari [teori pencarian BST](#aturan-bst-dan-pencarian). |
| [03 — Validasi BST](latihan/03-validasi-bst/README.md) | **Sulit** | Mewariskan batas ketat dari [jejak batas leluhur](#batas-leluhur-bst). |
