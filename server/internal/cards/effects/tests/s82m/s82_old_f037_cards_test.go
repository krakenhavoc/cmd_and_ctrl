package testss82m

import (
	"testing"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects/effectstest"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// s82_old_f037_cards_test.go — gap7 batch f037 (S82, #6479), Mystery Booster 2
// playtest cards built from seams the engine already has. Each test plays the
// real catalog entry.

func f037Full(t *testing.T, oracle, name string) {
	t.Helper()
	spec, ok := effects.Lookup(oracle)
	if !ok {
		t.Fatalf("%s is not registered", name)
	}
	if spec.Name != name || spec.Completeness != effects.CompletenessFull || len(spec.Caveats) != 0 {
		t.Errorf("%s: name %q, completeness %v, caveats %v", name, spec.Name, spec.Completeness, spec.Caveats)
	}
}

const (
	f037CragOracle     = "02bd033c-684f-420d-b8d0-5e7ebf161af3"
	f037SwarmOracle    = "51d733e3-bcbd-4c67-98bc-d51ffaf45523"
	f037BandingOracle  = "5b4ce4bd-fdfd-4476-a679-844953d71e15"
	f037FriendsOracle  = "c84119d0-d5a1-4f67-ab16-31d020614c15"
	f037GorillaOracle  = "f0616b31-6f05-4056-b96c-559ca4ca085a"
	f037IzzetOracle    = "c73df59d-60e5-4541-81d9-5481cf2343bd"
	f037CharmOracle    = "b5c2b47a-3686-4d51-b9fc-c4a3be55f449"
	f037HorizonsOracle = "aa471b7f-7431-48ec-b6e3-36458c472e29"
	f037KeyOracle      = "9f5b9547-a1e7-4348-a3e8-860c2db264cc"
	f037GoyfOracle     = "e1731049-9c1e-411f-86ae-5240c9010926"
	f037WhaleOracle    = "c95f8a95-9c4d-454c-9f4e-0ca7daa22440"
	f037AspirantOracle = "d4c14052-1e5f-4ae4-a1b7-31876ebe6ca8"
	f037BindOracle     = "ff7c12dd-1a1a-417a-b08a-d1346430858e"
	f037WitchOracle    = "4963011a-a49c-46ae-8868-dd975817cb1f"
)

func f037Active(g *game.Game) *game.Player { return g.Seats[g.Turn.ActiveSeat] }

func f037Opp(g *game.Game) *game.Player { return g.Seats[(g.Turn.ActiveSeat+1)%len(g.Seats)] }

func TestF037AggressiveCragTapsAtYourCombatAndMakesRedOrWhite(t *testing.T) {
	f037Full(t, f037CragOracle, "Aggressive Crag")
	g := effectstest.NewCatalogGame(t)
	effectstest.AdvanceToMain(t, g)
	me := f037Active(g)
	crag := effectstest.PushCatalogPermanent(g, me.ID, "Aggressive Crag", "Land", f037CragOracle, false)
	if effectstest.IsTapped(g, crag) {
		t.Fatal("the Crag entered tapped")
	}
	effectstest.TapForMana(t, g, me.ID, crag)
	if c := effectstest.LatestChoiceOfKind(g, game.PendingChoiceMana); c == nil || len(c.ColorOptions) != 2 {
		t.Fatalf("the Crag did not offer a choice of two colors: %+v", c)
	}
	if color := effectstest.ResolveManaPickAnyColor(t, g, me.ID); color != "R" && color != "W" {
		t.Errorf("picked %q, want R or W", color)
	}
	effectstest.UntapForTest(g, crag)
	effectstest.AdvanceTo(t, g, game.StepBeginCombat)
	effectstest.PassPriorityAroundTable(t, g)
	if !effectstest.IsTapped(g, crag) {
		t.Fatal("the Crag was not tapped at the beginning of combat")
	}
}

func TestF037AggressiveCragDoesNotTapOnAnOpponentsCombat(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	effectstest.AdvanceToMain(t, g)
	crag := effectstest.PushCatalogPermanent(g, f037Opp(g).ID, "Aggressive Crag", "Land", f037CragOracle, false)
	effectstest.AdvanceTo(t, g, game.StepBeginCombat)
	effectstest.PassPriorityAroundTable(t, g)
	if effectstest.IsTapped(g, crag) {
		t.Fatal("the Crag tapped on another player's combat")
	}
}

func TestF037BandingSliverGivesEverySliverBanding(t *testing.T) {
	f037Full(t, f037BandingOracle, "Banding Sliver")
	g := effectstest.NewCatalogGame(t)
	effectstest.AdvanceToMain(t, g)
	me, opp := f037Active(g), f037Opp(g)
	mine := effectstest.B12Creature(g, me.ID, "My Sliver", "Creature — Sliver", 1, 1)
	theirs := effectstest.B12Creature(g, opp.ID, "Their Sliver", "Creature — Sliver", 1, 1)
	bear := effectstest.B12Creature(g, me.ID, "Bear", "Creature — Bear", 2, 2)
	if effectstest.HasKeywordOf(g, mine, game.KeywordBanding) {
		t.Fatal("banding before the Banding Sliver arrived")
	}
	sliver := effectstest.PushCatalogPermanent(g, me.ID, "Banding Sliver", "Creature — Sliver", f037BandingOracle, false)
	for name, id := range map[string]uuid.UUID{"my Sliver": mine, "their Sliver": theirs, "the Banding Sliver": sliver} {
		if !effectstest.HasKeywordOf(g, id, game.KeywordBanding) {
			t.Errorf("%s has no banding", name)
		}
	}
	if effectstest.HasKeywordOf(g, bear, game.KeywordBanding) {
		t.Error("a Bear has banding")
	}
}

func TestF037CorruptedKeyGivesMenaceAndDeathtouchWhileTapped(t *testing.T) {
	f037Full(t, f037KeyOracle, "Corrupted Key")
	g := effectstest.NewCatalogGame(t)
	effectstest.AdvanceToMain(t, g)
	me, opp := f037Active(g), f037Opp(g)
	key := effectstest.PushCatalogPermanent(g, me.ID, "Corrupted Key", "Artifact — Key", f037KeyOracle, false)
	mine := effectstest.B12Creature(g, me.ID, "Bear", "Creature — Bear", 2, 2)
	theirs := effectstest.B12Creature(g, opp.ID, "Their Bear", "Creature — Bear", 2, 2)
	for _, kw := range []string{"menace", "deathtouch"} {
		if effectstest.HasKeywordOf(g, mine, kw) {
			t.Fatalf("%s while the Key is untapped", kw)
		}
	}
	g.WithWriteLock(func() {
		if err := g.TapTargetForEffect(key); err != nil {
			t.Fatalf("tap: %v", err)
		}
	})
	for _, kw := range []string{"menace", "deathtouch"} {
		if !effectstest.HasKeywordOf(g, mine, kw) {
			t.Errorf("no %s while the Key is tapped", kw)
		}
		if effectstest.HasKeywordOf(g, theirs, kw) {
			t.Errorf("an opponent's creature has %s", kw)
		}
	}
}

func TestF037ChimneyGoyfIsSizedByCardTypesInGraveyards(t *testing.T) {
	f037Full(t, f037GoyfOracle, "Chimney Goyf")
	g := effectstest.NewCatalogGame(t)
	effectstest.AdvanceToMain(t, g)
	me, opp := f037Active(g), f037Opp(g)
	goyf := effectstest.PushCatalogPermanent(g, me.ID, "Chimney Goyf", "Creature — Lhurgoyf Imp", f037GoyfOracle, false)
	if p, tough := effectstest.PtOf(t, g, goyf); p != 0 || tough != 1 {
		t.Fatalf("empty graveyards: %d/%d, want 0/1", p, tough)
	}
	effectstest.PushGraveyardCardWithTypeLine(g, opp.ID, "Grizzly Bears", "Creature — Bear")
	effectstest.PushGraveyardCardWithTypeLine(g, me.ID, "Forest", "Basic Land — Forest")
	if p, tough := effectstest.PtOf(t, g, goyf); p != 2 || tough != 3 {
		t.Errorf("creature and land: %d/%d, want 2/3", p, tough)
	}
	if !effectstest.HasKeywordOf(g, goyf, "flying") {
		t.Error("no flying")
	}
}

func TestF037ChimneyGoyfDeathMakesAnOpponentPutACardBack(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	effectstest.AdvanceToMain(t, g)
	me, opp := f037Active(g), f037Opp(g)
	goyf := effectstest.PushCatalogPermanent(g, me.ID, "Chimney Goyf", "Creature — Lhurgoyf Imp", f037GoyfOracle, false)
	g.WithWriteLock(func() { opp.Hand.Cards = nil })
	card := effectstest.PushCatalogHandCard(opp, "Their Card", "Sorcery", "")
	libBefore := opp.Library.Size()
	effectstest.DestroyNow(t, g, goyf)
	g.RunStateChecksForTest()
	effectstest.PickTriggerTargetPlayer(t, g, me.ID, opp.ID)
	effectstest.PassPriorityAroundTable(t, g)
	if opp.Hand.Contains(card) || opp.Library.Size() != libBefore+1 {
		t.Errorf("hand has the card: %v, library %d -> %d; want it on top of the library", opp.Hand.Contains(card), libBefore, opp.Library.Size())
	}
}

func TestF037ControlWinConditionIsAsBigAsYourTurnCount(t *testing.T) {
	f037Full(t, f037WhaleOracle, "Control Win Condition")
	spec, _ := effects.Lookup(f037WhaleOracle)
	if !spec.CantBeCountered {
		t.Error("the spell can be countered")
	}
	g := effectstest.NewCatalogGame(t)
	effectstest.AdvanceToMain(t, g)
	me := f037Active(g)
	whale := effectstest.PushCatalogPermanent(g, me.ID, "Control Win Condition", "Creature — Whale", f037WhaleOracle, false)
	if !effectstest.HasKeywordOf(g, whale, "shroud") {
		t.Error("no shroud")
	}
	turns := g.TurnsBegunFor(me.ID)
	if turns < 1 {
		t.Fatalf("the seat has begun %d turns in its own first turn", turns)
	}
	if p, tough := effectstest.PtOf(t, g, whale); p != turns || tough != turns {
		t.Errorf("first turn: %d/%d, want %d/%d", p, tough, turns, turns)
	}
	seat := g.Turn.ActiveSeat
	effectstest.AdvanceToUpkeepOf(t, g, (seat+1)%len(g.Seats))
	effectstest.AdvanceToUpkeepOf(t, g, (seat+2)%len(g.Seats))
	effectstest.AdvanceToUpkeepOf(t, g, (seat+3)%len(g.Seats))
	effectstest.AdvanceToUpkeepOf(t, g, seat)
	if p, tough := effectstest.PtOf(t, g, whale); p != turns+1 || tough != turns+1 {
		t.Errorf("a round later: %d/%d, want %d/%d", p, tough, turns+1, turns+1)
	}
}

func TestF037BaneslayerAspirantNeedsAnEmblem(t *testing.T) {
	f037Full(t, f037AspirantOracle, "Baneslayer Aspirant")
	g := effectstest.NewCatalogGame(t)
	effectstest.AdvanceToMain(t, g)
	me, opp := f037Active(g), f037Opp(g)
	asp := effectstest.PushBattlefieldCardWithTimestamp(g, game.Card{
		InstanceID: uuid.New(), Name: "Baneslayer Aspirant", TypeLine: "Creature — Human Soldier",
		OracleID: f037AspirantOracle, Power: 2, Toughness: 2, Owner: me.ID, Controller: me.ID,
	})
	if p, tough := effectstest.PtOf(t, g, asp); p != 2 || tough != 2 || effectstest.HasKeywordOf(g, asp, "flying") {
		t.Fatalf("without an emblem: %d/%d", p, tough)
	}
	// An opponent's emblem does not count.
	f037GiveEmblem(t, g, opp)
	if p, _ := effectstest.PtOf(t, g, asp); p != 2 {
		t.Errorf("an opponent's emblem pumped it to %d", p)
	}
	f037GiveEmblem(t, g, me)
	if p, tough := effectstest.PtOf(t, g, asp); p != 5 || tough != 5 {
		t.Errorf("with an emblem: %d/%d, want 5/5", p, tough)
	}
	for _, kw := range []string{"flying", "first strike", "lifelink"} {
		if !effectstest.HasKeywordOf(g, asp, kw) {
			t.Errorf("no %s with an emblem", kw)
		}
	}
}

func f037GiveEmblem(t *testing.T, g *game.Game, p *game.Player) {
	t.Helper()
	source := uuid.New()
	p.Graveyard.PushTop(game.Card{
		InstanceID: source, Name: "Teferi, Temporal Archmage",
		TypeLine: "Legendary Planeswalker — Teferi", OracleID: effectstest.TeferiTemporalArchmageOracle,
		Owner: p.ID, Controller: p.ID,
	})
	var err error
	g.WithWriteLock(func() { err = g.CreateEmblemForEffect(p.ID, source) })
	if err != nil {
		t.Fatalf("CreateEmblemForEffect: %v", err)
	}
}

func TestF037BindLiberateRegistersBothHalves(t *testing.T) {
	f037Full(t, f037BindOracle, "Bind")
	f037Full(t, f037BindOracle+"#1", "Liberate")
}

func TestF037LiberateExilesYourCreatureAndReturnsItAtTheNextEndStep(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	effectstest.AdvanceToMain(t, g)
	me, opp := f037Active(g), f037Opp(g)
	bear := effectstest.B12Creature(g, me.ID, "Bear", "Creature — Bear", 2, 2)
	theirs := effectstest.B12Creature(g, opp.ID, "Their Bear", "Creature — Bear", 2, 2)
	id := uuid.New()
	me.Hand.PushTop(game.Card{InstanceID: id, Name: "Liberate", TypeLine: "Instant", OracleID: f037BindOracle + "#1", Owner: me.ID, Controller: me.ID})
	if err := g.CastSpell(me.ID, id, game.CastSpellParams{Strict: true, Targets: []game.TargetRef{{Kind: game.TargetCard, ID: theirs}}}); err == nil {
		t.Fatal("Liberate targeted a creature you don't control")
	}
	id2 := uuid.New()
	me.Hand.PushTop(game.Card{InstanceID: id2, Name: "Liberate", TypeLine: "Instant", OracleID: f037BindOracle + "#1", Owner: me.ID, Controller: me.ID})
	if err := g.CastSpell(me.ID, id2, game.CastSpellParams{Strict: true, Targets: []game.TargetRef{{Kind: game.TargetCard, ID: bear}}}); err != nil {
		t.Fatalf("CastSpell: %v", err)
	}
	effectstest.PassPriorityAroundTable(t, g)
	if effects.OnBattlefield(g, bear) {
		t.Fatal("the Bear is still on the battlefield")
	}
	effectstest.AdvanceToEndStepOf(t, g, g.Turn.ActiveSeat)
	effectstest.PassPriorityAroundTable(t, g)
	if got := effectstest.BattlefieldCountNamed(g, me.ID, "Bear"); got != 1 {
		t.Errorf("%d Bears on the battlefield at the end step, want 1 back", got)
	}
}

func TestF037BindCountersAnActivatedAbilityAndDraws(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	effectstest.AdvanceToMain(t, g)
	me, opp := f037Active(g), f037Opp(g)
	// An opponent's Baton of Morale: {2}: target creature gains banding.
	baton := effectstest.PushCatalogPermanent(g, opp.ID, "Baton of Morale", "Artifact", "879011c6-550e-4e33-a664-fffb655321d9", false)
	bear := effectstest.B12Creature(g, opp.ID, "Bear", "Creature — Bear", 2, 2)
	effectstest.FloatMana(t, g, opp, "{C}{C}")
	if err := g.ActivateCatalogAbility(opp.ID, baton, 0, game.ActivateAbilityParams{Targets: []game.TargetRef{{Kind: game.TargetCard, ID: bear}}}); err != nil {
		t.Fatalf("activate: %v", err)
	}
	var abilityID uuid.UUID
	for _, item := range g.StackMeta {
		if item != nil && item.Kind == game.StackItemActivated {
			abilityID = item.ID
		}
	}
	if abilityID == uuid.Nil {
		t.Fatal("no activated ability on the stack")
	}
	id := uuid.New()
	me.Hand.PushTop(game.Card{InstanceID: id, Name: "Bind", TypeLine: "Instant", OracleID: f037BindOracle, Owner: me.ID, Controller: me.ID})
	hand := me.Hand.Size()
	if err := g.CastSpell(me.ID, id, game.CastSpellParams{Strict: true, Targets: effectstest.CardRefs(abilityID)}); err != nil {
		t.Fatalf("CastSpell Bind: %v", err)
	}
	effectstest.PassPriorityAroundTable(t, g)
	if effectstest.HasKeywordOf(g, bear, game.KeywordBanding) {
		t.Error("the Bear gained banding; the ability was not countered")
	}
	if me.Hand.Size() != hand {
		t.Errorf("hand %d -> %d, want Bind gone and one card drawn (net 0)", hand, me.Hand.Size())
	}
}

func TestF037CelestineCaveWitchMakesTwoInsectsAndCursesTheDefender(t *testing.T) {
	f037Full(t, f037WitchOracle, "Celestine Cave Witch")
	g := effectstest.NewCatalogGame(t)
	effectstest.AdvanceToMain(t, g)
	me, opp := f037Active(g), f037Opp(g)
	witch := effectstest.TrekB31Enter(t, g, me, game.Card{Name: "Celestine Cave Witch", TypeLine: "Creature — Human Warlock",
		OracleID: f037WitchOracle, ManaCost: "{3}{B}", Power: 2, Toughness: 3})
	effectstest.PassPriorityAroundTable(t, g)
	if got := effectstest.S46Tokens(g, me.ID, "Insect"); len(got) != 2 {
		t.Fatalf("%d Insects, want 2", len(got))
	}
	g.WithWriteLock(func() {
		for i := range g.Battlefield.Cards {
			if g.Battlefield.Cards[i].InstanceID == witch {
				g.Battlefield.Cards[i].SummonedThisTurn = false
			}
		}
	})
	effectstest.DeclareAttack(t, g, opp.ID, witch)
	insects := effectstest.S46Tokens(g, me.ID, "Insect")
	effectstest.PassPriorityAroundTable(t, g)
	effectstest.AnswerOwnPermanents(t, g, me.ID, insects[0].InstanceID)
	effectstest.PassPriorityAroundTable(t, g)
	if got := effectstest.S46Tokens(g, me.ID, "Insect"); len(got) != 1 {
		t.Errorf("%d Insects after the sacrifice, want 1", len(got))
	}
	var curse *game.Card
	g.ReadSnapshot(func() {
		for i := range g.Battlefield.Cards {
			if c := g.Battlefield.Cards[i]; c.Name == "Curse" {
				curse = &c
			}
		}
	})
	if curse == nil {
		t.Logf("stack %d, pending %+v", g.Stack.Size(), effectstest.LatestChoiceOfKindFor(g, game.PendingChoiceOwnPermanents, me.ID))
		effectstest.PassPriorityAroundTable(t, g)
		g.ReadSnapshot(func() {
			for i := range g.Battlefield.Cards {
				t.Logf("bf: %s %s ctrl=%v", g.Battlefield.Cards[i].Name, g.Battlefield.Cards[i].TypeLine, g.Battlefield.Cards[i].Controller == me.ID)
			}
		})
		t.Fatal("no Curse token")
	}
	if curse.Controller != me.ID || !curse.HasColor("B") || !curse.HasSubtype("Curse") {
		t.Errorf("curse: controller %v, type %q", curse.Controller, curse.TypeLine)
	}
	// "At the beginning of your upkeep, you lose 1 life": the Curse's
	// controller (the Witch's), as printed.
	effectstest.AdvanceTo(t, g, game.StepPostcombatMain)
	life := me.Life
	oppLife := opp.Life
	seat := g.Turn.ActiveSeat
	effectstest.AdvanceToUpkeepOf(t, g, (seat+1)%len(g.Seats))
	effectstest.AdvanceToUpkeepOf(t, g, (seat+2)%len(g.Seats))
	effectstest.AdvanceToUpkeepOf(t, g, (seat+3)%len(g.Seats))
	effectstest.AdvanceToUpkeepOf(t, g, seat)
	effectstest.PassPriorityAroundTable(t, g)
	if me.Life != life-1 || opp.Life != oppLife {
		t.Errorf("after a round: my life %d -> %d, the defender's %d -> %d; want only me -1", life, me.Life, oppLife, opp.Life)
	}
}
