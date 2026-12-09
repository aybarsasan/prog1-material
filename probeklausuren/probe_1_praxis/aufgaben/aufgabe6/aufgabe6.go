package aufgabe6

/*
AUFGABENSTELLUNG: Vervollständigen Sie die hier definierte Funktion.
MAX. PUNKTE: 10
*/

// SymmetricDifference erwartet zwei int-Listen l1 und l2.
// Die Funktion liefert eine int-Liste mit den Elementen,
// die in einer, aber nicht in beiden Listen vorhanden sind.
//
// Die Elemente kommen dabei in der gleichen Reihenfolge vor, wie in den
// Ursprungslisten, mehrfach vorkommende Elemente werden entsprechend wiederholt.
// Die Elemente aus l1 kommen vor denen aus l2 in der Ergebnisliste vor.
func SymmetricDifference(l1, l2 []int) []int {
	vorhanden := false
	var int []int
	for r := range l1 {
		vorhanden = false
		for s := range l2 {
			if l1[r] == l2[s] {
				vorhanden = true
			}
		}
		if !vorhanden {
			int = append(int, l1[r])
		}
	}
	for r := range l2 {
		vorhanden = false
		for s := range l1 {
			if l2[r] == l1[s] {
				vorhanden = true
			}
		}
		if !vorhanden {
			int = append(int, l2[r])
		}
	}
	return int
}
