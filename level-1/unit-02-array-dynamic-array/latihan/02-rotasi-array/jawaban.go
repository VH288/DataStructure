package main

// RotateRight mengembalikan urutan setelah k rotasi ke kanan tanpa mengubah nums.
// k tidak negatif. Input nil atau kosong menghasilkan slice kosong.
// Kompleksitas waktu: O(n) karena ketika fungsi append array dengan array terdapat iterasi n, kedua append menyalin total n elemen slice
// Kompleksitas ruang: O(n) karena terdapat pembuatan slice baru sesuai dengan panjang n, terdapat tambahan O(1) di luar hasil
func RotateRight(nums []int, k int) []int {
	length := len(nums)
	if length == 0 {
		return []int{}
	}
	rotate := k % length

	result := make([]int, 0, length)
	if rotate > 0 {
		result = append(result, nums[length-rotate:]...)
	}
	result = append(result, nums[:length-rotate]...)

	return result
}
