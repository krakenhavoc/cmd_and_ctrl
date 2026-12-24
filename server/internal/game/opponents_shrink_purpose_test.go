package game

import "testing"

// #7150: a permanent that lost its abilities shrinks nothing, so its card
// purpose stops saying it does, as its static row goes (CR 613.1f). What the
// rest of the purpose says is unchanged.
func TestOpponentsCreaturesShrinkGoesWithTheAbilities(t *testing.T) {
	withCatalogDefs(t, map[string]*CardDef{"norn": {Purpose: &Purpose{OpponentsCreaturesShrink: 2, Draws: 1}}})
	c := Card{OracleID: "norn", Name: "Norn", TypeLine: "Creature"}
	eff := c.printedCharacteristic()
	c.effective = &eff
	if got := CardPurposeOf(c); got.OpponentsCreaturesShrink != 2 {
		t.Fatalf("with its abilities it declares %d, want 2", got.OpponentsCreaturesShrink)
	}
	eff.AbilitiesRemoved = true
	if got := CardPurposeOf(c); got.OpponentsCreaturesShrink != 0 || got.Draws != 1 {
		t.Fatalf("without its abilities it declares %+v, want no shrink", got)
	}
}
