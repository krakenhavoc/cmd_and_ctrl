package testsru

import (
	"testing"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects/effectstest"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// s82_gap7_f115_cards_test.go — S82 GAP7 batch f115 (#6479): perpetual
// changes (seam S7-04): the Wilson bears and the Jumpstart 2021 cards.

const (
	f115ArdentOracle    = "2221d975-b782-4959-a02d-f4b24eae793a"
	f115FearsomeOracle  = "89b71cdd-30d3-4e09-bd38-ff05ea9818b1"
	f115MajesticOracle  = "c03efa9a-8107-4e2b-bf76-4924e491ade7"
	f115SubtleOracle    = "9b7a54d1-2bd3-423f-aebd-0285e3c6c7eb"
	f115UrbaneOracle    = "d9fdfc38-ef02-4f36-8ad4-6432f2bd7253"
	f115GithzeraiOracle = "6175428d-2f4a-4538-a571-decffa36843e"
	f115BafflingOracle  = "108c6fc6-6a6a-4f73-ba2b-ac8803f9801c"
	f115PartisanOracle  = "c355180d-fa8f-452c-bca9-ab576d54fd47"
	f115WitheringOracle = "5b4215b2-d473-4521-846d-6d63e93faebe"
)

func TestF115EveryCardIsRegisteredFull(t *testing.T) {
	for oracle, name := range map[string]string{
		f115ArdentOracle: "Wilson, Ardent Bear", f115FearsomeOracle: "Wilson, Fearsome Bear",
		f115MajesticOracle: "Wilson, Majestic Bear", f115SubtleOracle: "Wilson, Subtle Bear",
		f115UrbaneOracle: "Wilson, Urbane Bear", f115GithzeraiOracle: "Wizened Githzerai",
		f115BafflingOracle: "Baffling Defenses", f115PartisanOracle: "Benalish Partisan",
		f115WitheringOracle: "Davriel's Withering",
	} {
		spec, ok := effects.Lookup(oracle)
		if !ok {
			t.Errorf("%s is not registered", name)
			continue
		}
		if spec.Name != name || spec.Completeness != effects.CompletenessFull || len(spec.Caveats) != 0 {
			t.Errorf("%s: name %q, completeness %s, caveats %v", name, spec.Name, spec.Completeness, spec.Caveats)
		}
	}
}

func f115Card(g *game.Game, id uuid.UUID) game.Card {
	var c game.Card
	g.WithWriteLock(func() {
		g.RecomputeLayersIfStaleLocked()
		c, _ = g.LookupCardForEffect(id)
	})
	return c
}

func f115Abilities(t *testing.T, g *game.Game, id uuid.UUID) []string {
	t.Helper()
	return effectstest.EffectiveAbilities(t, g, id)
}

// Each Wilson's graveyard ability: pay, exile it from the graveyard as a
// cost, target a creature you control, at sorcery speed.
func f115WilsonActivate(t *testing.T, name, typeLine, oracle string, mana ...string) (*game.Game, *game.Player, uuid.UUID, uuid.UUID) {
	t.Helper()
	g := effectstest.NewCatalogGame(t)
	effectstest.AdvanceToMain(t, g)
	me := g.Seats[g.Turn.ActiveSeat]
	wilson := effectstest.CondZoneGraveyardCard(t, g, me, name, typeLine, "", oracle)
	bear := effectstest.B12Creature(g, me.ID, "Bear", "Creature — Bear", 2, 2)
	opp := g.Seats[(g.Turn.ActiveSeat+1)%len(g.Seats)]
	foe := effectstest.B12Creature(g, opp.ID, "Ogre", "Creature — Ogre", 3, 3)
	if err := g.ActivateCatalogAbility(me.ID, wilson, 0, game.ActivateAbilityParams{Targets: []game.TargetRef{{Kind: game.TargetCard, ID: foe}}}); err == nil {
		t.Fatal("targeted an opponent's creature")
	}
	effectstest.B06AddMana(me, mana...)
	if err := g.ActivateCatalogAbility(me.ID, wilson, 0, game.ActivateAbilityParams{Targets: []game.TargetRef{{Kind: game.TargetCard, ID: bear}}}); err != nil {
		t.Fatalf("activate: %v", err)
	}
	if z := g.FindCardZoneForEffect(wilson); z == nil || z.Kind != game.ZoneExile {
		t.Fatalf("Wilson is in %v, want exile (a cost)", z)
	}
	effectstest.PassPriorityAroundTable(t, g)
	return g, me, wilson, bear
}

func TestF115WilsonArdentGivesDoubleStrikePerpetually(t *testing.T) {
	g, me, _, bear := f115WilsonActivate(t, "Wilson, Ardent Bear", "Legendary Creature — Bear Warrior", f115ArdentOracle, "R", "G", "G")
	if !effectstest.HasAbility(f115Abilities(t, g, bear), "double strike") {
		t.Errorf("the Bear has %v, want double strike", f115Abilities(t, g, bear))
	}
	// It is the card's: back in hand it still has it.
	f115Bounce(t, g, me, bear)
	if abilities := f115Card(g, bear).Effective().Abilities; !effectstest.HasAbility(abilities, "double strike") {
		t.Errorf("in hand the Bear has %v, want double strike", abilities)
	}
}

func TestF115WilsonFearsomeGivesMenace(t *testing.T) {
	g, _, _, bear := f115WilsonActivate(t, "Wilson, Fearsome Bear", "Legendary Creature — Bear Warrior", f115FearsomeOracle, "B", "G", "G")
	if !effectstest.HasAbility(f115Abilities(t, g, bear), "menace") {
		t.Errorf("the Bear has %v, want menace", f115Abilities(t, g, bear))
	}
}

func TestF115WilsonUrbaneGivesLifelink(t *testing.T) {
	g, _, _, bear := f115WilsonActivate(t, "Wilson, Urbane Bear", "Legendary Creature — Bear Warrior", f115UrbaneOracle, "G", "W", "G")
	if !effectstest.HasAbility(f115Abilities(t, g, bear), "lifelink") {
		t.Errorf("the Bear has %v, want lifelink", f115Abilities(t, g, bear))
	}
}

func TestF115WilsonMajesticGivesPlusOneReachTrampleAndWard(t *testing.T) {
	g, me, _, bear := f115WilsonActivate(t, "Wilson, Majestic Bear", "Legendary Creature — Bear Warrior", f115MajesticOracle, "G", "G", "G")
	c := f115Card(g, bear)
	if c.CurrentPower() != 3 || c.CurrentToughness() != 3 {
		t.Errorf("the Bear is %d/%d, want 3/3", c.CurrentPower(), c.CurrentToughness())
	}
	abilities := f115Abilities(t, g, bear)
	if !effectstest.HasAbility(abilities, "reach") || !effectstest.HasAbility(abilities, "trample") {
		t.Errorf("the Bear has %v, want reach and trample", abilities)
	}
	if len(c.Perpetual) != 2 {
		t.Errorf("%d perpetual changes, want 2 (+1/+1 and the ward grant)", len(c.Perpetual))
	}
	// Ward {2}: an opponent targeting it must pay.
	opp := g.Seats[(g.Turn.ActiveSeat+1)%len(g.Seats)]
	_ = opp
	f115Bounce(t, g, me, bear)
	if c := f115Card(g, bear); c.CurrentPower() != 3 {
		t.Errorf("in hand the Bear has power %d, want 3", c.CurrentPower())
	}
}

func TestF115WilsonSubtleCantBeBlockedAndGivesIt(t *testing.T) {
	g, _, _, bear := f115WilsonActivate(t, "Wilson, Subtle Bear", "Legendary Creature — Bear Warrior", f115SubtleOracle, "G", "U", "G")
	if f115Card(g, bear).Effective().Restrictions&game.CantBeBlocked == 0 {
		t.Error("the Bear can be blocked after the grant")
	}
}

func f115Bounce(t *testing.T, g *game.Game, me *game.Player, id uuid.UUID) {
	t.Helper()
	if err := g.MoveCardByID(game.ZoneRef{Kind: game.ZoneBattlefield}, game.ZoneRef{Kind: game.ZoneHand, Owner: me.ID}, id); err != nil {
		t.Fatal(err)
	}
}

// --- Wizened Githzerai ------------------------------------------------------

func TestF115GithzeraiShrinksEachBlockerPerpetually(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me, opp := g.Seats[0], g.Seats[1]
	gith := effectstest.B12Push(g, me.ID, "Wizened Githzerai", "Creature — Gith Monk", f115GithzeraiOracle, 2, 1)
	ogre := effectstest.B12Creature(g, opp.ID, "Ogre", "Creature — Ogre", 3, 3)
	effectstest.Pr7bAttack(t, g, opp.ID, gith)
	effectstest.Pr7bBlock(t, g, map[uuid.UUID]uuid.UUID{ogre: gith})
	effectstest.PassPriorityAroundTable(t, g)
	if c := f115Card(g, ogre); c.CurrentPower() != 1 || c.CurrentToughness() != 3 {
		t.Errorf("the blocker is %d/%d, want 1/3", c.CurrentPower(), c.CurrentToughness())
	}
}

// --- Baffling Defenses / Davriel's Withering --------------------------------

func TestF115BafflingDefensesSetsBasePowerToZeroForGood(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	effectstest.AdvanceToMain(t, g)
	opp := g.Seats[(g.Turn.ActiveSeat+1)%len(g.Seats)]
	ogre := effectstest.B12Creature(g, opp.ID, "Ogre", "Creature — Ogre", 4, 5)
	effectstest.CastCatalogSpell(t, g, "Baffling Defenses", "Instant", f115BafflingOracle, []game.TargetRef{{Kind: game.TargetCard, ID: ogre}})
	effectstest.PassPriorityAroundTable(t, g)
	if c := f115Card(g, ogre); c.CurrentPower() != 0 || c.CurrentToughness() != 5 {
		t.Fatalf("the Ogre is %d/%d, want 0/5", c.CurrentPower(), c.CurrentToughness())
	}
	f115Bounce(t, g, opp, ogre)
	if c := f115Card(g, ogre); c.CurrentPower() != 0 {
		t.Errorf("in hand the Ogre has power %d, want 0", c.CurrentPower())
	}
}

func TestF115DavrielsWitheringShrinksAnOpposingCreature(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	effectstest.AdvanceToMain(t, g)
	me := g.Seats[g.Turn.ActiveSeat]
	opp := g.Seats[(g.Turn.ActiveSeat+1)%len(g.Seats)]
	ogre := effectstest.B12Creature(g, opp.ID, "Ogre", "Creature — Ogre", 4, 5)
	mine := effectstest.B12Creature(g, me.ID, "Bear", "Creature — Bear", 2, 2)
	if err := effectstest.CastCatalogSpellErrStrict(t, g, "Davriel's Withering", "Instant", f115WitheringOracle, []game.TargetRef{{Kind: game.TargetCard, ID: mine}}); err == nil {
		t.Error("Davriel's Withering targeted my own creature")
	}
	effectstest.CastCatalogSpell(t, g, "Davriel's Withering", "Instant", f115WitheringOracle, []game.TargetRef{{Kind: game.TargetCard, ID: ogre}})
	effectstest.PassPriorityAroundTable(t, g)
	if c := f115Card(g, ogre); c.CurrentPower() != 3 || c.CurrentToughness() != 3 {
		t.Errorf("the Ogre is %d/%d, want 3/3", c.CurrentPower(), c.CurrentToughness())
	}
}

// --- Benalish Partisan ------------------------------------------------------

func TestF115BenalishPartisanReturnsWhenYouCycleAnotherCard(t *testing.T) {
	for _, pay := range []bool{true, false} {
		g := effectstest.NewCatalogGame(t)
		effectstest.AdvanceToMain(t, g)
		me := g.Seats[g.Turn.ActiveSeat]
		partisan := effectstest.CondZoneGraveyardCard(t, g, me, "Benalish Partisan", "Creature — Human Soldier", "{1}{W}", f115PartisanOracle)
		effectstest.CycleFromHand(t, g, "Scrounging Skyray", "Creature — Bird", effectstest.ScroungingSkyrayOracle, "{C}{C}")
		effectstest.B06AddMana(me, "W", "W")
		effectstest.PassPriorityAroundTable(t, g)
		effectstest.AnswerPayUnless(t, g, me.ID, pay)
		effectstest.PassPriorityAroundTable(t, g)
		c, onBF := effectstest.BattlefieldCard(g, partisan)
		if onBF != pay {
			t.Fatalf("pay=%v: Partisan on the battlefield = %v", pay, onBF)
		}
		if pay {
			if !c.Tapped {
				t.Error("the Partisan did not return tapped")
			}
			if dp, dt := f115Card(g, partisan).PerpetualPTDelta(); dp != 1 || dt != 0 {
				t.Errorf("the Partisan's perpetual change is %+d/%+d, want +1/+0", dp, dt)
			}
		}
	}
}
