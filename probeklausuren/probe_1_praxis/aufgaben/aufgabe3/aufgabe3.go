package aufgabe3

/*
AUFGABENSTELLUNG: Vervollständigen Sie die hier definierte Funktion.
MAX. PUNKTE: 10
ZUSATZBEDINGUNG: Die Funktion muss rekursiv sein.
*/

// LongestOddRun erwartet eine Liste von Zahlen und liefert die Länge der
// längsten Folge direkt aufeinanderfolgender ungerader Zahlen.
func LongestOddRun(list []int) int {
	counttemp := 0
	count := 0
	for r := range list {
		if list[r]%2 == 1 {
			counttemp++
		}
		if counttemp > count {
			count = counttemp

		}
		if list[r]%2 == 0 {
			counttemp = 0

		}
	}
	return count
}
