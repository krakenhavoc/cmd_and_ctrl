package testsms

import (
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects/effectstest"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// named_spell_faces_test.go: "spells with the chosen name" are spells whose
// face being cast has that name. Only the Adventure's characteristics are
// evaluated to see if it can be cast (CR 715.3a), and it has only its own
// name on the stack (CR 715.3b); a split card's half likewise (CR 709.3a,
// 709.3b).

// namedSpellTable is a catalog table in the active player's main phase.
func namedSpellTable(t *testing.T) (*game.Game, *game.Player, *game.Player) {
	t.Helper()
	g := effectstest.NewCatalogGame(t)
	effectstest.ToMain(t, g)
	return g, g.Seats[g.Turn.ActiveSeat], g.Seats[(g.Turn.ActiveSeat+1)%len(g.Seats)]
}

// namedLockTable is a table with an opponent's `source` on the battlefield,
// its chosen name stored.
func namedLockTable(t *testing.T, source, oracle, typeLine, name string) (*game.Game, *game.Player, *game.Player) {
	t.Helper()
	g, me, opp := namedSpellTable(t)
	id := effectstest.PushCatalogPermanent(g, opp.ID, source, typeLine, oracle, false)
	g.WithWriteLock(func() {
		g.SetChosenNameForEffect(id, name)
		for i := range g.Battlefield.Cards {
			if g.Battlefield.Cards[i].InstanceID == id && source == "Curse of Silence" {
				g.Battlefield.Cards[i].AttachedTo = game.TargetRef{Kind: game.TargetPlayer, ID: me.ID}
			}
		}
	})
	return g, me, opp
}

// castGiant puts a fresh Bonecrusher Giant in hand, floats `mana` and casts
// it as `face`, reporting the error.
func castGiant(t *testing.T, g *game.Game, me, opp *game.Player, face int, mana string) error {
	t.Helper()
	giant := effectstest.BonecrusherGiant(me.ID)
	g.WithWriteLock(func() { me.Hand.PushTop(giant) })
	effectstest.FloatForTest(g, me, mana)
	p := game.CastSpellParams{Strict: true, Face: face}
	if face == 1 {
		p.Targets = []game.TargetRef{{Kind: game.TargetPlayer, ID: opp.ID}}
	}
	return g.CastSpell(me.ID, giant.InstanceID, p)
}

func TestANameLockStopsOnlyTheFaceWithThatName(t *testing.T) {
	for _, lock := range []struct{ name, oracle, typeLine string }{
		{"Meddling Mage", "a5d02339-9f6d-486e-87d8-5ec2274cf680", "Creature — Human Wizard"},
		{"Nevermore", "0a1f4892-c9fa-4c60-a41e-7986cdd59096", "Enchantment"},
		{"Voidstone Gargoyle", "1a1a6548-26ef-49f4-9e6d-b98bea1bd149", "Creature — Gargoyle"},
		{"Gideon's Intervention", "02fe8ed4-3c5d-4875-b584-b33b819c47be", "Enchantment"},
		{"Alhammarret, High Arbiter", "c2531360-61f8-4edc-886b-408811a0639d", "Legendary Creature — Sphinx"},
	} {
		for _, tc := range []struct {
			named string
			face  int
			want  bool
		}{
			{"Bonecrusher Giant", 0, false}, {"Bonecrusher Giant", 1, true},
			{"Stomp", 0, true}, {"Stomp", 1, false},
		} {
			g, me, opp := namedLockTable(t, lock.name, lock.oracle, lock.typeLine, tc.named)
			if err := castGiant(t, g, me, opp, tc.face, "RRR"); (err == nil) != tc.want {
				t.Errorf("%s naming %s: casting face %d gave %v, want castable %v", lock.name, tc.named, tc.face, err, tc.want)
			}
		}
	}
}

// Council of the Absolute names Stomp, a noncreature card name (CR 201.4f):
// Stomp is locked and Bonecrusher Giant is not.
func TestCouncilOfTheAbsoluteNamesAnAdventure(t *testing.T) {
	for face, want := range []bool{true, false} {
		g, me, opp := namedLockTable(t, "Council of the Absolute", "464d5db8-5da1-4ced-aebf-33b3b6cb5bb2", "Creature — Human Advisor", "Stomp")
		if err := castGiant(t, g, me, opp, face, "RRR"); (err == nil) != want {
			t.Errorf("casting face %d gave %v, want castable %v", face, err, want)
		}
	}
}

// The three taxes on the chosen name leave the other face's price alone.
func TestANameTaxTaxesOnlyTheFaceWithThatName(t *testing.T) {
	for _, tax := range []struct{ name, oracle, typeLine string }{
		{"Anointed Peacekeeper", "a67f78be-8fbe-414a-9574-bb11ac50e1a5", "Creature — Human Cleric"},
		{"Disruptor Flute", "d6c46906-1339-4440-8cd0-2bb9890d4975", "Artifact"},
		{"Curse of Silence", "36e267c5-ea98-4e26-b2b4-3faa05493eb4", "Enchantment — Aura Curse"},
	} {
		g, me, opp := namedLockTable(t, tax.name, tax.oracle, tax.typeLine, "Bonecrusher Giant")
		if err := castGiant(t, g, me, opp, 1, "RR"); err != nil {
			t.Errorf("%s naming Bonecrusher Giant taxed Stomp: %v", tax.name, err)
		}
		g, me, opp = namedLockTable(t, tax.name, tax.oracle, tax.typeLine, "Bonecrusher Giant")
		if err := castGiant(t, g, me, opp, 0, "RRR"); err == nil {
			t.Errorf("%s did not tax the named Bonecrusher Giant", tax.name)
		}
	}
}

// Cornered Market: "players can't cast spells with the same name as a
// nontoken permanent". A Bonecrusher Giant in play stops a second one, not
// Stomp.
func TestCorneredMarketComparesTheFaceBeingCast(t *testing.T) {
	for face, want := range []bool{false, true} {
		g, me, opp := namedSpellTable(t)
		effectstest.PushCatalogPermanent(g, opp.ID, "Cornered Market", "Enchantment", "1784bbaa-67b1-4bd1-bf77-53da2bfbf7fc", false)
		inPlay := effectstest.BonecrusherGiant(opp.ID)
		effectstest.PushBattlefieldCardWithTimestamp(g, inPlay)
		if err := castGiant(t, g, me, opp, face, "RRR"); (err == nil) != want {
			t.Errorf("casting face %d gave %v, want castable %v", face, err, want)
		}
	}
}
