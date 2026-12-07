package main

// HalvingSteps menghitung pembagian integer dengan 2 sampai n <= 1.
// Nilai awal n berada dalam rentang 0..1_000_000.
// Kompleksitas waktu: O(log n), karena setiap iterasi n di bagi 2
// Kompleksitas ruang: O(log n), karena call stack function
func HalvingSteps(n int) int {
	if n <= 1 {
		return 0
	}
	return HalvingSteps(n/2) + 1
}
