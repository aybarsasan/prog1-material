package aufgabe4

/*
AUFGABENSTELLUNG: Vervollständigen Sie die hier definierte Funktion.
MAX. PUNKTE: 10
ZUSATZBEDINGUNG: Die Funktion muss rekursiv sein!
*/

// MaxElements erwartet zwei int-Listen und liefert eine Liste, die an jeder Position
// jeweils das größere der beiden Elemente enthält.
// Falls eine Position nur in einer Liste vorkommt, gilt dieses Element als das größere.
func MaxElements(l1, l2 []int) []int {
	L := 0
	var int []int
	if len(l1) <= len(l2) {
		L = len(l1)
	} else {
		L = len(l2)
	}
	for r := range L {
		if l1[r] > l2[r] {
			int = append(int, l1[r])
		} else {
			int = append(int, l2[r])
		}
	}
	if len(l1) <= len(l2) {
		for s := len(l1); s <= len(l2)-1; s++ {
			int = append(int, l2[s])
		}
	} else {
		for s := len(l2); s <= len(l1)-1; s++ {
			int = append(int, l1[s])
		}
	}
	return int
}
