package testsl

import (
	"testing"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects/effectstest"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// "Return a creature card put into a graveyard this way": an animated Vehicle
// that was destroyed is no creature card (#9117).
func TestSweepsReturnOnlyCreatureCards(t *testing.T) {
	for _, name := range []string{"Necromantic Selection", "Zero Point Ballad"} {
		g := effectstest.NewCatalogGame(t)
		me, opp := g.Seats[0], g.Seats[1]
		core := effectstest.PushTestPermanent(g, opp.ID, game.Card{Name: "Firdoch Core", OracleID: lastHostOracle(t, "Firdoch Core"),
			TypeLine: "Kindred Artifact — Shapeshifter", ManaCost: "{3}"})
		effectstest.AdvanceToMain(t, g)
		effectstest.FloatForTest(g, opp, "CCCC")
		effectstest.B16Activate(t, g, opp.ID, core, 0, game.ActivateAbilityParams{})
		effectstest.PassPriorityAroundTable(t, g)
		if !effectstest.LayeredCard(t, g, core).IsCreature() {
			t.Fatal("setup: the Core is not a creature")
		}
		id := effectstest.PutInHand(me, game.Card{Name: name, TypeLine: "Sorcery", OracleID: lastHostOracle(t, name), Owner: me.ID, Controller: me.ID})
		params := game.CastSpellParams{}
		if name == "Zero Point Ballad" {
			params.XValue = 6
		}
		if err := g.CastSpell(me.ID, id, params); err != nil {
			t.Fatal(err)
		}
		effectstest.PassPriorityAroundTable(t, g)
		if lastHostOn(g, core) || effectstest.LatestChoiceOfKindFor(g, game.PendingChoiceChooseCards, me.ID) != nil {
			t.Errorf("%s returned, or offered, Firdoch Core, which is not a creature card", name)
		}
		if !opp.Graveyard.Contains(core) {
			t.Errorf("%s: the Core is not in its owner's graveyard", name)
		}
	}
}

// "Blood tokens": a Sculpting Steel that copied one is a Blood, not a token.
func TestABloodThatIsNotATokenPaysForNoBloodToken(t *testing.T) {
	for _, tc := range []struct {
		name      string
		ability   int
		n         int
		mana      string
		graveyard bool
	}{
		{"Glass-Cast Heart", 1, 13, "BB", false},
		{"Falkenrath Forebear", 0, 2, "B", true},
		{"Restless Bloodseeker", 0, 2, "", false},
		{"Anje, Maid of Dishonor", 0, 1, "CC", false},
	} {
		for _, token := range []bool{true, false} {
			g := effectstest.NewCatalogGame(t)
			me := g.Seats[0]
			effectstest.AdvanceToMain(t, g)
			var source uuid.UUID
			if tc.graveyard {
				source = effectstest.PushCatalogGraveyardCard(me, tc.name, "Creature — Vampire", lastHostOracle(t, tc.name), 3, 1)
			} else {
				source = effectstest.PushCatalogPermanent(g, me.ID, tc.name, "Artifact Creature — Vampire", lastHostOracle(t, tc.name), false)
			}
			var bloods []uuid.UUID
			for i := range tc.n {
				typeLine := "Token Artifact — Blood"
				if i == 0 && !token {
					typeLine = "Artifact — Blood"
				}
				bloods = append(bloods, effectstest.PushTestPermanent(g, me.ID, game.Card{Name: "Blood", TypeLine: typeLine}))
			}
			effectstest.FloatForTest(g, me, tc.mana)
			err := g.ActivateCatalogAbility(me.ID, source, tc.ability, game.ActivateAbilityParams{SacrificeIDs: bloods, Strict: true})
			if (err == nil) != token {
				t.Errorf("%s, all of them tokens %v: err = %v", tc.name, token, err)
			}
		}
	}
}

// "This creature or another Pirate you control enters": its own arrival counts
// though a Croaking Counterpart copy is a Frog and no Pirate.
func TestCoerciveRecruitersCopyThatIsNoPirateTriggersItself(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me := g.Seats[0]
	recruiter := effectstest.PushCatalogPermanent(g, me.ID, "Coercive Recruiter", "Creature — Orc Pirate", lastHostOracle(t, "Coercive Recruiter"), false)
	effectstest.CastCatalogSpell(t, g, "Croaking Counterpart", "Sorcery", lastHostOracle(t, "Croaking Counterpart"), effectstest.CardRefs(recruiter))
	effectstest.PassPriorityAroundTable(t, g)
	if n := effectstest.CountBattlefieldNamed(g, me.ID, "Coercive Recruiter"); n != 2 {
		t.Fatalf("setup: %d Recruiters", n)
	}
	if effectstest.LatestPickTarget(g, me.ID) == nil {
		t.Error("the Frog copy's own arrival did not trigger")
	}
}

// "Whenever you sacrifice a Blood token": the same Blood that is no token.
func TestSacrificingABloodThatIsNotATokenIsNoTrigger(t *testing.T) {
	for typeLine, want := range map[string]int{"Token Artifact — Blood": 1, "Artifact — Blood": 0} {
		g := effectstest.NewCatalogGame(t)
		me := g.Seats[0]
		effectstest.B12Push(g, me.ID, "Gluttonous Guest", "Creature — Vampire", lastHostOracle(t, "Gluttonous Guest"), 1, 4)
		blood := effectstest.PushTestPermanent(g, me.ID, game.Card{Name: "Blood", TypeLine: typeLine})
		effectstest.AdvanceToMain(t, g)
		life := me.Life
		g.WithWriteLock(func() { _ = g.SacrificePermanentForEffect(blood) })
		effectstest.PassPriorityAroundTable(t, g)
		if got := me.Life - life; got != want {
			t.Errorf("sacrificing %q: gained %d life, want %d", typeLine, got, want)
		}
	}
}
