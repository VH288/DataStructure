package main

// Queue menyimpan bilangan bulat dalam urutan FIFO. Zero value siap dipakai.
type Queue struct {
	data []int
	head int
}

// Enqueue menambahkan value di belakang antrean.
// Waktu:
// Ruang:
func (q *Queue) Enqueue(value int) {
	panic("belum dikerjakan")
}

// Dequeue mengambil dan menghapus elemen depan, atau mengembalikan (0, false) jika kosong.
// Saat elemen terakhir diambil, reset slice dan head.
// Waktu:
// Ruang:
func (q *Queue) Dequeue() (int, bool) {
	panic("belum dikerjakan")
}

// Len mengembalikan jumlah elemen aktif.
// Waktu:
// Ruang:
func (q *Queue) Len() int {
	panic("belum dikerjakan")
}
