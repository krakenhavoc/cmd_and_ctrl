package testss82m

import (
	"testing"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects/effectstest"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// s82_old_d085_test.go — Planar Chaos gap batch d085 (#5595): each test plays
// the real catalog entry through the real cast, activation and trigger paths.

const (
	d085Sulfur     = "60e6a140-c7fb-4fbe-bd74-6bbb925080e7"
	d085Tidewalker = "3cc857b4-3cc7-44d5-9c51-ef819d1289c6"
	d085Timebender = "efa3e524-1591-4036-81ec-74199cee25aa"
	d085Timecraft  = "57939644-6f9a-4653-920b-f2d28559a9ca"
	d085Torchling  = "769748a8-d861-46f9-8fcd-18c3f0585bd6"
	d085Urge       = "f44f2d2d-7899-4cf4-baf0-64d5bef60006"
	d085Oddity     = "5297c493-59ec-43e9-9980-8ae03e3264d8"
	d085Vitaspore  = "8940f80b-9c8d-48c0-97c0-c18d77797911"
	d085Gargoyle   = "1a1a6548-26ef-49f4-9e6d-b98bea1bd149"
)

func TestD085CardsAreRegisteredFull(t *testing.T) {
	for oracle, name := range map[string]string{
		d085Sulfur: "Sulfur Elemental", d085Tidewalker: "Tidewalker", d085Timebender: "Timebender",
		d085Timecraft: "Timecrafting", d085Torchling: "Torchling", d085Urge: "Treacherous Urge",
		d085Oddity: "Veiling Oddity", d085Vitaspore: "Vitaspore Thallid", d085Gargoyle: "Voidstone Gargoyle",
	} {
		effectstest.StdRegisteredFull(t, oracle, name)
	}
}

func d085PT(t *testing.T, g *game.Game, id uuid.UUID, p, tough int) {
	t.Helper()
	gp, gt := effectstest.EffectivePTOf(t, g, id)
	if gp != p || gt != tough {
		t.Errorf("P/T = %d/%d, want %d/%d", gp, gt, p, tough)
	}
}

func d085SetTimeCounters(g *game.Game, id uuid.UUID, n int) {
	g.WithWriteLock(func() { effectstest.FindBattlefieldCardForTest(g, id).Counters = map[string]int{game.CounterTime: n} })
}

// --- Sulfur Elemental ---

func TestD085SulfurElementalShrinksWhiteCreaturesOnly(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me, opp := g.Seats[0], g.Seats[1]
	effectstest.AdvanceToMain(t, g)
	elem := effectstest.ApaPush(g, me.ID, me.ID, game.Card{Name: "Sulfur Elemental", OracleID: d085Sulfur, TypeLine: "Creature — Elemental",
		Power: 3, Toughness: 2, Colors: []string{"R"}, Keywords: []string{"flash", "split second"}})
	white := effectstest.ApaPush(g, opp.ID, opp.ID, game.Card{Name: "Knight", TypeLine: "Creature — Knight", Power: 2, Toughness: 2, Colors: []string{"W"}})
	green := effectstest.ApaPush(g, opp.ID, opp.ID, game.Card{Name: "Bear", TypeLine: "Creature — Bear", Power: 2, Toughness: 2, Colors: []string{"G"}})
	mine := effectstest.ApaPush(g, me.ID, me.ID, game.Card{Name: "Squire", TypeLine: "Creature — Human", Power: 1, Toughness: 2, Colors: []string{"W"}})
	d085PT(t, g, white, 3, 1)
	d085PT(t, g, green, 2, 2)
	d085PT(t, g, mine, 2, 1)
	d085PT(t, g, elem, 3, 2)
	spec, _ := effects.Lookup(d085Sulfur)
	if len(spec.PrintedKeywords) != 2 {
		t.Errorf("printed keywords = %v, want flash and split second", spec.PrintedKeywords)
	}
}

// --- Tidewalker ---

func TestD085TidewalkerEntersWithACounterPerIslandAndVanishes(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me := g.Seats[g.Turn.ActiveSeat]
	effectstest.AdvanceToMain(t, g)
	effectstest.ApaPush(g, me.ID, me.ID, game.Card{Name: "Island", TypeLine: "Basic Land — Island"})
	effectstest.ApaPush(g, me.ID, me.ID, game.Card{Name: "Island", TypeLine: "Basic Land — Island"})
	effectstest.ApaPush(g, me.ID, me.ID, game.Card{Name: "Mountain", TypeLine: "Basic Land — Mountain"})
	effectstest.FillPoolColored(me, "U", 3)
	id := effectstest.CastFromHandForTest(t, g, me, "Tidewalker", "Creature — Elemental", "{2}{U}", d085Tidewalker, game.CastSpellParams{Strict: true})
	effectstest.PassPriorityAroundTable(t, g)
	if got := effectstest.CounterCount(g, id, game.CounterTime); got != 2 {
		t.Fatalf("Tidewalker has %d time counters, want 2 (one per Island)", got)
	}
	d085PT(t, g, id, 2, 2)
	seat := g.Turn.ActiveSeat
	effectstest.AdvanceTo(t, g, game.StepPrecombatMain)
	effectstest.AdvanceToUpkeepOf(t, g, seat)
	effectstest.PassPriorityAroundTable(t, g)
	if got := effectstest.CounterCount(g, id, game.CounterTime); got != 1 {
		t.Fatalf("after an upkeep Tidewalker has %d counters, want 1", got)
	}
	d085PT(t, g, id, 1, 1)
	effectstest.AdvanceTo(t, g, game.StepPrecombatMain)
	effectstest.AdvanceToUpkeepOf(t, g, seat)
	effectstest.PassPriorityAroundTable(t, g)
	effectstest.PassPriorityAroundTable(t, g)
	if _, ok := effectstest.BattlefieldCard(g, id); ok {
		t.Error("Tidewalker survived losing its last time counter")
	}
}

// --- Timebender ---

func d085MakeTimebender(t *testing.T) (*game.Game, *game.Player, uuid.UUID) {
	t.Helper()
	g := effectstest.NewCatalogGame(t)
	me := g.Seats[g.Turn.ActiveSeat]
	effectstest.AdvanceToMain(t, g)
	g.WithWriteLock(func() { me.Hand.Cards = nil })
	id := effectstest.RfdHandCard(me, "Timebender", "Creature — Human Wizard", "{U}", d085Timebender, 1, 1)
	effectstest.FloatMana(t, g, me, "{C}{C}{C}")
	if err := g.CastSpell(me.ID, id, game.CastSpellParams{AlternativeCost: "morph", Strict: true}); err != nil {
		t.Fatalf("cast face down: %v", err)
	}
	effectstest.PassPriorityAroundTable(t, g)
	if c, ok := effectstest.BattlefieldCard(g, id); !ok || !c.FaceDown {
		t.Fatal("the face-down Timebender is not on the battlefield")
	}
	return g, me, id
}

func d085TurnUpAndPick(t *testing.T, g *game.Game, me *game.Player, id uuid.UUID, mode int, target uuid.UUID) {
	t.Helper()
	effectstest.FloatMana(t, g, me, "{U}")
	if err := g.PerformSpecialAction(me.ID, id, game.SpecialActionTurnFaceUp, game.SpecialActionParams{Strict: true}); err != nil {
		t.Fatalf("turn face up: %v", err)
	}
	effectstest.ChooseModeNow(t, g, me.ID, []int{0, 1}, mode)
	p := effectstest.PassUntilPickTarget(t, g, me.ID)
	if p == nil {
		t.Fatal("no target prompt for Timebender's trigger")
	}
	if err := g.ResolvePickTargets(p.ID, me.ID, effectstest.CardRefs(target)); err != nil {
		t.Fatalf("ResolvePickTargets: %v", err)
	}
	effectstest.PassPriorityAroundTable(t, g)
}

func TestD085TimebenderRemovesTwoTimeCountersWhenTurnedUp(t *testing.T) {
	g, me, id := d085MakeTimebender(t)
	rock := effectstest.ApaPush(g, me.ID, me.ID, game.Card{Name: "Hourglass", TypeLine: "Artifact"})
	d085SetTimeCounters(g, rock, 3)
	d085TurnUpAndPick(t, g, me, id, 0, rock)
	if got := effectstest.CounterCount(g, rock, game.CounterTime); got != 1 {
		t.Errorf("the target has %d time counters, want 1", got)
	}
}

func TestD085TimebenderPutsTwoTimeCountersOnAPermanentThatHasOne(t *testing.T) {
	g, me, id := d085MakeTimebender(t)
	rock := effectstest.ApaPush(g, me.ID, me.ID, game.Card{Name: "Hourglass", TypeLine: "Artifact"})
	d085SetTimeCounters(g, rock, 1)
	d085TurnUpAndPick(t, g, me, id, 1, rock)
	if got := effectstest.CounterCount(g, rock, game.CounterTime); got != 3 {
		t.Errorf("the target has %d time counters, want 3", got)
	}
}

// --- Timecrafting ---

func TestD085TimecraftingRemovesXAndPutsX(t *testing.T) {
	for _, tc := range []struct{ mode, start, want int }{{0, 4, 1}, {0, 2, 0}, {1, 1, 4}} {
		g := effectstest.NewCatalogGame(t)
		me := g.Seats[g.Turn.ActiveSeat]
		effectstest.AdvanceToMain(t, g)
		rock := effectstest.ApaPush(g, me.ID, me.ID, game.Card{Name: "Hourglass", TypeLine: "Artifact"})
		d085SetTimeCounters(g, rock, tc.start)
		effectstest.FillPoolColored(me, "R", 4)
		id := effectstest.HandCardForTest(me, "Timecrafting", "Instant", d085Timecraft)
		if err := g.CastSpell(me.ID, id, game.CastSpellParams{Strict: true, XValue: 3, Modes: []int{tc.mode},
			Targets: []game.TargetRef{effectstest.ModeRef(game.TargetCard, rock, 0, 0)}}); err != nil {
			t.Fatalf("mode %d: cast: %v", tc.mode, err)
		}
		effectstest.PassUntilSpellResolves(t, g)
		if got := effectstest.CounterCount(g, rock, game.CounterTime); got != tc.want {
			t.Errorf("mode %d from %d: %d time counters, want %d", tc.mode, tc.start, got, tc.want)
		}
	}
}

func TestD085TimecraftingPutModeNeedsAPermanentWithATimeCounter(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me := g.Seats[g.Turn.ActiveSeat]
	effectstest.AdvanceToMain(t, g)
	rock := effectstest.ApaPush(g, me.ID, me.ID, game.Card{Name: "Rock", TypeLine: "Artifact"})
	effectstest.FillPoolColored(me, "R", 3)
	id := effectstest.HandCardForTest(me, "Timecrafting", "Instant", d085Timecraft)
	if err := g.CastSpell(me.ID, id, game.CastSpellParams{Strict: true, XValue: 2, Modes: []int{1},
		Targets: []game.TargetRef{effectstest.ModeRef(game.TargetCard, rock, 0, 0)}}); err == nil {
		t.Error("a permanent with no time counter was a legal target of the put mode")
	}
}

// --- Torchling ---

func d085MakeTorchling(g *game.Game, owner uuid.UUID) uuid.UUID {
	return effectstest.ApaPush(g, owner, owner, game.Card{Name: "Torchling", OracleID: d085Torchling, TypeLine: "Creature — Shapeshifter", Power: 3, Toughness: 3})
}

func TestD085TorchlingUntapsAndPumpsBothWays(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me := g.Seats[0]
	effectstest.AdvanceToMain(t, g)
	id := d085MakeTorchling(g, me.ID)
	g.WithWriteLock(func() { effectstest.FindBattlefieldCardForTest(g, id).Tapped = true })
	effectstest.RavB2MustActivate(t, g, me.ID, id, 0, game.ActivateAbilityParams{}, "R")
	if effectstest.ApaLive(g, id).Tapped {
		t.Error("{R}: Untap this creature left it tapped")
	}
	effectstest.RavB2MustActivate(t, g, me.ID, id, 3, game.ActivateAbilityParams{}, "C")
	d085PT(t, g, id, 4, 2)
	effectstest.RavB2MustActivate(t, g, me.ID, id, 4, game.ActivateAbilityParams{}, "C")
	d085PT(t, g, id, 3, 3)
}

func TestD085TorchlingForcesAChosenCreatureToBlockIt(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me, opp := g.Seats[0], g.Seats[1]
	effectstest.AdvanceToMain(t, g)
	id := d085MakeTorchling(g, me.ID)
	bear := effectstest.B12Creature(g, opp.ID, "Bear", "Creature — Bear", 2, 2)
	other := effectstest.B12Creature(g, opp.ID, "Ox", "Creature — Ox", 2, 2)
	effectstest.RavB2MustActivate(t, g, me.ID, id, 1, game.ActivateAbilityParams{Targets: effectstest.CardRefs(bear)}, "R")
	effectstest.ReqToBlockers(t, g, id)
	if err := effectstest.ReqBlock(t, g, id, other); err != nil {
		t.Fatalf("an unbound creature could not block: %v", err)
	}
	effectstest.ReqRefusal(t, g.PassPriority())
	if err := effectstest.ReqBlock(t, g, id, bear); err != nil {
		t.Fatalf("the forced creature could not block: %v", err)
	}
	if err := g.PassPriority(); err != nil {
		t.Fatalf("pass with the forced block made: %v", err)
	}
}

func TestD085TorchlingRedirectsASpellThatTargetsOnlyIt(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me, opp := g.Seats[0], g.Seats[1]
	id := d085MakeTorchling(g, opp.ID)
	bear := effectstest.B12Creature(g, me.ID, "Bear", "Creature — Bear", 2, 2)
	bolt := effectstest.CastCatalogSpell(t, g, "Lightning Bolt", "Instant", effectstest.LightningBoltOracle, effectstest.CardRefs(id))
	if err := effectstest.RavB2Activate(t, g, opp.ID, id, 2, game.ActivateAbilityParams{Targets: effectstest.CardRefs(bolt)}, "R"); err != nil {
		t.Fatalf("activate: %v", err)
	}
	effectstest.PassPriorityAroundTable(t, g)
	p := effectstest.LatestRetarget(g, opp.ID)
	if p == nil {
		t.Fatal("the Torchling's controller was not asked for a new target")
	}
	if err := g.ResolveRetarget(p.ID, opp.ID, []game.TargetRef{{Kind: game.TargetCard, ID: bear}}); err != nil {
		t.Fatalf("choosing the Bear: %v", err)
	}
	effectstest.PassPriorityAroundTable(t, g)
	if g.Battlefield.Contains(bear) {
		t.Error("the Bolt did not hit the Bear")
	}
	if got := effectstest.DamageMarkedOn(g, id); got != 0 {
		t.Errorf("the Torchling took %d damage, want 0", got)
	}
}

func TestD085TorchlingCannotRedirectASpellWithAnotherTarget(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me, opp := g.Seats[0], g.Seats[1]
	id := d085MakeTorchling(g, opp.ID)
	bolt := effectstest.CastCatalogSpell(t, g, "Lightning Bolt", "Instant", effectstest.LightningBoltOracle, effectstest.PlayerRefs(me.ID))
	if err := effectstest.RavB2Activate(t, g, opp.ID, id, 2, game.ActivateAbilityParams{Targets: effectstest.CardRefs(bolt)}, "R"); err == nil {
		t.Error("a spell that does not target the Torchling was a legal target")
	}
}

// --- Treacherous Urge ---

func TestD085TreacherousUrgeStealsACreatureWithHasteAndSacrificesIt(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me, opp := g.Seats[0], g.Seats[1]
	effectstest.AdvanceToMain(t, g)
	g.WithWriteLock(func() { opp.Hand.Cards = nil })
	bear := effectstest.RfdHandCard(opp, "Bear", "Creature — Bear", "{1}{G}", "", 2, 2)
	spell := effectstest.HandSpell(opp, "Bolt", "Instant", "{R}")
	effectstest.FillPoolColored(me, "B", 5)
	id := effectstest.HandCardForTest(me, "Treacherous Urge", "Instant", d085Urge)
	if err := g.CastSpell(me.ID, id, game.CastSpellParams{Strict: true, Targets: effectstest.PlayerRefs(opp.ID)}); err != nil {
		t.Fatalf("cast: %v", err)
	}
	effectstest.PassPriorityAroundTable(t, g)
	pick := effectstest.OpenVariant(t, g)
	if len(pick.DiscardOptions) != 1 || pick.DiscardOptions[0] != bear {
		t.Fatalf("offered %v, want only the creature card %v (not %v)", pick.DiscardOptions, bear, spell)
	}
	if err := g.ResolvePendingChoice(pick.ID, me.ID, []uuid.UUID{bear}); err != nil {
		t.Fatalf("pick: %v", err)
	}
	effectstest.PassPriorityAroundTable(t, g)
	c, ok := effectstest.BattlefieldCard(g, bear)
	if !ok || c.Controller != me.ID {
		t.Fatalf("the Bear is not on the battlefield under my control: %+v %v", c, ok)
	}
	if !effectstest.HasEffectiveKeyword(t, g, bear, "haste") {
		t.Error("the stolen creature has no haste")
	}
	effectstest.AdvanceToEndStep(t, g)
	effectstest.PassPriorityAroundTable(t, g)
	if _, ok := effectstest.BattlefieldCard(g, bear); ok {
		t.Error("the stolen creature was not sacrificed at the end step")
	}
}

func TestD085TreacherousUrgeMayTakeNothing(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me, opp := g.Seats[0], g.Seats[1]
	effectstest.AdvanceToMain(t, g)
	g.WithWriteLock(func() { opp.Hand.Cards = nil })
	bear := effectstest.RfdHandCard(opp, "Bear", "Creature — Bear", "{1}{G}", "", 2, 2)
	effectstest.FillPoolColored(me, "B", 5)
	id := effectstest.HandCardForTest(me, "Treacherous Urge", "Instant", d085Urge)
	if err := g.CastSpell(me.ID, id, game.CastSpellParams{Strict: true, Targets: effectstest.PlayerRefs(opp.ID)}); err != nil {
		t.Fatalf("cast: %v", err)
	}
	effectstest.PassPriorityAroundTable(t, g)
	pick := effectstest.OpenVariant(t, g)
	if err := g.ResolvePendingChoice(pick.ID, me.ID, nil); err != nil {
		t.Fatalf("declining: %v", err)
	}
	effectstest.PassPriorityAroundTable(t, g)
	if !opp.Hand.Contains(bear) {
		t.Error("the creature card left the hand though I declined")
	}
}

// --- Veiling Oddity ---

func TestD085VeilingOdditySuspendsAndMakesCreaturesUnblockableWhenTheLastCounterGoes(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me := g.Seats[g.Turn.ActiveSeat]
	seat := g.Turn.ActiveSeat
	effectstest.AdvanceTo(t, g, game.StepPrecombatMain)
	id := effectstest.HandCardForTest(me, "Veiling Oddity", "Creature — Illusion", d085Oddity)
	effectstest.StampLayout(g, me, id, "normal")
	effectstest.FillPoolColored(me, "U", 2)
	if err := g.PerformSpecialAction(me.ID, id, game.SpecialActionSuspend, game.SpecialActionParams{Strict: true}); err != nil {
		t.Fatalf("suspend: %v", err)
	}
	if got := effectstest.CounterCountInExile(g, id, game.CounterTime); got != 4 {
		t.Fatalf("suspended with %d time counters, want 4", got)
	}
	for i := 0; i < 4; i++ {
		effectstest.AdvanceTo(t, g, game.StepPrecombatMain)
		effectstest.AdvanceToUpkeepOf(t, g, seat)
		effectstest.AlaB1Settle(t, g)
	}
	if effectstest.LatestChoiceOfKind(g, game.PendingChoiceResolutionCast) == nil {
		t.Fatal("the last time counter coming off offered no free cast")
	}
	opp := g.Seats[(seat+1)%len(g.Seats)]
	effectstest.AssertRestrictions(t, g, effectstest.B12Creature(g, opp.ID, "Bear", "Creature — Bear", 2, 2), game.CantBeBlocked)
	effectstest.AssertRestrictions(t, g, effectstest.B12Creature(g, me.ID, "Ox", "Creature — Ox", 2, 2), game.CantBeBlocked)
}

// --- Vitaspore Thallid ---

func TestD085VitasporeThallidGrowsSporesMakesSaprolingsAndSacrificesThemForHaste(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me := g.Seats[g.Turn.ActiveSeat]
	seat := g.Turn.ActiveSeat
	effectstest.AdvanceToMain(t, g)
	id := effectstest.ApaPush(g, me.ID, me.ID, game.Card{Name: "Vitaspore Thallid", OracleID: d085Vitaspore, TypeLine: "Creature — Fungus", Power: 1, Toughness: 1})
	effectstest.AdvanceTo(t, g, game.StepPrecombatMain)
	effectstest.AdvanceToUpkeepOf(t, g, seat)
	effectstest.PassPriorityAroundTable(t, g)
	if got := effectstest.CounterCount(g, id, "spore"); got != 1 {
		t.Fatalf("after the upkeep there are %d spore counters, want 1", got)
	}
	effectstest.AdvanceToMain(t, g)
	if err := g.ActivateCatalogAbility(me.ID, id, 0, game.ActivateAbilityParams{Strict: true}); err == nil {
		t.Fatal("made a Saproling with one spore counter")
	}
	g.WithWriteLock(func() { effectstest.FindBattlefieldCardForTest(g, id).Counters = map[string]int{"spore": 3} })
	effectstest.RavB2MustActivate(t, g, me.ID, id, 0, game.ActivateAbilityParams{})
	if got := effectstest.CounterCount(g, id, "spore"); got != 0 {
		t.Errorf("%d spore counters left, want 0", got)
	}
	var sap uuid.UUID
	g.ReadSnapshot(func() {
		for _, c := range g.Battlefield.Cards {
			if c.Controller == me.ID && c.HasSubtype("Saproling") {
				sap = c.InstanceID
			}
		}
	})
	if sap == uuid.Nil {
		t.Fatal("no Saproling token")
	}
	bear := effectstest.B12Creature(g, me.ID, "Bear", "Creature — Bear", 2, 2)
	effectstest.RavB2MustActivate(t, g, me.ID, id, 1, game.ActivateAbilityParams{Targets: effectstest.CardRefs(bear), SacrificeIDs: []uuid.UUID{sap}})
	if g.Battlefield.Contains(sap) {
		t.Error("the Saproling was not sacrificed")
	}
	if !effectstest.HasEffectiveKeyword(t, g, bear, "haste") {
		t.Error("the target creature did not gain haste")
	}
	if err := g.ActivateCatalogAbility(me.ID, id, 1, game.ActivateAbilityParams{Strict: true, Targets: effectstest.CardRefs(bear)}); err == nil {
		t.Error("sacrificed a Saproling with none left")
	}
}

// --- Voidstone Gargoyle ---

func TestD085VoidstoneGargoyleBarsTheChosenNameFromSpellsAndAbilities(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me, opp := g.Seats[0], g.Seats[1]
	effectstest.AdvanceToMain(t, g)
	barrier := effectstest.ApaPush(g, opp.ID, opp.ID, game.Card{Name: "Relic Barrier", TypeLine: "Artifact", OracleID: "90cd8274-3f21-4b78-8910-dcaa5f8fe25d"})
	rock := effectstest.ApaPush(g, me.ID, me.ID, game.Card{Name: "Rock", TypeLine: "Artifact"})
	effectstest.CastCatalogSpell(t, g, "Voidstone Gargoyle", "Creature — Gargoyle", d085Gargoyle, nil)
	effectstest.PassPriorityAroundTable(t, g)
	prompt := effectstest.LatestChoiceOfKindFor(g, game.PendingChoiceCardName, me.ID)
	if prompt == nil {
		t.Fatalf("no card-name prompt as it entered: %+v", g.PendingChoices)
	}
	if err := g.ResolveCardNameChoice(prompt.ID, me.ID, "Relic Barrier"); err != nil {
		t.Fatalf("ResolveCardNameChoice: %v", err)
	}
	effectstest.PassPriorityAroundTable(t, g)
	if err := g.ActivateCatalogAbility(opp.ID, barrier, 0, game.ActivateAbilityParams{Strict: true, Targets: effectstest.CardRefs(rock)}); err == nil {
		t.Error("an ability of a source with the chosen name was activated")
	}
	if err := effectstest.CastCatalogSpellErrStrict(t, g, "Relic Barrier", "Artifact", "90cd8274-3f21-4b78-8910-dcaa5f8fe25d", nil); err == nil {
		t.Error("a spell with the chosen name was cast")
	}
	if err := effectstest.CastCatalogSpellErrStrict(t, g, "Burst Lightning", "Instant", effectstest.BurstLightningOracle, []game.TargetRef{effectstest.PlayerTarget(opp.ID)}); err != nil {
		t.Errorf("a differently named spell was refused: %v", err)
	}
}
