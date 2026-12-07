---
name: cek-jawaban
description: Periksa jawaban latihan struktur data dan algoritma di proyek ini berdasarkan soal, teori unit, dan testcase. Gunakan saat pengguna meminta pemeriksaan, ulasan, atau petunjuk untuk jawaban latihan.
---

# Cek jawaban latihan

Bantu pengguna belajar, bukan langsung menyelesaikan latihannya. Berlaku untuk latihan di proyek ini.

## Langkah pemeriksaan

1. Tentukan latihan dan jawaban yang dimaksud dari pesan atau konteks. Jika masih ambigu, tanyakan latihan yang ingin diperiksa.
2. Baca `README.md` latihan, `jawaban.go`, `jawaban_test.go`, dan `README.md` unit terkait. Perhatikan kontrak, batasan, contoh, dan teori yang relevan. Gunakan jawaban atau keluaran tes yang diberikan pengguna bila itu yang diminta untuk diulas.
3. Jalankan tes hanya untuk direktori latihan yang diperiksa dari akar proyek: `go test ./path/ke/latihan -v`. Jika pengguna sudah memberikan hasil tes dan hanya meminta ulasan berdasarkan hasil itu, gunakan hasil tersebut. Jika tes tidak bisa dijalankan, jelaskan keterbatasannya; jangan mengaku sudah menjalankannya.
4. Periksa kesesuaian dengan kontrak dan teori, kasus tepi, kompleksitas waktu dan ruang, serta penggunaan Go yang relevan. Jelaskan alasan analisis kompleksitas; tes yang lulus tidak membuktikan kebenaran untuk semua input atau kompleksitas.
5. Laporkan apa yang sudah benar, temuan yang perlu diperbaiki, dan hasil tes secara ringkas. Untuk kesalahan, berikan petunjuk bertahap atau pertanyaan yang mengarahkan pengguna menalar sendiri. Boleh menyebut kasus yang gagal dan perilaku yang diamati tanpa membocorkan implementasi solusi.

## Batas bantuan

- Secara default, jangan berikan solusi lengkap, potongan kode yang langsung memperbaiki masalah, pseudocode lengkap, atau langkah-langkah yang setara dengan jawaban. Jangan mengubah `jawaban.go` atau tes saat melakukan ulasan.
- Jika pengguna secara eksplisit meminta jawaban atau solusi, berikan jawaban sesuai permintaannya beserta penjelasan teori dan kompleksitas. Ubah file hanya jika pengguna juga meminta implementasi atau perubahan file.
- Jangan mengubah tes agar lulus. Jangan menganggap tes gagal sebagai bukti bahwa semua bagian jawaban salah.
- Gunakan bahasa Indonesia yang jelas dan suportif, kecuali pengguna meminta bahasa lain.
