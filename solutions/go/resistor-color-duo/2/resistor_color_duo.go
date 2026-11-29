package resistorcolorduo

var colorToCode = map[string]int{
	"black":  0,
	"brown":  1,
	"red":    2,
	"orange": 3,
	"yellow": 4,
	"green":  5,
	"blue":   6,
	"violet": 7,
	"grey":   8,
	"white":  9,
}

// Proverb should have a comment documenting it.
func Value(colors []string) int {
	return 10*colorToCode[colors[0]] + colorToCode[colors[1]]
}
