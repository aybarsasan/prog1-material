package aufgabe4

/* AUFGABENSTELLUNG: Vervollständigen Sie die unten stehende Funktion.
 * ERREICHBARE PUNKTE: 10
 * BEWERTUNG:
 */

// ElementSums erwartet zwei int-Listen l1 und l2.
// Sie liefert eine Liste, die an jeder Position
// jeweils die Summe der beiden Elemente enthält.
//
// Annahmen für die Berechnung:
// Falls eine Liste kürzer ist als die andere, soll für die Berechnung der
// hinteren Werte ihr letztes Element verwendet werden.
// Für leere Listen soll für die Berechnung ggf. 0 verwendet werden.
func ElementSums(l1, l2 []int) []int {
	var int []int
	length := 0
	if len(l1) < len(l2) {
		length = len(l1)
	} else {
		length = len(l2)
	}
	for r := range length {
		int = append(int, l1[r]+l2[r])
	}
	if len(l1) != len(l2) {
		if len(l1) > len(l2) {
			for r := len(l2); r < len(l1); r++ {
				int = append(int, l2[len(l2)-1]+l1[r])
			}
		} else {
			for r := len(l2); r < len(l1); r++ {
				int = append(int, l2[len(l2)-1]+l1[r])
			}
		}
	}
	return int
}
