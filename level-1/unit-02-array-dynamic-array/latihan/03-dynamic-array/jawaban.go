package main

// DynamicArray menyimpan size elemen logis dalam len(data) slot penyimpanan.
type DynamicArray struct {
	data []int
	size int
}

// NewDynamicArray membuat wadah kosong dengan kapasitas 1.
// Kompleksitas waktu:
// Kompleksitas ruang:
func NewDynamicArray() *DynamicArray {
	panic("belum dikerjakan")
}

// Len mengembalikan panjang logis.
// Kompleksitas waktu:
// Kompleksitas ruang:
func (a *DynamicArray) Len() int {
	panic("belum dikerjakan")
}

// Cap mengembalikan jumlah slot penyimpanan.
// Kompleksitas waktu:
// Kompleksitas ruang:
func (a *DynamicArray) Cap() int {
	panic("belum dikerjakan")
}

// Append menambahkan value di akhir. Jika penuh, kapasitas menjadi dua kali lipat
// dan seluruh elemen lama tetap berada di indeks semula.
// Kompleksitas waktu:
// Kompleksitas ruang:
func (a *DynamicArray) Append(value int) {
	panic("belum dikerjakan")
}

// Get mengembalikan elemen dan true bila 0 <= index < Len(); jika tidak, (0, false).
// Kompleksitas waktu:
// Kompleksitas ruang:
func (a *DynamicArray) Get(index int) (int, bool) {
	panic("belum dikerjakan")
}
