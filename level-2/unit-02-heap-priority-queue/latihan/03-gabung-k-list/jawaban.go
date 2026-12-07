package main

// candidate menyimpan nilai dan posisi kandidat pada list asalnya.
type candidate struct {
	value        int
	listIndex    int
	elementIndex int
}

// candidateHeap adalah tipe koleksi untuk metode heap.Interface.
type candidateHeap []candidate

// MergeKSorted menggabungkan list terurut tanpa mengubah input atau membuang
// duplikat. Jika tidak ada elemen, hasilnya kosong.
// Waktu:
// Ruang:
func MergeKSorted(lists [][]int) []int {
	panic("belum dikerjakan")
}
