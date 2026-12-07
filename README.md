# Struktur Data dan Algoritma dengan Go

Materi ini dimulai dari cara mengukur pertumbuhan biaya program, lalu berlanjut ke struktur data dan pola algoritma. Setiap unit bisa dijalankan sendiri tanpa menyelesaikan latihan unit sebelumnya. Status **Tersedia** berarti materi siap dipakai, bukan berarti latihan sudah dijawab.

## Mulai belajar

1. Buka terminal di direktori proyek ini dan jalankan `go version`. Gunakan Go 1.22 atau lebih baru; proyek hanya memakai pustaka standar.
2. Baca [Unit 01 — Time & Space Complexity (Big O)](level-1/unit-01-big-o/README.md), lalu jalankan contoh pertamanya:

   ```sh
   go run ./level-1/unit-01-big-o/contoh/01-linear-dan-kuadratik
   ```

3. Pilih satu soal dari daftar latihan unit. Baca `README.md` soal, lalu ubah hanya `jawaban.go`: ganti `panic("belum dikerjakan")` dengan jawabanmu dan tulis analisis kompleksitas di komentarnya. Jalankan tes untuk soal itu, misalnya:

   ```sh
   go test ./level-1/unit-01-big-o/latihan/01-jumlah-linear -v
   ```

   Tes **sengaja FAIL** sebelum diisi dan melaporkan `jawaban panic: belum dikerjakan`. Demo soal (`go run` pada folder latihan) juga sengaja panic pada kondisi awal. Jangan ubah tes untuk membuatnya lulus. Tes hijau memeriksa perilaku pada kasus yang diuji, bukan membuktikan kompleksitas.

## Meminta ulasan AI

Asisten perlu akses ke file atau salinan soal, kode jawaban, dan output tes. Contoh permintaan:

Skill proyek [`cek-jawaban`](.agents/skills/cek-jawaban/SKILL.md) membantu memeriksa jawaban berdasarkan soal, teori unit, dan tes. Minta asisten menggunakan `cek-jawaban` untuk latihan yang dipilih; secara default asisten memberi petunjuk, bukan solusi lengkap.

> Baca `level-1/unit-01-big-o/latihan/01-jumlah-linear/README.md` dan `level-1/unit-01-big-o/latihan/01-jumlah-linear/jawaban.go`, lalu gunakan hasil tes yang saya kirim. Ulas kebenaran, kasus tepi, kompleksitas waktu dan ruang, serta apakah kode saya idiomatis dalam Go. Beri petunjuk dulu; jangan bocorkan solusi kecuali saya minta.

## Peta belajar

### Level 1 — Dasar

| Fase | Unit | Status |
| --- | --- | --- |
| 01 | U01 — [Time & Space Complexity (Big O)](level-1/unit-01-big-o/README.md) | Tersedia |
| 02 | U02 — [Array & Dynamic Array](level-1/unit-02-array-dynamic-array/README.md) | Tersedia |
| 03 | U03 — [String](level-1/unit-03-string/README.md) | Tersedia |
| 04 | U04 — [Hash Map & Hash Set](level-1/unit-04-hash-map-hash-set/README.md) | Tersedia |
| 05 | U05 — [Stack & Queue](level-1/unit-05-stack-queue/README.md) | Tersedia |
| 06 | U06 — [Linked List](level-1/unit-06-linked-list/README.md) | Tersedia |
| 07 | U07 — [Recursion](level-1/unit-07-recursion/README.md) | Tersedia |
| 08 | U08 — [Sorting & Searching](level-1/unit-08-sorting-searching/README.md) | Tersedia |

### Level 2 — Struktur dan pola

| Fase | Unit | Status |
| --- | --- | --- |
| 09 | U01 — [Tree & Binary Search Tree](level-2/unit-01-tree-bst/README.md) | Tersedia |
| 10 | U02 — [Heap & Priority Queue](level-2/unit-02-heap-priority-queue/README.md) | Tersedia |
| 11 | U03 — [Graph](level-2/unit-03-graph/README.md) | Tersedia |
| 12 | U04 — [Breadth-First Search (BFS)](level-2/unit-04-bfs/README.md) | Tersedia |
| 13 | U05 — [Depth-First Search (DFS)](level-2/unit-05-dfs/README.md) | Tersedia |
| 14 | U06 — [Two Pointers](level-2/unit-06-two-pointers/README.md) | Tersedia |
| 15 | U07 — [Sliding Window](level-2/unit-07-sliding-window/README.md) | Tersedia |
| 16 | U08 — [Prefix Sum](level-2/unit-08-prefix-sum/README.md) | Tersedia |
| 17 | U09 — [Divide and Conquer](level-2/unit-09-divide-and-conquer/README.md) | Tersedia |

### Level 3 — Algoritma lanjutan

| Fase | Unit | Status |
| --- | --- | --- |
| 18 | U01 — [Dynamic Programming](level-3/unit-01-dynamic-programming/README.md) | Tersedia |
| 19 | U02 — [Greedy Algorithm](level-3/unit-02-greedy/README.md) | Tersedia |
| 20 | U03 — [Backtracking](level-3/unit-03-backtracking/README.md) | Tersedia |
| 21 | U04 — [Topological Sort](level-3/unit-04-topological-sort/README.md) | Tersedia |
| 22 | U05 — [Dijkstra's Algorithm](level-3/unit-05-dijkstra/README.md) | Tersedia |
| 23 | U06 — [Trie](level-3/unit-06-trie/README.md) | Tersedia |
| 24 | U07 — [Union Find](level-3/unit-07-union-find/README.md) | Tersedia |
