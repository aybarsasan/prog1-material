package aufgabe2

/*
AUFGABENSTELLUNG: Vervollständigen Sie die hier definierte Funktion.
MAX. PUNKTE: 10
*/

// ExcludeStringsBetween erwartet eine Liste und zwei Strings first und last.
// Die Funktion liefert eine Liste mit allen Elementen, die nicht zwischen first und last liegen.
// first und last sollen nicht zum Ergebnis gehören.
// Falls die Liste first oder last nicht enthält, oder falls last vor first vorkommt,
// soll die leere Liste geliefert werden.
func ExcludeStringsBetween(list []string, first, last string) []string {
	var string []string
	posfirst := -1
	poslast := -1
	for pos := range list {
		if list[pos] == first {
			posfirst = pos
		}
		if list[pos] == last {
			poslast = pos
		}
	}
	if posfirst > poslast {
		return string
	}
	if posfirst == -1 || poslast == -1 {
		return string
	}

	for r := 0; r < posfirst; r++ {
		string = append(string, list[r])
	}
	for s := poslast + 1; s < len(list); s++ {
		string = append(string, list[s])
	}

	return string
}
