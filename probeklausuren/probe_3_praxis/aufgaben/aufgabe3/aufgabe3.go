package aufgabe3

/* AUFGABENSTELLUNG: Vervollständigen Sie die unten stehende Funktion.
 * ERREICHBARE PUNKTE: 10
 * BEWERTUNG:
 */

// CountPalindromes erwartet eine Liste von Strings.
// CountPalindromes liefert die Anzahl der Palindrome in der Liste,
// also der Strings, die vorwärts und rückwärts gelesen gleich sind.
// Groß- und Kleinschreibung wird dabei unterschieden.
// Der leere String gilt ebenfalls als Palindrom.
func CountPalindromes(list []string) int {
	result := 0

	for i := range list {
		vorne := ""
		hinten := ""
		if list[i] == "" {
			result++
			continue
		}
		for a := 0; a < len(list[i])/2; a++ {
			vorne += string(list[i][a])
		}
		if len(list[i])%2 == 0 {
			for b := len(list[i]) - 1; b >= len(list[i])/2; b-- {
				hinten += string(list[i][b])
			}
		}
		if len(list[i])%2 != 0 {
			for b := len(list[i]) - 1; b > len(list[i])/2; b-- {
				hinten += string(list[i][b])
			}
		}
		if vorne == hinten {
			result++
		}
	}
	// TODO
	return result
}
