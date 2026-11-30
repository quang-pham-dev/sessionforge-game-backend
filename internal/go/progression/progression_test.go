package progression

import "testing"

func TestXPLevelThresholdsAreDeterministic(t *testing.T) {
	if got := LevelForXP(0); got != 1 {
		t.Fatalf("level(0) = %d", got)
	}
	if got := LevelForXP(100); got != 2 {
		t.Fatalf("level(100) = %d", got)
	}
	if got := LevelForXP(250); got != 3 {
		t.Fatalf("level(250) = %d", got)
	}
}
