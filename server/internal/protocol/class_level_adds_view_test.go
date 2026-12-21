package protocol

import (
	"testing"

	_ "github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects/cards/g" // Gourmand's Talent
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// class_level_adds_view_test.go — #7080: a Class's "{cost}: Level N" row
// carries the declared purposes of the triggers level N turns on.

const gourmandsTalentOracle = "e802bf11-d3c7-4aad-8e85-99b39ff50d70"

func TestClassLevelRowCarriesWhatTheLevelAdds(t *testing.T) {
	g := buildActiveGame(t)
	me := g.Seats[0].ID
	class := game.NewCard("Gourmand's Talent", me)
	class.TypeLine = "Enchantment — Class"
	class.OracleID = gourmandsTalentOracle
	class.ManaCost = "{G}"
	class.Controller = me
	g.Battlefield.PushTop(class)

	c := conditionCardView(t, g, class.InstanceID)
	var l2, l3 *ActivatedAbilityView
	for i := range c.ActivatedAbilities {
		switch c.ActivatedAbilities[i].Label {
		case "{2}{G}: Level 2":
			l2 = &c.ActivatedAbilities[i]
		case "{3}{G}: Level 3":
			l3 = &c.ActivatedAbilities[i]
		}
	}
	if l2 == nil || l3 == nil {
		t.Fatalf("level rows not found: %+v", c.ActivatedAbilities)
	}
	if len(l2.LevelAdds) != 1 {
		t.Fatalf("level 2 level_adds = %+v, want the Raccoon trigger's purpose", l2.LevelAdds)
	}
	if got := l2.LevelAdds[0]; got.Fires != "life_gain" || !got.OncePerTurn || got.CreatureTokens != 1 || got.CreatureTokenPower != 3 {
		t.Errorf("level 2 adds %+v, want a once-a-turn life_gain row making one 3/3", got)
	}
	// Level 3's counters declare nothing, so its row carries nothing.
	if len(l3.LevelAdds) != 0 {
		t.Errorf("level 3 level_adds = %+v, want none", l3.LevelAdds)
	}
	// The gated trigger is still not one of the permanent's rows.
	for _, r := range c.AbilityRows {
		if r.Purpose != nil && r.Purpose.Fires != "" {
			t.Errorf("level 1 shows a gated row: %+v", r)
		}
	}
}
