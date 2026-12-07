package main

type DisjointSet struct {
	parent     []int
	size       []int
	components int
}

// NewDisjointSet membuat n himpunan terpisah dengan indeks 0 sampai n-1.
// Waktu:
// Ruang:
func NewDisjointSet(n int) *DisjointSet {
	panic("belum dikerjakan")
}

// Find mengembalikan representative himpunan yang memuat x.
// Waktu:
// Ruang:
func (d *DisjointSet) Find(x int) int {
	panic("belum dikerjakan")
}

// Union menggabungkan dua himpunan dan melaporkan apakah penggabungan terjadi.
// Waktu:
// Ruang:
func (d *DisjointSet) Union(a, b int) bool {
	panic("belum dikerjakan")
}

// Connected memeriksa apakah a dan b berada dalam himpunan yang sama.
// Waktu:
// Ruang:
func (d *DisjointSet) Connected(a, b int) bool {
	panic("belum dikerjakan")
}

// Components mengembalikan jumlah himpunan saat ini.
// Waktu:
// Ruang:
func (d *DisjointSet) Components() int {
	panic("belum dikerjakan")
}
