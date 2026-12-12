package aufgabe1

/* AUFGABENSTELLUNG: Vervollständigen Sie die unten stehende Funktion.
 * ERREICHBARE PUNKTE: 10
 * BEWERTUNG:
 */

// EvenSuffix erwartet eine Liste "list" von Zahlen und liefert
// die längste Teil-Liste, mit der "list" endet und die nur gerade Zahlen enthält.
func EvenSuffix(list []int) []int {
	result := []int{}
	count := 0
	for r := len(list) - 1; r >= 0; r-- {
		if list[r]%2 == 0 {
			count++
		} else {
			break
		}
	}
	for i := len(list) - count; i < len(list); i++ {
		result = append(result, list[i])
	}
	return result
}
