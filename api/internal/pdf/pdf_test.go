package pdf

import "testing"

func TestEveryScriptHasAFont(t *testing.T) {
	fonts, err := loadFonts()
	if err != nil {
		t.Fatal(err)
	}
	for block, name := range scripts {
		if fonts[block] == nil {
			t.Errorf("%s has no font", name)
		}
	}
}
