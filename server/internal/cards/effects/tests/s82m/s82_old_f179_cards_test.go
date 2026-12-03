package testss82m

import (
	"testing"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects/effectstest"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// s82_old_f179_cards_test.go — gap7 batch f179 (#6479). Each test plays the real
// catalog entry and asserts what its text says.

const (
	f179Phyresis = "c67eebac-13b0-47d3-a421-0ac1823771aa"
	f179Gomif    = "865a9402-b175-425d-9761-3964d1eb4bea"
	f179Nevermnd = "d654eb17-816d-45bd-9551-3abc48f38c00"
	f179Fear     = "483c4edb-fcb2-4f47-8ff2-3601499fcbc7"
)

func f179Full(t *testing.T, oracle, name string) {
	t.Helper()
	spec, ok := effects.Lookup(oracle)
	if !ok {
		t.Errorf("%s is not registered", name)
		return
	}
	if spec.Name != name || spec.Completeness != effects.CompletenessFull || len(spec.Caveats) != 0 {
		t.Errorf("%s: name %q, completeness %s, caveats %v", name, spec.Name, spec.Completeness, spec.Caveats)
	}
}

func TestF179CardsAreRegisteredAndWhole(t *testing.T) {
	f179Full(t, f179Phyresis, "Long-Term Phyresis Study")
	f179Full(t, f179Gomif, "Gomif, Fast Racer")
	f179Full(t, f179Nevermnd, "Nevermind")
	f179Full(t, f179Fear, "Fear of Forgetting Names")
}

func TestF179LongTermPhyresisStudyReturnsACreatureThenDraws(t *testing.T) {
	spec, _ := effects.Lookup(f179Phyresis)
	if spec.PoisonTolerance != 1 {
		t.Errorf("poison tolerance %d, want 1", spec.PoisonTolerance)
	}
	g := effectstest.NewCatalogGame(t)
	me := g.Seats[0]
	effectstest.AdvanceToMain(t, g)
	grave := effectstest.AdGraveyardCreature(me, "Dead Bear")
	effectstest.PushLibraryCardForTest(me, game.Card{Name: "Filler", TypeLine: "Sorcery"})
	hand := len(me.Hand.Cards)
	effectstest.EnterFromHand(t, g, me.ID, "Long-Term Phyresis Study", "Enchantment", f179Phyresis)
	effectstest.PassPriorityAroundTable(t, g)
	effectstest.PickCard(t, g, me.ID, grave)
	effectstest.PassPriorityAroundTable(t, g)
	if len(me.Hand.Cards) != hand+2 {
		t.Errorf("hand %d, want %d (the creature card and a draw)", len(me.Hand.Cards), hand+2)
	}
	var back bool
	for _, c := range me.Hand.Cards {
		back = back || c.InstanceID == grave
	}
	if !back {
		t.Error("the creature card did not return to hand")
	}
	var tol int
	g.WithWriteLock(func() { tol = g.PoisonToleranceForEffect(me) })
	if tol != game.PoisonLethal+1 {
		t.Errorf("poison threshold %d, want %d", tol, game.PoisonLethal+1)
	}
}

func TestF179LongTermPhyresisStudyDrawsEvenWithNoCreatureCard(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me := g.Seats[0]
	effectstest.AdvanceToMain(t, g)
	effectstest.PushLibraryCardForTest(me, game.Card{Name: "Filler", TypeLine: "Sorcery"})
	hand := len(me.Hand.Cards)
	effectstest.EnterFromHand(t, g, me.ID, "Long-Term Phyresis Study", "Enchantment", f179Phyresis)
	effectstest.PassPriorityAroundTable(t, g)
	if got := len(me.Hand.Cards) - hand; got != 1 {
		t.Errorf("drew %d cards, want 1", got)
	}
}

func TestF179GomifsSpeedPassesFourAndIsHerPower(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me := g.Seats[0]
	effectstest.AdvanceToMain(t, g)
	g.SetSpeedForTest(me.ID, 4)
	g.SetSpeedForTest(me.ID, 5)
	if got := g.SpeedOf(me.ID); got != 4 {
		t.Fatalf("speed %d without Gomif, want the cap of 4", got)
	}
	gomif := effectstest.B12Push(g, me.ID, "Gomif, Fast Racer", "Legendary Creature — Human Pilot", f179Gomif, 0, 2)
	g.SetSpeedForTest(me.ID, 6)
	if got := g.SpeedOf(me.ID); got != 6 {
		t.Errorf("speed %d with Gomif, want 6", got)
	}
	if !g.HasMaxSpeed(me.ID) {
		t.Error("speed 6 is not max speed")
	}
	if got := effectstest.EffectivePower(t, g, gomif); got != 6 {
		t.Errorf("Gomif's power %d, want her speed 6", got)
	}
	opp := g.Seats[1]
	if opp.Speed != 0 {
		t.Fatalf("opponent speed %d", opp.Speed)
	}
}

func TestF179NevermindSplicedOntoASpellDiscardsThenDraws(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me, opp := g.Seats[0], g.Seats[1]
	effectstest.AdvanceToMain(t, g)
	nev := uuid.New()
	// A card whose Layout is stamped and whose mana cost is empty has no mana cost (CR 202.1b).
	me.Hand.PushTop(game.Card{InstanceID: nev, Name: "Nevermind", TypeLine: "Instant — Arcane", OracleID: f179Nevermnd, Layout: "normal", Owner: me.ID, Controller: me.ID})
	bolt := effectstest.HandCardFull(me, "Lightning Bolt", "Instant", "{R}", effectstest.LightningBoltOracle, []string{"R"})
	junk := effectstest.HandCardFull(me, "Junk", "Sorcery", "{9}", "", nil)
	effectstest.PushLibraryCardForTest(me, game.Card{Name: "Filler", TypeLine: "Sorcery"})
	handBefore := len(me.Hand.Cards)
	if err := g.AddManaForEffect(me.ID, uuid.Nil, "{R}{R}{R}"); err != nil {
		t.Fatal(err)
	}
	if err := g.CastSpell(me.ID, nev, game.CastSpellParams{Strict: true}); err == nil {
		t.Fatal("Nevermind was cast alone: a spell with no mana cost can't be cast by paying it")
	}
	if err := g.CastSpell(me.ID, bolt, game.CastSpellParams{
		Strict: true, Splices: []uuid.UUID{nev},
		Targets: []game.TargetRef{{Kind: game.TargetPlayer, ID: opp.ID}},
	}); err != nil {
		t.Fatalf("cast with Nevermind spliced: %v", err)
	}
	oppLife := opp.Life
	effectstest.PassPriorityAroundTable(t, g)
	effectstest.AnswerDiscard(t, g, me.ID, junk)
	effectstest.PassPriorityAroundTable(t, g)
	if opp.Life != oppLife-3 {
		t.Errorf("the bolt dealt %d, want 3", oppLife-opp.Life)
	}
	for _, c := range me.Hand.Cards {
		if c.InstanceID == junk {
			t.Error("the discarded card is still in hand")
		}
	}
	// The bolt left the hand, the discard left it, the draw entered it; Nevermind stayed.
	if len(me.Hand.Cards) != handBefore-1 {
		t.Errorf("hand %d, want %d (the bolt and the discard left, a card was drawn)", len(me.Hand.Cards), handBefore-1)
	}
	var stayed bool
	for _, c := range me.Hand.Cards {
		stayed = stayed || c.InstanceID == nev
	}
	if !stayed {
		t.Error("Nevermind did not stay in hand (CR 702.47a)")
	}
}

func TestF179FearOfForgettingNamesStripsTheTargetsNameAndProtectsYours(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me, opp := g.Seats[0], g.Seats[1]
	effectstest.AdvanceToMain(t, g)
	victim := effectstest.B12Creature(g, opp.ID, "Their Bear", "Creature — Bear", 2, 2)
	mine := effectstest.B12Creature(g, me.ID, "My Bear", "Creature — Bear", 2, 2)
	effectstest.EnterFromHand(t, g, me.ID, "Fear of Forgetting Names", "Enchantment Creature — Nightmare", f179Fear)
	effectstest.PassPriorityAroundTable(t, g)
	effectstest.PickCard(t, g, me.ID, victim)
	effectstest.PassPriorityAroundTable(t, g)
	name := func(id uuid.UUID) (n string) {
		g.ReadSnapshot(func() {
			for _, c := range g.Battlefield.Cards {
				if c.InstanceID == id {
					n = c.Effective().Name
				}
			}
		})
		return n
	}
	if got := name(victim); got != "" {
		t.Errorf("the target is still named %q", got)
	}
	if got := name(mine); got != "My Bear" {
		t.Errorf("an untargeted creature is named %q", got)
	}
	if !effectstest.HasEffectiveAbility(t, g, mine, game.ProtectionFromNamelessCreatures) {
		t.Error("my creature has no protection from creatures with no names")
	}
	if effectstest.HasEffectiveAbility(t, g, victim, game.ProtectionFromNamelessCreatures) {
		t.Error("an opponent's creature got the protection")
	}
}
