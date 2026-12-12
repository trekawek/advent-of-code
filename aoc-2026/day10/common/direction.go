package common

var Directions = []rune{'D', 'R', 'L', 'U'}

var DirectionMap = map[rune]Position{
	'U': NewPosition(-1, 0),
	'L': NewPosition(0, -1),
	'R': NewPosition(0, 1),
	'D': NewPosition(1, 0),
}
