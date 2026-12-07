package main

// CountPairs menghitung pasangan indeks 0 <= i < j < n tanpa membangkitkannya.
// Nilai n berada dalam rentang 0..1_000_000.
// Kompleksitas waktu: O(1), karena tidak ada iterasi pada n.
/*
kenapa tidak O(n^2) ketika hitungan langsung? karena kita tidak perlu mengiterasi kan datanya, kecuali diminta list kan setiap pasangan
*/
// Kompleksitas ruang: O(1), karena tidak ada penyimpanan yang berjumlah berdasarkan n
func CountPairs(n int64) int64 {
	if n <= 1 {
		return 0
	}

	if n%2 == 0 {
		return (n - 1) * (n / 2)
	} else {
		return n * (n / 2)
	}
}
