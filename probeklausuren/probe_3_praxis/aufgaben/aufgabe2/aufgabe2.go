package aufgabe2

/* AUFGABENSTELLUNG: Vervollständigen Sie die unten stehende Funktion.
 * ERREICHBARE PUNKTE: 10
 * BEWERTUNG:
 */

// CollapseRepeats erwartet einen String s und liefert einen String zurück,
// der aus s entsteht, indem jede Folge direkt aufeinanderfolgender
// gleicher Zeichen durch ein einzelnes dieser Zeichen ersetzt wird.
// Alle anderen Zeichen sollen unverändert bleiben.
func CollapseRepeats(s string) string {
	result := ""
	for r := 0; r < len(s)-1; r++ {
		if s[r] != s[r+1] {
			result += string(s[r])
		}
	}
	if len(s) != 0 {
		result += string(s[len(s)-1])
	}
	// TODO
	return result
}
