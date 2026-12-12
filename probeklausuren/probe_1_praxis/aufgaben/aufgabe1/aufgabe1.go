package aufgabe1

/*
AUFGABENSTELLUNG: Vervollständigen Sie die hier definierte Funktion.
MAX. PUNKTE: 10
*/

// ShortestAbc erwartet eine Liste von Strings und liefert
// das kürzeste Element, das mit der Buchstabenfolge "abc" beginnt.
// Liefert den leeren String, falls es kein solches Element gibt.
func ShortestAbc(list []string) string {
	passend := true
	change := false
	pos := 0
	length := 0
	//abc := []byte{'a', 'b', 'c'}
	for n := range list {
		passend = false
		if len(list[n]) >= 3 && list[n][:3] == "abc" {
			passend = true
		}
		//for b := range 3 {
		//	if len(list[n]) < 3 {
		//		break
		//	}
		//	if list[n][b] != abc[b] {
		//		passend = false
		//		break
		//	}
		if passend {
			if change == false || length > len(list[n]) {
				length = len(list[n])
				pos = n
				change = true
			}
		}
		//}
	}
	if change {
		return list[pos]
	}
=======
	// TODO
>>>>>>> 8b4795ea79e78c2ee8652df6d2641acfbdc135b3
	return ""
}
