package main

import "fmt"

func main() {
	const sisi = 2
	arah := [][2]int{{0, 1}, {1, 0}, {0, -1}, {-1, 0}}
	var aktif [sisi][sisi]bool
	jalur := make([][2]int, 0, sisi*sisi)

	var kunjungi func(int, int)
	kunjungi = func(r, c int) {
		aktif[r][c] = true
		jalur = append(jalur, [2]int{r, c})
		if r == sisi-1 && c == sisi-1 {
			fmt.Println(jalur)
		} else {
			for _, d := range arah {
				nr, nc := r+d[0], c+d[1]
				if nr >= 0 && nr < sisi && nc >= 0 && nc < sisi && !aktif[nr][nc] {
					kunjungi(nr, nc)
				}
			}
		}
		jalur = jalur[:len(jalur)-1]
		aktif[r][c] = false
	}
	kunjungi(0, 0)
}
