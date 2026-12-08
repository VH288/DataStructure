package main

// Max mengembalikan nilai terbesar dan true tanpa mengubah nums.
// Slice nil atau kosong menghasilkan (0, false).
// Kompleksitas waktu: O(n) karena terdapat iterasi sejumlah n
// Kompleksitas ruang: O(1) karena tidak terdapat penyimpanan ruang berdasarkan panjang n

func Max(nums []int) (int, bool) {
	temp := 0

	if len(nums) == 0 {
		return temp, false
	}

	for i, num := range nums {
		if i == 0 {
			temp = num
		} else {
			if num > temp {
				temp = num
			}
		}
	}

	return temp, true
}
