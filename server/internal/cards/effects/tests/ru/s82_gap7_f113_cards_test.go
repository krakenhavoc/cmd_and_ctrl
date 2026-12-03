package testsru

import (
	"slices"
	"testing"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects/effectstest"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// s82_gap7_f113_cards_test.go — S82 GAP7 batch f113 (#6479): the Alchemy:
// Baldur's Gate cards built on seam S7-04, perpetual changes.

const (
	f113AloraScoutOracle = "73a2ed6f-6506-4287-9eb0-62269f5b2166"
	f113AloraThiefOracle = "e53b46ab-3705-4f77-8477-b9f90d34526f"
	f113BalorOracle      = "4128793c-fb21-4aa6-810b-1794c1fcc60b"
	f113CravingOracle    = "61373613-9017-49ec-9d41-d076aeeff2c0"
	f113ImmolatorOracle  = "3367fe73-1472-47c8-b5f4-c34164bb397c"
	f113DuskguardOracle  = "d32ada85-3234-424d-8502-8a90521a3361"
	f113GaleOracle       = "e4fa7661-d027-43fa-b8f7-41853306dea1"
	f113HookOracle       = "ac81863b-10fe-44cb-bcd8-d704f89ff836"
)

func TestF113EveryCardIsRegisteredFull(t *testing.T) {
	for oracle, name := range map[string]string{
		f113AloraScoutOracle: "Alora, Cheerful Scout", f113AloraThiefOracle: "Alora, Cheerful Thief",
		f113BalorOracle: "Chaos Balor", f113CravingOracle: "Craving of Yeenoghu",
		f113ImmolatorOracle: "Dragonborn Immolator", f113DuskguardOracle: "Flaming Fist Duskguard",
		f113GaleOracle: "Gale, Storm Conduit", f113HookOracle: "Hook Horror",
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

func f113Card(g *game.Game, id uuid.UUID) (game.Card, bool) {
	var c game.Card
	var ok bool
	g.WithWriteLock(func() {
		g.RecomputeLayersIfStaleLocked()
		c, ok = g.LookupCardForEffect(id)
	})
	return c, ok
}

func f113PT(t *testing.T, g *game.Game, id uuid.UUID) (int, int) {
	t.Helper()
	c, ok := f113Card(g, id)
	if !ok {
		t.Fatalf("card %s is gone", id)
	}
	return c.CurrentPower(), c.CurrentToughness()
}

// --- Alora, Cheerful Scout / Thief ----------------------------------------

func f113AloraAttackAndBounce(t *testing.T, oracle, name string) (g *game.Game, me, opp *game.Player, bear uuid.UUID) {
	t.Helper()
	g = effectstest.NewCatalogGame(t)
	me, opp = g.Seats[0], g.Seats[1]
	effectstest.B12Push(g, me.ID, name, "Legendary Creature — Halfling Rogue", oracle, 4, 4)
	bear = effectstest.PushVanillaCreature(g, me.ID, "Bear", 2, 2)
	effectstest.AdvanceTo(t, g, game.StepDeclareAttackers)
	if err := g.DeclareAttacker(bear, opp.ID); err != nil {
		t.Fatalf("DeclareAttacker: %v", err)
	}
	effectstest.LockInAttacks(t, g)
	effectstest.AnswerPickTarget(t, g, bear)
	effectstest.PassPriorityAroundTable(t, g)
	effectstest.AdvanceToEndStep(t, g)
	effectstest.PassPriorityAroundTable(t, g)
	return g, me, opp, bear
}

// The attacker comes back to hand at the end step and, because it did,
// perpetually gets +1/+1: it is a 3/3 in the hand and on the battlefield.
func TestF113AloraScoutBouncedCreatureGetsPlusOnePlusOnePerpetually(t *testing.T) {
	g, me, _, bear := f113AloraAttackAndBounce(t, f113AloraScoutOracle, "Alora, Cheerful Scout")
	if !me.Hand.Contains(bear) {
		t.Fatal("the Bear did not return to its owner's hand")
	}
	if p, tt := f113PT(t, g, bear); p != 3 || tt != 3 {
		t.Errorf("in hand the Bear is %d/%d, want 3/3", p, tt)
	}
	if err := g.MoveCardByID(game.ZoneRef{Kind: game.ZoneHand, Owner: me.ID}, game.ZoneRef{Kind: game.ZoneBattlefield}, bear); err != nil {
		t.Fatal(err)
	}
	if p, tt := f113PT(t, g, bear); p != 3 || tt != 3 {
		t.Errorf("back on the battlefield the Bear is %d/%d, want 3/3", p, tt)
	}
}

// "If you do": a creature that left the battlefield before the end step is
// not returned and gets nothing.
func TestF113AloraScoutNoChangeWhenItWasNotReturned(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me, opp := g.Seats[0], g.Seats[1]
	effectstest.B12Push(g, me.ID, "Alora, Cheerful Scout", "Legendary Creature — Halfling Rogue", f113AloraScoutOracle, 4, 4)
	bear := effectstest.PushVanillaCreature(g, me.ID, "Bear", 2, 2)
	effectstest.AdvanceTo(t, g, game.StepDeclareAttackers)
	if err := g.DeclareAttacker(bear, opp.ID); err != nil {
		t.Fatal(err)
	}
	effectstest.LockInAttacks(t, g)
	effectstest.AnswerPickTarget(t, g, bear)
	effectstest.PassPriorityAroundTable(t, g)
	effectstest.B18Kill(t, g, bear)
	effectstest.AdvanceToEndStep(t, g)
	effectstest.PassPriorityAroundTable(t, g)
	if c, ok := f113Card(g, bear); ok && (c.CurrentPower() != 2 || c.CurrentToughness() != 2) {
		t.Errorf("the dead Bear is %d/%d, want its printed 2/2", c.CurrentPower(), c.CurrentToughness())
	}
}

// The Thief's rider is a choice of one creature an opponent controls.
func TestF113AloraThiefShrinksAnOpposingCreatureOfYourChoice(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me, opp := g.Seats[0], g.Seats[1]
	ogre := effectstest.B12Creature(g, opp.ID, "Ogre", "Creature — Ogre", 3, 3)
	effectstest.B12Creature(g, opp.ID, "Elf", "Creature — Elf", 1, 1)
	effectstest.B12Push(g, me.ID, "Alora, Cheerful Thief", "Legendary Creature — Halfling Rogue", f113AloraThiefOracle, 4, 4)
	bear := effectstest.PushVanillaCreature(g, me.ID, "Bear", 2, 2)
	effectstest.AdvanceTo(t, g, game.StepDeclareAttackers)
	if err := g.DeclareAttacker(bear, opp.ID); err != nil {
		t.Fatal(err)
	}
	effectstest.LockInAttacks(t, g)
	effectstest.AnswerPickTarget(t, g, bear)
	effectstest.PassPriorityAroundTable(t, g)
	effectstest.AdvanceToEndStep(t, g)
	effectstest.PassPriorityAroundTable(t, g)
	if !me.Hand.Contains(bear) {
		t.Fatal("the Bear did not return to hand")
	}
	pick := effectstest.ChooseCardsChoiceFor(g, me.ID)
	if pick == nil {
		t.Fatal("no creature was offered")
	}
	if len(pick.ChooseCards) != 2 || slices.Contains(pick.ChooseCards, bear) {
		t.Fatalf("offered %v, want the two opposing creatures only", pick.ChooseCards)
	}
	effectstest.AnswerChooseCards(t, g, me.ID, ogre)
	effectstest.PassPriorityAroundTable(t, g)
	if p, tt := f113PT(t, g, ogre); p != 2 || tt != 3 {
		t.Errorf("the Ogre is %d/%d, want 2/3", p, tt)
	}
}

// --- Chaos Balor ------------------------------------------------------------

func TestF113ChaosBalorDiscardSeekAndDamageCreaturesModes(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me := g.Seats[g.Turn.ActiveSeat]
	n := len(g.Seats)
	a, b := g.Seats[(g.Turn.ActiveSeat+1)%n], g.Seats[(g.Turn.ActiveSeat+2)%n]
	effectstest.AdvanceToMain(t, g)
	balor := effectstest.B12Push(g, me.ID, "Chaos Balor", "Creature — Demon", f113BalorOracle, 4, 5)
	for a.Hand.Size() > 0 {
		_, _ = a.Hand.PopTop()
	}
	for i := 0; i < 3; i++ {
		effectstest.HandSorcery(a, "Opp Card", "{R}")
		a.Library.PushTop(game.Card{InstanceID: uuid.New(), Name: "Library Bear", TypeLine: "Creature — Bear", Owner: a.ID, Controller: a.ID})
	}
	a.Library.PushTop(game.Card{InstanceID: uuid.New(), Name: "Library Land", TypeLine: "Basic Land — Forest", Owner: a.ID, Controller: a.ID})
	ogre := effectstest.B12Creature(g, b.ID, "Ogre", "Creature — Ogre", 3, 5)
	effectstest.B18Kill(t, g, balor)
	c := effectstest.ModePickChoiceFor(g, me.ID)
	if c == nil {
		t.Fatal("the trigger did not ask for modes")
	}
	if err := g.ResolveModePick(c.ID, me.ID, []int{0}); err == nil {
		t.Error("one mode was accepted for a choose-two trigger")
	}
	if err := g.ResolveModePick(c.ID, me.ID, []int{0, 2}); err != nil {
		t.Fatalf("ResolveModePick: %v", err)
	}
	if err := effectstest.TmcB7TryPickPlayer(t, g, me.ID, a.ID); err != nil {
		t.Fatalf("first bullet: %v", err)
	}
	if err := effectstest.TmcB7TryPickPlayer(t, g, me.ID, a.ID); err == nil {
		t.Fatal("the second bullet accepted the player the first bullet targets")
	}
	if err := effectstest.TmcB7TryPickPlayer(t, g, me.ID, b.ID); err != nil {
		t.Fatalf("second bullet: %v", err)
	}
	effectstest.PassPriorityAroundTable(t, g)
	if got := a.Hand.Size(); got != 3 {
		t.Errorf("the first player's hand is %d, want 3 (discarded three, sought three)", got)
	}
	for _, h := range a.Hand.Cards {
		if h.IsLand() {
			t.Errorf("seek put a land into the hand: %s", h.Name)
		}
	}
	if got := len(a.Graveyard.Cards); got != 3 {
		t.Errorf("the first player's graveyard holds %d, want the 3 discards", got)
	}
	if p, tt := f113PT(t, g, ogre); p != 5 || tt != 5 {
		t.Errorf("the Ogre is %d/%d, want 5/5 (+2/+0 perpetual) with 2 damage marked", p, tt)
	}
	if got := effectstest.Pr6Marked(g, ogre); got != 2 {
		t.Errorf("the Ogre has %d damage, want 2", got)
	}
}

func TestF113ChaosBalorDamageAndTwoTreasures(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me := g.Seats[g.Turn.ActiveSeat]
	n := len(g.Seats)
	a, b := g.Seats[(g.Turn.ActiveSeat+1)%n], g.Seats[(g.Turn.ActiveSeat+2)%n]
	effectstest.AdvanceToMain(t, g)
	balor := effectstest.B12Push(g, me.ID, "Chaos Balor", "Creature — Demon", f113BalorOracle, 4, 5)
	life := a.Life
	effectstest.B18Kill(t, g, balor)
	c := effectstest.ModePickChoiceFor(g, me.ID)
	if err := g.ResolveModePick(c.ID, me.ID, []int{1, 2}); err != nil {
		t.Fatalf("ResolveModePick: %v", err)
	}
	if err := effectstest.TmcB7TryPickPlayer(t, g, me.ID, a.ID); err != nil {
		t.Fatal(err)
	}
	if err := effectstest.TmcB7TryPickPlayer(t, g, me.ID, b.ID); err != nil {
		t.Fatal(err)
	}
	effectstest.PassPriorityAroundTable(t, g)
	if a.Life != life-2 {
		t.Errorf("the target's life is %d, want %d", a.Life, life-2)
	}
	treasures := 0
	for _, c := range g.Battlefield.Cards {
		if c.Name == "Treasure" && c.Controller == a.ID {
			treasures++
		}
	}
	if treasures != 2 {
		t.Errorf("the target controls %d Treasures, want 2", treasures)
	}
}

// --- Craving of Yeenoghu ---------------------------------------------------

func TestF113CravingOfYeenoghuReturnsWithAPerpetualMinusOneMinusOne(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	effectstest.AdvanceToMain(t, g)
	me := g.Seats[g.Turn.ActiveSeat]
	host := effectstest.B12Creature(g, me.ID, "Bear", "Creature — Bear", 2, 2)
	other := effectstest.B12Creature(g, me.ID, "Elf", "Creature — Elf", 1, 1)
	aura := effectstest.Enchant(t, g, "Craving of Yeenoghu", f113CravingOracle, host)
	if p, tt := f113PT(t, g, host); p != 5 || tt != 4 {
		t.Fatalf("enchanted creature is %d/%d, want 5/4", p, tt)
	}
	if !effectstest.HasAbility(effectstest.EffectiveAbilities(t, g, host), "haste") {
		t.Error("enchanted creature has no haste")
	}
	if err := g.MoveCardByID(game.ZoneRef{Kind: game.ZoneBattlefield}, game.ZoneRef{Kind: game.ZoneGraveyard, Owner: me.ID}, aura); err != nil {
		t.Fatal(err)
	}
	effectstest.B06AddMana(me, "R")
	if err := g.ActivateCatalogAbility(me.ID, aura, 0, game.ActivateAbilityParams{Targets: []game.TargetRef{{Kind: game.TargetCard, ID: other}}}); err != nil {
		t.Fatalf("activate from the graveyard: %v", err)
	}
	effectstest.PassPriorityAroundTable(t, g)
	if !effectstest.AttachedTo(t, g, aura, other) {
		t.Fatal("the Aura did not return attached to the target")
	}
	if p, tt := f113PT(t, g, other); p != 3 || tt != 2 {
		t.Errorf("the creature is %d/%d, want 3/2 (+3/+2, then -1/-1)", p, tt)
	}
	// A second return shrinks it again.
	if err := g.MoveCardByID(game.ZoneRef{Kind: game.ZoneBattlefield}, game.ZoneRef{Kind: game.ZoneGraveyard, Owner: me.ID}, aura); err != nil {
		t.Fatal(err)
	}
	effectstest.B06AddMana(me, "R")
	if err := g.ActivateCatalogAbility(me.ID, aura, 0, game.ActivateAbilityParams{Targets: []game.TargetRef{{Kind: game.TargetCard, ID: host}}}); err != nil {
		t.Fatalf("second activation: %v", err)
	}
	effectstest.PassPriorityAroundTable(t, g)
	if p, tt := f113PT(t, g, host); p != 3 || tt != 2 {
		t.Errorf("the host is %d/%d, want 3/2 (+3/+2, then -2/-2)", p, tt)
	}
}

// --- Dragonborn Immolator --------------------------------------------------

func TestF113DragonbornImmolatorBoonNotesItsPower(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	effectstest.AdvanceToMain(t, g)
	me := g.Seats[g.Turn.ActiveSeat]
	id := effectstest.B12Push(g, me.ID, "Dragonborn Immolator", "Creature — Dragon Shaman", f113ImmolatorOracle, 2, 4)
	effectstest.B18Kill(t, g, id)
	effectstest.PassPriorityAroundTable(t, g)
	boons := f113Boons(me)
	if len(boons) != 1 || boons[0].ChosenNumber != 2 {
		t.Fatalf("boons %v, want one with the noted 2", boons)
	}
	me.Hand.PushTop(game.Card{InstanceID: uuid.New(), Name: "Grizzly Bears", TypeLine: "Creature — Bear", Keywords: []string{"flash"}, ManaCost: "{1}{G}", Power: 2, Toughness: 2, Owner: me.ID, Controller: me.ID})
	spell := me.Hand.Cards[len(me.Hand.Cards)-1].InstanceID
	effectstest.B06AddMana(me, "G", "G")
	if err := g.CastSpell(me.ID, spell, game.CastSpellParams{}); err != nil {
		t.Fatalf("cast: %v", err)
	}
	effectstest.PassPriorityAroundTable(t, g)
	if p, _ := f113PT(t, g, spell); p != 4 {
		t.Errorf("the creature has power %d, want 4", p)
	}
	if len(f113Boons(me)) != 0 {
		t.Error("the boon was not used up")
	}
}

func TestF113DragonbornImmolatorWithNoPowerGivesNoBoon(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	effectstest.AdvanceToMain(t, g)
	me := g.Seats[g.Turn.ActiveSeat]
	id := effectstest.B12Push(g, me.ID, "Dragonborn Immolator", "Creature — Dragon Shaman", f113ImmolatorOracle, 0, 4)
	effectstest.B18Kill(t, g, id)
	effectstest.PassPriorityAroundTable(t, g)
	if len(f113Boons(me)) != 0 {
		t.Error("a boon with no power to note")
	}
}

// --- Flaming Fist Duskguard ------------------------------------------------

func TestF113FlamingFistDuskguardBoonPumpsTheNextCreatureSpellOnly(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	effectstest.AdvanceToMain(t, g)
	me := g.Seats[g.Turn.ActiveSeat]
	effectstest.CastCatalogSpell(t, g, "Flaming Fist Duskguard", "Creature — Dwarf Soldier", f113DuskguardOracle, nil)
	effectstest.PassPriorityAroundTable(t, g)
	effectstest.PassPriorityAroundTable(t, g)
	if len(f113Boons(me)) != 1 {
		t.Fatalf("%d boons, want 1", len(f113Boons(me)))
	}
	cast := func() uuid.UUID {
		me.Hand.PushTop(game.Card{InstanceID: uuid.New(), Name: "Grizzly Bears", TypeLine: "Creature — Bear", Keywords: []string{"flash"}, ManaCost: "{1}{G}", Power: 2, Toughness: 2, Owner: me.ID, Controller: me.ID})
		id := me.Hand.Cards[len(me.Hand.Cards)-1].InstanceID
		effectstest.B06AddMana(me, "G", "G")
		if err := g.CastSpell(me.ID, id, game.CastSpellParams{}); err != nil {
			t.Fatalf("cast: %v", err)
		}
		effectstest.PassPriorityAroundTable(t, g)
		return id
	}
	if p, _ := f113PT(t, g, cast()); p != 3 {
		t.Errorf("the first creature has power %d, want 3", p)
	}
	if p, _ := f113PT(t, g, cast()); p != 2 {
		t.Errorf("the second creature has power %d, want 2", p)
	}
}

// --- Gale, Storm Conduit ---------------------------------------------------

func TestF113GaleGainsAnAnthemPerSpellAndKeepsItInEveryZone(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	effectstest.AdvanceToMain(t, g)
	me := g.Seats[g.Turn.ActiveSeat]
	gale := effectstest.B12Push(g, me.ID, "Gale, Storm Conduit", "Legendary Creature — Human Wizard", f113GaleOracle, 4, 5)
	bear := effectstest.B12Creature(g, me.ID, "Bear", "Creature — Bear", 2, 2)
	for i := 0; i < 2; i++ {
		spell := effectstest.HandSorcery(me, "Test Sorcery", "{R}")
		effectstest.B06AddMana(me, "R")
		if err := g.CastSpell(me.ID, spell, game.CastSpellParams{}); err != nil {
			t.Fatalf("cast: %v", err)
		}
		effectstest.PassPriorityAroundTable(t, g)
	}
	if p, _ := f113PT(t, g, bear); p != 4 {
		t.Errorf("the Bear has power %d, want 4 (two anthems)", p)
	}
	if p, _ := f113PT(t, g, gale); p != 6 {
		t.Errorf("Gale has power %d, want 6 (4 + two anthems)", p)
	}
	// The grants belong to the card: bounced and recast, they remain.
	if err := g.MoveCardByID(game.ZoneRef{Kind: game.ZoneBattlefield}, game.ZoneRef{Kind: game.ZoneHand, Owner: me.ID}, gale); err != nil {
		t.Fatal(err)
	}
	if p, _ := f113PT(t, g, bear); p != 2 {
		t.Errorf("with Gale in hand the Bear has power %d, want 2", p)
	}
	if err := g.MoveCardByID(game.ZoneRef{Kind: game.ZoneHand, Owner: me.ID}, game.ZoneRef{Kind: game.ZoneBattlefield}, gale); err != nil {
		t.Fatal(err)
	}
	if p, _ := f113PT(t, g, bear); p != 4 {
		t.Errorf("with Gale back the Bear has power %d, want 4", p)
	}
	// A creature spell does nothing.
	other := effectstest.B12Creature(g, g.Seats[1].ID, "Ogre", "Creature — Ogre", 3, 3)
	if p, _ := f113PT(t, g, other); p != 3 {
		t.Errorf("an opponent's creature has power %d, want 3", p)
	}
}

// --- Hook Horror -----------------------------------------------------------

func TestF113HookHorrorComesBackSmallerUntilItHasNoToughness(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	effectstest.AdvanceToMain(t, g)
	me := g.Seats[g.Turn.ActiveSeat]
	id := effectstest.PushAnnCatalogCreature(g, me.ID, "Hook Horror", f113HookOracle, 3, 3)
	for want := 2; want >= 1; want-- {
		effectstest.B18Kill(t, g, id)
		effectstest.PassPriorityAroundTable(t, g)
		if _, ok := effectstest.BattlefieldCard(g, id); !ok {
			t.Fatalf("Hook Horror did not return (should be %d/%d)", want, want)
		}
		if p, tt := f113PT(t, g, id); p != want || tt != want {
			t.Fatalf("Hook Horror is %d/%d, want %d/%d", p, tt, want, want)
		}
	}
	effectstest.B18Kill(t, g, id)
	effectstest.PassPriorityAroundTable(t, g)
	if _, ok := effectstest.BattlefieldCard(g, id); ok {
		t.Error("a 0/0 Hook Horror returned to the battlefield")
	}
	if !slices.ContainsFunc(me.Graveyard.Cards, func(c game.Card) bool { return c.InstanceID == id }) {
		t.Error("Hook Horror is not in the graveyard")
	}
}

func f113Boons(p *game.Player) []game.Card {
	if p.Emblems == nil {
		return nil
	}
	return append([]game.Card(nil), p.Emblems.Cards...)
}
