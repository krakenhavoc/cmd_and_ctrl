package testsru

import (
	"testing"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects/effectstest"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// s82_gap5_d081_cards_test.go — Planar Chaos and Time Spiral cards of gap
// batch d081 (#5595, S82). Every test plays the real catalog entry through the
// engine.

const (
	d081AetherMembrane = "5efea57b-937d-46ac-999e-490316e0f820"
	d081BenalishCmdr   = "3a1e85fe-7064-4df7-bc3b-24131cd15d06"
	d081Blightspeaker  = "0d16e52a-a7d0-4850-b49d-99f7978133e4"
	d081BoomBust       = "514fdac0-95f4-4034-b891-283fe0fb6da6"
	d081CauterySliver  = "93a9423c-2b1b-41ce-80f4-157140c684ad"
	d081Chronozoa      = "29ccf76e-dfa3-4144-8ec2-6d56ae0bfa9e"
	d081Circle         = "69658c2c-2c46-4d62-945e-1a5176869b05"
	d081Crovax         = "0cbf6ad8-9bf1-455d-bd74-9c142e17acb0"
	d081DeadGone       = "86790a10-c564-44b7-a177-1e66ab9afe77"
	d081DeadlyGrub     = "093112dd-ebfd-4983-9357-0a9b07e10bb1"
)

func TestD081EveryCardIsRegisteredFull(t *testing.T) {
	for oracle, name := range map[string]string{
		d081AetherMembrane:  "Aether Membrane",
		d081BenalishCmdr:    "Benalish Commander",
		d081Blightspeaker:   "Blightspeaker",
		d081BoomBust:        "Boom",
		d081BoomBust + "#1": "Bust",
		d081CauterySliver:   "Cautery Sliver",
		d081Chronozoa:       "Chronozoa",
		d081Circle:          "Circle of Affliction",
		d081Crovax:          "Crovax, Ascendant Hero",
		d081DeadGone:        "Dead",
		d081DeadGone + "#1": "Gone",
		d081DeadlyGrub:      "Deadly Grub",
	} {
		effectstest.StdRegisteredFull(t, oracle, name)
	}
}

func d081SplitCard(owner uuid.UUID, oracle, left, leftCost, right, rightCost, rightType string) game.Card {
	c := game.Card{
		InstanceID: uuid.New(), OracleID: oracle, Layout: game.LayoutSplit, Owner: owner, Controller: owner,
		Faces: []game.Face{
			{Name: left, TypeLine: rightType, ManaCost: leftCost},
			{Name: right, TypeLine: rightType, ManaCost: rightCost},
		},
	}
	c.SettleImported()
	return c
}

func d081Land(g *game.Game, owner uuid.UUID, name string) uuid.UUID {
	return effectstest.PushTestPermanent(g, owner, game.Card{Name: name, TypeLine: "Basic Land — Forest"})
}

func d081Cast(t *testing.T, g *game.Game, c game.Card, params game.CastSpellParams) {
	t.Helper()
	g.Seats[g.Turn.ActiveSeat].Hand.PushTop(c)
	effectstest.AdvanceToMain(t, g)
	if err := g.CastSpell(g.Seats[g.Turn.ActiveSeat].ID, c.InstanceID, params); err != nil {
		t.Fatalf("cast %s: %v", c.Name, err)
	}
	effectstest.PassPriorityAroundTable(t, g)
}

func d081TimeCounters(g *game.Game, id uuid.UUID) int {
	n := 0
	g.ReadSnapshot(func() {
		for _, c := range g.Battlefield.Cards {
			if c.InstanceID == id {
				n = c.Counters[game.CounterTime]
			}
		}
	})
	return n
}

func d081Named(g *game.Game, name string) []game.Card {
	var out []game.Card
	g.ReadSnapshot(func() {
		for _, c := range g.Battlefield.Cards {
			if c.Name == name {
				out = append(out, c)
			}
		}
	})
	return out
}

func TestD081AetherMembraneReturnsWhatItBlocksAtEndOfCombat(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me, opp := g.Seats[0], g.Seats[1]
	attacker := effectstest.HmlCreature(g, me.ID, "Attacker", "", 1, 5)
	wall := effectstest.B12Push(g, opp.ID, "Aether Membrane", "Creature — Wall", d081AetherMembrane, 0, 5)
	effectstest.AssertKeywords(t, g, wall, "defender", "reach")
	effectstest.DeclareAttack(t, g, opp.ID, attacker)
	effectstest.AdvanceTo(t, g, game.StepDeclareBlockers)
	if err := g.DeclareBlocker(wall, attacker); err != nil {
		t.Fatalf("DeclareBlocker: %v", err)
	}
	effectstest.LockInBlocks(t, g)
	effectstest.PassPriorityAroundTable(t, g)
	if !g.Battlefield.Contains(attacker) {
		t.Fatal("the attacker left before end of combat")
	}
	effectstest.AdvanceTo(t, g, game.StepEndCombat)
	effectstest.PassPriorityAroundTable(t, g)
	if g.Battlefield.Contains(attacker) || !effectstest.HandHasID(me, attacker) {
		t.Error("the blocked creature was not returned to its owner's hand at end of combat")
	}
	if !g.Battlefield.Contains(wall) {
		t.Error("the Membrane left the battlefield")
	}
}

func TestD081BenalishCommanderCountsYourSoldiers(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me, opp := g.Seats[0], g.Seats[1]
	cmdr := effectstest.B12Push(g, me.ID, "Benalish Commander", "Creature — Human Soldier", d081BenalishCmdr, 0, 0)
	if p, th := effectstest.PtOf(t, g, cmdr); p != 1 || th != 1 {
		t.Fatalf("alone it is %d/%d, want 1/1 (it is a Soldier)", p, th)
	}
	effectstest.B12Creature(g, me.ID, "Mine", "Creature — Soldier", 1, 1)
	effectstest.B12Creature(g, me.ID, "Mine Too", "Creature — Human Soldier", 1, 1)
	effectstest.B12Creature(g, me.ID, "Not A Soldier", "Creature — Bear", 2, 2)
	effectstest.B12Creature(g, opp.ID, "Theirs", "Creature — Soldier", 1, 1)
	if p, th := effectstest.PtOf(t, g, cmdr); p != 3 || th != 3 {
		t.Errorf("with two other Soldiers of mine it is %d/%d, want 3/3", p, th)
	}
}

func TestD081BenalishCommanderSuspendsForXAndMakesASoldierPerTimeCounter(t *testing.T) {
	sa := effectstest.SuspendOf(d081BenalishCmdr)
	if sa == nil || !sa.CountersFromX || sa.Cost != "{X}{W}{W}" {
		t.Fatalf("suspend offer %+v, want Suspend X—{X}{W}{W}", sa)
	}
	g := effectstest.NewCatalogGame(t)
	me := g.Seats[0]
	effectstest.AdvanceToMain(t, g)
	id := effectstest.HandCardFull(me, "Benalish Commander", "Creature — Human Soldier", "{3}{W}", d081BenalishCmdr, []string{"W"})
	effectstest.FloatMana(t, g, me, "{W}{W}{W}{W}")
	if err := g.PerformSpecialAction(me.ID, id, game.SpecialActionSuspend, game.SpecialActionParams{Strict: true}); err == nil {
		t.Error("suspend for X=0 was accepted")
	}
	if err := g.PerformSpecialAction(me.ID, id, game.SpecialActionSuspend, game.SpecialActionParams{Strict: true, XValue: 2}); err != nil {
		t.Fatalf("suspend for X=2: %v", err)
	}
	if n := effectstest.CounterCountInExile(g, id, game.CounterTime); n != 2 {
		t.Fatalf("time counters = %d, want 2", n)
	}
	effectstest.CrRemove(t, g, id, game.CounterTime, 1)
	effectstest.PassPriorityAroundTable(t, g)
	if got := len(d081Named(g, "Soldier")); got != 1 {
		t.Errorf("%d Soldier tokens after one time counter was removed, want 1", got)
	}
}

func TestD081BlightspeakerDrainsAndFetchesARebel(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me, opp := g.Seats[0], g.Seats[1]
	effectstest.AdvanceToMain(t, g)
	speaker := effectstest.PushCatalogPermanent(g, me.ID, "Blightspeaker", "Creature — Human Rebel Cleric", d081Blightspeaker, false)
	life := opp.Life
	effectstest.ApaActivate(t, g, me, speaker, 0, game.ActivateAbilityParams{Targets: effectstest.PlayerRefs(opp.ID)})
	effectstest.PassPriorityAroundTable(t, g)
	if opp.Life != life-1 {
		t.Errorf("life %d, want %d", opp.Life, life-1)
	}
	effectstest.Untap(g, speaker)
	effectstest.SeedSearchLibrary(me,
		game.Card{Name: "Small Rebel", TypeLine: "Creature — Human Rebel", ManaCost: "{2}{W}"},
		game.Card{Name: "Big Rebel", TypeLine: "Creature — Human Rebel", ManaCost: "{3}{W}"},
		game.Card{Name: "Not A Rebel", TypeLine: "Creature — Human Soldier", ManaCost: "{W}"},
	)
	effectstest.ApaMana(me, "C", "C", "C")
	if err := g.ActivateCatalogAbility(me.ID, speaker, 1, game.ActivateAbilityParams{Strict: true}); err == nil {
		t.Fatal("activated for {3} instead of {4}")
	}
	effectstest.ApaMana(me, "C")
	effectstest.ApaActivate(t, g, me, speaker, 1, game.ActivateAbilityParams{})
	effectstest.PassPriorityAroundTable(t, g)
	c := effectstest.SearchChoiceFor(g, me.ID)
	if c == nil {
		t.Fatal("the search names a quality, so it asks")
	}
	for _, name := range []string{"Big Rebel", "Not A Rebel"} {
		if effectstest.SearchOptionNamed(g, c, name) != uuid.Nil {
			t.Errorf("%s was offered", name)
		}
	}
	effectstest.AnswerSearchNamed(t, g, me.ID, "Small Rebel")
	if effectstest.FindBattlefieldByName(g, "Small Rebel") == uuid.Nil {
		t.Error("the Rebel with mana value 3 did not enter the battlefield")
	}
}

func TestD081BoomDestroysOneLandOfEachSide(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me, opp := g.Seats[0], g.Seats[1]
	mine, mine2 := d081Land(g, me.ID, "My Land"), d081Land(g, me.ID, "My Other Land")
	theirs := d081Land(g, opp.ID, "Their Land")
	c := d081SplitCard(me.ID, d081BoomBust, "Boom", "{1}{R}", "Bust", "{5}{R}", "Sorcery")
	if err := effectstest.CastCatalogSpellErr(t, g, "Boom", "Sorcery", d081BoomBust, effectstest.CardRefs(theirs, mine)); err == nil {
		t.Error("the land I don't control was accepted for the first clause")
	}
	d081Cast(t, g, c, game.CastSpellParams{Targets: effectstest.CardRefs(mine, theirs)})
	if g.Battlefield.Contains(mine) || g.Battlefield.Contains(theirs) {
		t.Error("Boom left a targeted land on the battlefield")
	}
	if !g.Battlefield.Contains(mine2) {
		t.Error("Boom destroyed a land it did not target")
	}
}

func TestD081BustDestroysEveryLand(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me, opp := g.Seats[0], g.Seats[1]
	a, b := d081Land(g, me.ID, "My Land"), d081Land(g, opp.ID, "Their Land")
	bear := effectstest.B12Creature(g, me.ID, "Bear", "Creature — Bear", 2, 2)
	c := d081SplitCard(me.ID, d081BoomBust, "Boom", "{1}{R}", "Bust", "{5}{R}", "Sorcery")
	d081Cast(t, g, c, game.CastSpellParams{Face: 1})
	if g.Battlefield.Contains(a) || g.Battlefield.Contains(b) {
		t.Error("Bust left a land on the battlefield")
	}
	if !g.Battlefield.Contains(bear) {
		t.Error("Bust destroyed a creature")
	}
}

func TestD081DeadDealsTwoAndGoneBouncesOnlyOpposingCreatures(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me, opp := g.Seats[0], g.Seats[1]
	victim := effectstest.B12Creature(g, opp.ID, "Victim", "Creature — Bear", 2, 2)
	c := d081SplitCard(me.ID, d081DeadGone, "Dead", "{R}", "Gone", "{2}{R}", "Instant")
	d081Cast(t, g, c, game.CastSpellParams{Targets: effectstest.CardRefs(victim)})
	if g.Battlefield.Contains(victim) {
		t.Error("Dead did not kill a 2/2")
	}

	g = effectstest.NewCatalogGame(t)
	me, opp = g.Seats[0], g.Seats[1]
	mine := effectstest.B12Creature(g, me.ID, "Mine", "Creature — Bear", 2, 2)
	theirs := effectstest.B12Creature(g, opp.ID, "Theirs", "Creature — Bear", 2, 2)
	c = d081SplitCard(me.ID, d081DeadGone, "Dead", "{R}", "Gone", "{2}{R}", "Instant")
	me.Hand.PushTop(c)
	effectstest.AdvanceToMain(t, g)
	if err := g.CastSpell(me.ID, c.InstanceID, game.CastSpellParams{Face: 1, Strict: true, Targets: effectstest.CardRefs(mine)}); err == nil {
		t.Fatal("Gone accepted a creature I control")
	}
	if err := g.CastSpell(me.ID, c.InstanceID, game.CastSpellParams{Face: 1, Targets: effectstest.CardRefs(theirs)}); err != nil {
		t.Fatalf("cast Gone: %v", err)
	}
	effectstest.PassPriorityAroundTable(t, g)
	if g.Battlefield.Contains(theirs) || !effectstest.HandHasID(opp, theirs) {
		t.Error("Gone did not return the creature to its owner's hand")
	}
}

func TestD081CauterySliverGrantsBothAbilitiesToEverySliver(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me, opp := g.Seats[0], g.Seats[1]
	effectstest.B12Push(g, me.ID, "Cautery Sliver", "Creature — Sliver", d081CauterySliver, 2, 2)
	mine := effectstest.B12Creature(g, me.ID, "My Sliver", "Creature — Sliver", 1, 1)
	theirs := effectstest.B12Creature(g, opp.ID, "Their Sliver", "Creature — Sliver", 1, 1)
	bear := effectstest.B12Creature(g, me.ID, "Bear", "Creature — Bear", 2, 2)
	effectstest.AdvanceToMain(t, g)
	if err := effectstest.RavB2Activate(t, g, me.ID, bear, 0, game.ActivateAbilityParams{Targets: effectstest.PlayerRefs(opp.ID)}, "C"); err == nil {
		t.Fatal("a non-Sliver had the ability")
	}
	life := opp.Life
	effectstest.RavB2MustActivate(t, g, me.ID, mine, 0, game.ActivateAbilityParams{Targets: effectstest.PlayerRefs(opp.ID)}, "C")
	effectstest.PassPriorityAroundTable(t, g)
	if opp.Life != life-1 || g.Battlefield.Contains(mine) {
		t.Errorf("damage ability: life %d -> %d, Sliver on battlefield %v", life, opp.Life, g.Battlefield.Contains(mine))
	}
	// The opponent's Sliver has both abilities too.
	myLife := me.Life
	effectstest.RavB2MustActivate(t, g, opp.ID, theirs, 0, game.ActivateAbilityParams{Targets: effectstest.PlayerRefs(me.ID)}, "C")
	effectstest.PassPriorityAroundTable(t, g)
	if me.Life != myLife-1 {
		t.Errorf("the opponent's Sliver: life %d -> %d, want 1 damage", myLife, me.Life)
	}
}

func TestD081CauterySliverPreventsTheNextDamageToAPlayerOrSliver(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me, opp := g.Seats[0], g.Seats[1]
	effectstest.B12Push(g, me.ID, "Cautery Sliver", "Creature — Sliver", d081CauterySliver, 2, 2)
	spare := effectstest.B12Creature(g, me.ID, "Spare Sliver", "Creature — Sliver", 1, 1)
	pinger := effectstest.B12Creature(g, opp.ID, "Pinger", "Creature — Bear", 1, 1)
	bear := effectstest.B12Creature(g, me.ID, "Bear", "Creature — Bear", 2, 2)
	effectstest.AdvanceToMain(t, g)
	if err := effectstest.RavB2Activate(t, g, me.ID, spare, 1, game.ActivateAbilityParams{Targets: effectstest.CardRefs(bear)}, "C"); err == nil {
		t.Fatal("the prevention accepted a non-Sliver creature")
	}
	effectstest.RavB2MustActivate(t, g, me.ID, spare, 1, game.ActivateAbilityParams{Targets: effectstest.PlayerRefs(me.ID)}, "C")
	effectstest.PassPriorityAroundTable(t, g)
	life := me.Life
	g.WithWriteLock(func() { _ = g.DealDamageToPlayerForEffect(pinger, me.ID, 3) })
	if me.Life != life-2 {
		t.Errorf("life %d -> %d after 3 damage with 1 prevented, want 2 lost", life, me.Life)
	}
}

func TestD081ChronozoaCopiesItselfTwiceWhenItVanishes(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	zoa := effectstest.B38CastCreature(t, g, "Chronozoa", "Creature — Illusion", d081Chronozoa, 3, 3)
	if got := d081TimeCounters(g, zoa); got != 3 {
		t.Fatalf("%d time counters on entering, want 3", got)
	}
	effectstest.CrRemove(t, g, zoa, game.CounterTime, 3)
	effectstest.PassPriorityAroundTable(t, g)
	effectstest.PassPriorityAroundTable(t, g)
	zoas := d081Named(g, "Chronozoa")
	if len(zoas) != 2 {
		t.Fatalf("%d Chronozoa on the battlefield after it vanished, want its two token copies", len(zoas))
	}
	for _, c := range zoas {
		if c.InstanceID == zoa || !effects.IsToken(c) {
			t.Errorf("%v is not a new token", c.InstanceID)
		}
		if got := d081TimeCounters(g, c.InstanceID); got != 3 {
			t.Errorf("a copy has %d time counters, want its own 3", got)
		}
	}
}

func TestD081ChronozoaThatDiesWithTimeCountersMakesNothing(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	zoa := effectstest.B38CastCreature(t, g, "Chronozoa", "Creature — Illusion", d081Chronozoa, 3, 3)
	effectstest.B27Kill(g, zoa)
	g.RunStateChecksForTest()
	effectstest.PassPriorityAroundTable(t, g)
	if got := len(d081Named(g, "Chronozoa")); got != 0 {
		t.Errorf("%d Chronozoa on the battlefield after it died with time counters, want 0", got)
	}
}

func TestD081DeadlyGrubLeavesASixOneInsectWithShroud(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	grub := effectstest.B38CastCreature(t, g, "Deadly Grub", "Creature — Insect", d081DeadlyGrub, 3, 1)
	if got := d081TimeCounters(g, grub); got != 3 {
		t.Fatalf("%d time counters on entering, want 3", got)
	}
	// Dying with counters left makes nothing.
	other := effectstest.B38CastCreature(t, g, "Deadly Grub", "Creature — Insect", d081DeadlyGrub, 3, 1)
	effectstest.B27Kill(g, other)
	g.RunStateChecksForTest()
	effectstest.PassPriorityAroundTable(t, g)
	if got := len(d081Named(g, "Insect")); got != 0 {
		t.Fatalf("%d Insect tokens after a Grub died with counters, want 0", got)
	}
	effectstest.CrRemove(t, g, grub, game.CounterTime, 3)
	effectstest.PassPriorityAroundTable(t, g)
	effectstest.PassPriorityAroundTable(t, g)
	insects := d081Named(g, "Insect")
	if len(insects) != 1 {
		t.Fatalf("%d Insect tokens after the Grub vanished, want 1", len(insects))
	}
	id := insects[0].InstanceID
	if p, th := effectstest.PtOf(t, g, id); p != 6 || th != 1 {
		t.Errorf("the token is %d/%d, want 6/1", p, th)
	}
	if !effectstest.HasKeywordOf(g, id, "shroud") {
		t.Error("the token has no shroud")
	}
}

func TestD081CrovaxAnthemsAndReturn(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me, opp := g.Seats[0], g.Seats[1]
	crovax := effectstest.PushTestPermanent(g, me.ID, game.Card{Name: "Crovax, Ascendant Hero", TypeLine: "Legendary Creature — Human Noble", OracleID: d081Crovax, Power: 4, Toughness: 4, Colors: []string{"W"}})
	whiteC := effectstest.PushTestPermanent(g, opp.ID, game.Card{Name: "White", TypeLine: "Creature — Soldier", Power: 2, Toughness: 2, Colors: []string{"W"}})
	redC := effectstest.PushTestPermanent(g, me.ID, game.Card{Name: "Red", TypeLine: "Creature — Goblin", Power: 2, Toughness: 2, Colors: []string{"R"}})
	if p, th := effectstest.PtOf(t, g, crovax); p != 4 || th != 4 {
		t.Errorf("Crovax is %d/%d, want 4/4 (white, and not 'other')", p, th)
	}
	if p, th := effectstest.PtOf(t, g, whiteC); p != 3 || th != 3 {
		t.Errorf("a white creature is %d/%d, want 3/3", p, th)
	}
	if p, th := effectstest.PtOf(t, g, redC); p != 1 || th != 1 {
		t.Errorf("a red creature is %d/%d, want 1/1", p, th)
	}
	life := me.Life
	effectstest.AdvanceToMain(t, g)
	if err := g.ActivateCatalogAbility(me.ID, crovax, 0, game.ActivateAbilityParams{Strict: true}); err != nil {
		t.Fatalf("activate: %v", err)
	}
	effectstest.PassPriorityAroundTable(t, g)
	if me.Life != life-2 || g.Battlefield.Contains(crovax) || !effectstest.HandHasID(me, crovax) {
		t.Errorf("life %d (was %d), on battlefield %v: Crovax did not return for 2 life", me.Life, life, g.Battlefield.Contains(crovax))
	}
}

func TestD081CircleOfAfflictionDrainsWhenAChosenColorSourceHurtsYou(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me, opp := g.Seats[0], g.Seats[1]
	effectstest.AdvanceToMain(t, g)
	effectstest.PushChosenColorPermanent(t, g, me.ID, "Circle of Affliction", "Enchantment", d081Circle, "R")
	red := effectstest.PushTestPermanent(g, opp.ID, game.Card{Name: "Red Pinger", TypeLine: "Creature — Goblin", Power: 1, Toughness: 1, Colors: []string{"R"}})
	green := effectstest.PushTestPermanent(g, opp.ID, game.Card{Name: "Green Pinger", TypeLine: "Creature — Elf", Power: 1, Toughness: 1, Colors: []string{"G"}})
	myLife, oppLife := me.Life, opp.Life

	// A green source is not the chosen colour.
	g.WithWriteLock(func() { _ = g.DealDamageToPlayerForEffect(green, me.ID, 1) })
	effectstest.PassPriorityAroundTable(t, g)
	if effectstest.LatestPickTarget(g, me.ID) != nil || effectstest.HasPayUnlessFor(g, me.ID) {
		t.Fatal("a source of another colour triggered it")
	}

	// A red one is: pay {1}, the target loses 1 and you gain 1.
	g.WithWriteLock(func() { _ = g.DealDamageToPlayerForEffect(red, me.ID, 2) })
	effectstest.B04WaitForPick(t, g, me.ID)
	effectstest.PickTriggerTargetPlayer(t, g, me.ID, opp.ID)
	effectstest.PassPriorityAroundTable(t, g)
	effectstest.B06AddMana(me, "C")
	effectstest.AnswerPayUnless(t, g, me.ID, true)
	if opp.Life != oppLife-1 || me.Life != myLife-3+1 {
		t.Errorf("you %d (was %d), they %d (was %d): want you -3+1, they -1", me.Life, myLife, opp.Life, oppLife)
	}

	// Declined: nothing more.
	g.WithWriteLock(func() { _ = g.DealDamageToPlayerForEffect(red, me.ID, 1) })
	effectstest.B04WaitForPick(t, g, me.ID)
	effectstest.PickTriggerTargetPlayer(t, g, me.ID, opp.ID)
	effectstest.PassPriorityAroundTable(t, g)
	effectstest.AnswerPayUnless(t, g, me.ID, false)
	if opp.Life != oppLife-1 {
		t.Errorf("a declined payment cost them life: %d, want %d", opp.Life, oppLife-1)
	}
}
