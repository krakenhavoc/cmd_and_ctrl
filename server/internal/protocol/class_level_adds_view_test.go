package protocol

import (
	"testing"

	"github.com/google/uuid"

	_ "github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects/cards/bu" // Caretaker's Talent
	_ "github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects/cards/g"  // Gourmand's Talent
	_ "github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects/cards/w"  // Wizard Class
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
	// Level 3's counters on each creature, on the same first life gain.
	if len(l3.LevelAdds) != 1 {
		t.Fatalf("level 3 level_adds = %+v, want the counters trigger's purpose", l3.LevelAdds)
	}
	if got := l3.LevelAdds[0]; got.Fires != "life_gain" || !got.OncePerTurn || got.TeamCounters != 1 {
		t.Errorf("level 3 adds %+v, want a once-a-turn life_gain row putting a counter on each creature", got)
	}
	// The gated trigger is still not one of the permanent's rows.
	for _, r := range c.AbilityRows {
		if r.Purpose != nil && r.Purpose.Fires != "" {
			t.Errorf("level 1 shows a gated row: %+v", r)
		}
	}
}

const wizardClassOracle = "36f68aa3-9955-46f1-bc87-497f16ef5222"

// TestClassLevelRowCarriesItsBecomesLevelTrigger: Wizard Class's
// "When this Class becomes level 2, draw two cards" is a one-shot
// (fires becomes_level) the level-2 row carries.
func TestClassLevelRowCarriesItsBecomesLevelTrigger(t *testing.T) {
	g := buildActiveGame(t)
	me := g.Seats[0].ID
	class := game.NewCard("Wizard Class", me)
	class.TypeLine = "Enchantment — Class"
	class.OracleID = wizardClassOracle
	class.ManaCost = "{U}"
	class.Controller = me
	g.Battlefield.PushTop(class)

	c := conditionCardView(t, g, class.InstanceID)
	var l2 *ActivatedAbilityView
	for i := range c.ActivatedAbilities {
		if c.ActivatedAbilities[i].Label == "{2}{U}: Level 2" {
			l2 = &c.ActivatedAbilities[i]
		}
	}
	if l2 == nil {
		t.Fatalf("level 2 row not found: %+v", c.ActivatedAbilities)
	}
	if len(l2.LevelAdds) != 1 || l2.LevelAdds[0].Fires != "becomes_level" || l2.LevelAdds[0].Draws != 2 {
		t.Errorf("level 2 level_adds = %+v, want one becomes_level row drawing two", l2.LevelAdds)
	}
}

const stormchasersTalentOracle = "00c1788d-c52f-4839-9cd8-11fb86c418b6"

// TestClassLevelRowCarriesItsCastTrigger: Stormchaser's Talent's level 3
// ("Whenever you cast an instant or sorcery spell, create a 1/1 Otter")
// is a you_cast row of instants and sorceries the level-3 row carries
// (#7080).
func TestClassLevelRowCarriesItsCastTrigger(t *testing.T) {
	g := buildActiveGame(t)
	me := g.Seats[0].ID
	class := game.NewCard("Stormchaser's Talent", me)
	class.TypeLine = "Enchantment — Class"
	class.OracleID = stormchasersTalentOracle
	class.ManaCost = "{U}"
	class.Controller = me
	g.Battlefield.PushTop(class)

	c := conditionCardView(t, g, class.InstanceID)
	var l3 *ActivatedAbilityView
	for i := range c.ActivatedAbilities {
		if c.ActivatedAbilities[i].Label == "{5}{U}: Level 3" {
			l3 = &c.ActivatedAbilities[i]
		}
	}
	if l3 == nil {
		t.Fatalf("level 3 row not found: %+v", c.ActivatedAbilities)
	}
	if len(l3.LevelAdds) != 1 {
		t.Fatalf("level 3 level_adds = %+v, want the Otter trigger's purpose", l3.LevelAdds)
	}
	if got := l3.LevelAdds[0]; got.Fires != "you_cast" || got.CastSpells != "instant_or_sorcery" || got.CreatureTokens != 1 || got.CreatureTokenPower != 1 {
		t.Errorf("level 3 adds %+v, want a you_cast row of instants and sorceries making one 1/1", got)
	}
}

const alchemistsTalentOracle = "5a2dfff5-9dba-42f5-bcca-918c16f23807"

// levelRow is the activated row with this label on a Class of the active
// player's, entered beside extra.
func levelRow(t *testing.T, name, oracle, label string, extra ...game.Card) *ActivatedAbilityView {
	t.Helper()
	g := buildActiveGame(t)
	me := g.Seats[0].ID
	class := game.NewCard(name, me)
	class.TypeLine = "Enchantment — Class"
	class.OracleID = oracle
	class.Controller = me
	g.Battlefield.PushTop(class)
	for _, c := range extra {
		c.Owner, c.Controller = me, me
		g.Battlefield.PushTop(c)
	}
	c := conditionCardView(t, g, class.InstanceID)
	for i := range c.ActivatedAbilities {
		if c.ActivatedAbilities[i].Label == label {
			return &c.ActivatedAbilities[i]
		}
	}
	t.Fatalf("%s has no row %q: %+v", name, label, c.ActivatedAbilities)
	return nil
}

// TestAlchemistsTalentRowsCarryTheirTreasures: level 3's trigger on a
// spell paid with Treasure mana, and level 2's static (#7080).
func TestAlchemistsTalentRowsCarryTheirTreasures(t *testing.T) {
	l3 := levelRow(t, "Alchemist's Talent", alchemistsTalentOracle, "{4}{R}: Level 3")
	if len(l3.LevelAdds) != 1 || l3.LevelAdds[0].Fires != "you_cast" || l3.LevelAdds[0].CastSpells != "treasure_paid" || !l3.LevelAdds[0].DamageEachOpponentCastMV {
		t.Errorf("level 3 level_adds = %+v, want a you_cast row of Treasure-paid spells dealing their mana value", l3.LevelAdds)
	}
	l2 := levelRow(t, "Alchemist's Talent", alchemistsTalentOracle, "{1}{R}: Level 2")
	if len(l2.LevelAdds) != 1 || l2.LevelAdds[0].TreasureExtraMana != 1 {
		t.Errorf("level 2 level_adds = %+v, want one more mana a Treasure", l2.LevelAdds)
	}
}

// TestClassLevelRowCarriesItsAnthem: Caretaker's Talent's level 3 lists
// the creature tokens its +2/+2 would reach, and nothing else, before it
// is reached (#7080).
func TestClassLevelRowCarriesItsAnthem(t *testing.T) {
	bear := game.NewCard("Grizzly Bears", uuid.Nil)
	bear.TypeLine = "Creature — Bear"
	token := game.NewCard("Soldier", uuid.Nil)
	token.TypeLine = "Token Creature — Soldier"
	l3 := levelRow(t, "Caretaker's Talent", "c97957a2-8310-4cff-8aad-871b7901d124", "{3}{W}: Level 3", bear, token)
	if len(l3.LevelAnthems) != 1 || l3.LevelAnthems[0].Power != 2 || l3.LevelAnthems[0].Toughness != 2 ||
		len(l3.LevelAnthems[0].Creatures) != 1 || l3.LevelAnthems[0].Creatures[0] != token.InstanceID.String() {
		t.Errorf("level 3 level_anthems = %+v, want +2/+2 on the one token", l3.LevelAnthems)
	}
}
