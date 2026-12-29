package printables

import "testing"

func TestModelID(t *testing.T) {
	for link, want := range map[string]string{
		"https://www.printables.com/model/3161-3d-benchy":      "3161",
		"https://printables.com/de/model/3161-3d-benchy/files": "3161",
		"https://www.printables.com/@someone":                  "",
		"https://evilprintables.com/model/3161":                "",
		"https://makerworld.com/en/models/40146":               "",
	} {
		if got, ok := ModelID(link); got != want || ok != (want != "") {
			t.Errorf("ModelID(%q) = %q, %v", link, got, ok)
		}
	}
}
