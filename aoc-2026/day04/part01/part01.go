package part01

const colors = "roygbv"

func Solve(barcodes []string) int {
	var result int
	for _, b := range barcodes {
		result += programLength(b)
	}
	return result
}

func programLength(barcode string) int {
	return len(findProgram(barcode, []rune{}))
}

func findProgram(barcode string, program []rune) string {
	m := matches(barcode, program)
	if m == -1 {
		return ""
	}
	if m == len(barcode) {
		return string(program)
	}

	var minProgram string

	for _, c := range colors {
		program = append(program, c)
		p := findProgram(barcode, program)
		if p != "" && (minProgram == "" || len(minProgram) > len(p)) {
			minProgram = p
		}
		program = program[0 : len(program)-1]
	}

	return minProgram
}

func matches(barcode string, program []rune) int {
	if len(program) == 0 {
		return 0
	}
	var wrapped bool

	var i, j int
	for _, c := range barcode {
		if c == '?' || c == program[i] {
			i++
			j++
			if i == len(program) {
				i = 0
				wrapped = true
			}
			continue
		}
		if wrapped {
			return j
		}
		return -1
	}
	return j
}
