package heuristic

import (
	"strings"
	"testing"
)

// TestSelvalaParleyIsNotTappedForEachPlayersCard pins
// judged-0e1943d4-1744-s3 (#9890): with its row's each_player_draws
// declared, Selvala, Explorer Returned's parley in the bot's own main
// phase is priced as Kwain's tap is (#8310), a card for each of three
// live opponents against the bot's one, and the bot doesn't take it.
// Under the row's old declaration, "draws": 1, the bot's own card and
// nobody else's, it took the parley at +0.30, as it did in the game.
func TestSelvalaParleyIsNotTappedForEachPlayersCard(t *testing.T) {
	in := loadStrengthPosition(t, "judged-0e1943d4-1744-s3")
	if got := chosenLabel(t, DefaultConfig(), in); strings.HasPrefix(got, "Selvala") {
		t.Errorf("each_player_draws: chose %q, want no parley", got)
	}
	old := loadStrengthPosition(t, "judged-0e1943d4-1744-s3")
	n := 0
	cards := old.View.Battlefield.Cards
	for i := range cards {
		if cards[i].Name != "Selvala, Explorer Returned" {
			continue
		}
		for j := range cards[i].ActivatedAbilities {
			if p := cards[i].ActivatedAbilities[j].Purpose; p != nil {
				p.EachPlayerDraws, p.Draws = 0, 1
				n++
			}
		}
		for j := range cards[i].AbilityRows {
			if p := cards[i].AbilityRows[j].Purpose; p != nil {
				p.EachPlayerDraws, p.Draws = 0, 1
				n++
			}
		}
	}
	if n == 0 {
		t.Fatal("no Selvala row in the frozen view")
	}
	if got := chosenLabel(t, DefaultConfig(), old); !strings.HasPrefix(got, "Selvala") {
		t.Errorf("draws 1: chose %q, want the old parley", got)
	}
}
