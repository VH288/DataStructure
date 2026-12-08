package main

// DynamicArray menyimpan size elemen logis dalam len(data) slot penyimpanan.
type DynamicArray struct {
	data []int
	size int
}

// NewDynamicArray membuat wadah kosong dengan kapasitas 1.
// Kompleksitas waktu: O(1) karena tidak ada keterlibatan terhadap n
// Kompleksitas ruang: O(1) karena tidak ada keterlibatan terhadap n dan make() di kasus ini konstan satu
func NewDynamicArray() *DynamicArray {
	result := &DynamicArray{
		data: make([]int, 1),
		size: 0,
	}
	return result
}

// Len mengembalikan panjang logis.
// Kompleksitas waktu: O(1) karena tidak ada keterlibatan terhadap n
// Kompleksitas ruang: O(1) karena tidak ada keterlibatan terhadap n
func (a *DynamicArray) Len() int {
	return a.size
}

// Cap mengembalikan jumlah slot penyimpanan.
// Kompleksitas waktu: O(1) karena tidak ada keterlibatan terhadap n
// Kompleksitas ruang: O(1) karena tidak ada keterlibatan terhadap n
func (a *DynamicArray) Cap() int {
	return cap(a.data)
}

// Append menambahkan value di akhir. Jika penuh, kapasitas menjadi dua kali lipat
// dan seluruh elemen lama tetap berada di indeks semula.
// Kompleksitas waktu: O(1) amortisasi per append. Append tanpa resize
// berbiaya O(1), sedangkan append yang memicu resize berbiaya O(n).
// Karena kapasitas selalu digandakan, total elemen yang disalin selama
// n kali append adalah O(n). Dengan n penulisan, total waktu tetap O(n),
// sehingga biaya per append adalah O(n)/n = O(1) amortisasi
// Kompleksitas ruang: O(n) karena terdapat penggunaan ruang sebesar n di data array
func (a *DynamicArray) Append(value int) {
	if a.Cap() == a.Len() {
		resize := make([]int, a.Cap()*2)
		copy(resize, a.data)
		a.data = resize
	}
	a.data[a.Len()] = value
	a.size += 1
}

// Get mengembalikan elemen dan true bila 0 <= index < Len(); jika tidak, (0, false).
// Kompleksitas waktu: O(1) karena tidak ada iterasi terhadap n, dan langsung mengambil data berdasarkan index
// Kompleksitas ruang: O(1) karena tidak ada penggunaan ruang yang iterasi terhadap n, dan langsung mengambil data berdasarkan index
func (a *DynamicArray) Get(index int) (int, bool) {
	if index < 0 || index >= a.Len() {
		return 0, false
	}
	return a.data[index], true
}
