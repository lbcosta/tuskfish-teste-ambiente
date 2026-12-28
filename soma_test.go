package exemplo

import "testing"

func TestSoma(t *testing.T) {
	if Soma(2, 3) != 5 {
		t.Fatal("2 + 3 deveria ser 5")
	}
}
