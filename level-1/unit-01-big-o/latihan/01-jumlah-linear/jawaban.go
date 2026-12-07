package main

// Sum mengembalikan jumlah semua elemen tanpa mengubah nums.
// Slice nil atau kosong menghasilkan 0.
// Kompleksitas waktu: O(n), karena hanya loop sekali
// Kompleksitas ruang: O(1), karena hanya satu variabel tampung 1 data dan 1 alamat saja yang terpakai
func Sum(nums []int) int {
	// jawaban
	total := 0
	for _, num := range nums {
		total += num
	}
	return total
}
