package aufgabe4

/* AUFGABENSTELLUNG: Vervollständigen Sie die unten stehende Funktion.
 * ERREICHBARE PUNKTE: 10
 * BEWERTUNG:
 */

// Interleave erwartet zwei int-Listen l1 und l2.
// Sie liefert eine Liste, die abwechselnd die Elemente aus l1 und l2 enthält,
// beginnend mit dem ersten Element von l1.
//
// Falls eine Liste länger ist als die andere, sollen ihre übrigen Elemente
// in der ursprünglichen Reihenfolge am Ende angehängt werden.
func Interleave(l1, l2 []int) []int {
	result := []int{}
	length := 0
	var l1größer bool
	if len(l1) > len(l2) {
		length = len(l2)
		l1größer = true
	} else {
		length = len(l1)
		l1größer = false
	}
	for i := 0; i < length; i++ {
		result = append(result, l1[i])
		result = append(result, l2[i])
	}
	if l1größer {
		for r := length; r < len(l1); r++ {
			result = append(result, l1[r])
		}
	} else {
		for r := length; r < len(l2); r++ {
			result = append(result, l2[r])
		}
	}
	// TODO
	return result
}
