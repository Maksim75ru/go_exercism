package resistorcolorduo

import "strconv"

func convertColorToCode(color string) string {
	colorToCode := map[string]string{
		"black":  "0",
		"brown":  "1",
		"red":    "2",
		"orange": "3",
		"yellow": "4",
		"green":  "5",
		"blue":   "6",
		"violet": "7",
		"grey":   "8",
		"white":  "9",
	}
	return colorToCode[color]
}

// Proverb should have a comment documenting it.
func Value(colors []string) int {
	firstCode := convertColorToCode(colors[0])
	secondCode := convertColorToCode(colors[1])

	code, _ := strconv.Atoi(firstCode + secondCode)
	return code
}
