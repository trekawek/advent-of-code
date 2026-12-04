package part02

func Solve(barcode string) int {
	for i := 1; i < len(barcode); i++ {
		if matches(barcode[0:i], barcode) {
			return i
		}
	}
	return -1
}

func matches(program string, barcode string) bool {
	s := []rune(program)
	i := 0
	for _, c := range barcode {
		if c == '?' {
			// do nothing
		} else if s[i] == '?' {
			s[i] = c
		} else if s[i] != c {
			return false
		}
		i = (i + 1) % len(s)
	}
	return true
}
