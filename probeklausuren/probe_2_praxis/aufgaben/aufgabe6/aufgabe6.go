package aufgabe6

/* AUFGABENSTELLUNG: Vervollständigen Sie die unten stehende Funktion.
 * ERREICHBARE PUNKTE: 10
 * BEWERTUNG:
 */

// DuplicateSinglets erwartet eine int-Liste list.
// Die Funktion liefert eine int-Liste, bei der alle Elemente,
// die in list nur einmal vorkommen, verdoppelt sind,
// also zwei Mal hintereinander stehen.
// Elemente, die schon in list mehrfach vorkommen, sollen wie sie sind
// ins Ergebnis übertragen werden.
func DuplicateSinglets(list []int) []int {
	var int []int
	for i := range list {
		count := 0
		doppel := false
		for r := range list {
			if list[i] == list[r] {
				count++
				if count > 1 {
					doppel = true
				}
			}
		}
		if !doppel {
			for range 2 {
				int = append(int, list[i])
			}
		} else {
			int = append(int, list[i])
		}

	}
	return int
}
