package part01

import "slices"

const waypoints = "roygbv"

func Dist(pos int, ins rune) (int, int) {
	j := slices.Index([]rune(waypoints), ins)
	dist := (j - pos)
	if dist <= 0 {
		dist += len(waypoints)
	}
	return dist, j
}
