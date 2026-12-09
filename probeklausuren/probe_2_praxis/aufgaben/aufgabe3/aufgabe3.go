package aufgabe3

import "math"

/* AUFGABENSTELLUNG: Vervollständigen Sie die unten stehende Funktion.
 * ERREICHBARE PUNKTE: 10
 * BEWERTUNG:
 */

// CountSquares erwartet eine Liste von Zahlen.
// CountSquares liefert die Anzahl der Quadratzahlen in der Liste.
func CountSquares(list []int) int {
	count := 0
	for r := range list {
		wurzel := int(math.Sqrt(float64(list[r])))
		if list[r] == wurzel*wurzel {
			count++
		}
	}
	return count
}
