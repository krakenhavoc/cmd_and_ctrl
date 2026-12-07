package testss82m

import (
	"strings"
	"testing"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects/effectstest"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// s82_seam8_33_cards_test.go — S82 GAP8 seam S8-33, one-offs: choices,
// searches and zone moves (#6479). Every test plays the real catalog entry
// through the engine.

const (
	s833CacklingOracle   = "1532315b-dc7d-4fc5-ae86-e96ff6a02d5f"
	s833GrandTourOracle  = "eddfcf9f-7696-46fb-8589-d8444b438db4"
	s833GuildPactOracle  = "05df45f1-81b2-46ab-adfc-dd7b8f3cd642"
	s833AnothrOracle     = "17443db8-f734-41fd-a799-640c3fdcf78e"
	s833CogworkOracle    = "1defe44d-49bc-4207-a957-36a51da2d29b"
	s833SmogOracle       = "f8591213-b4ca-4a72-8727-26cf2081f63d"
	s833ConversionOracle = "071fc287-c492-469c-8146-0570565231f2"
)

func TestS833CardsAreRegisteredAndWhole(t *testing.T) {
	for oracle, name := range map[string]string{
		s833CacklingOracle:   "Cackling Observer",
		s833GrandTourOracle:  "The Grand Tour",
		s833GuildPactOracle:  "Guild Pact",
		s833AnothrOracle:     "Ano'thr, Equipment Commander",
		s833CogworkOracle:    "Cogwork Progenitor",
		s833SmogOracle:       "Smog Smasher",
		s833ConversionOracle: "Unexpected Conversion",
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

func s833Seats(g *game.Game) (me, opp *game.Player) {
	return g.Seats[g.Turn.ActiveSeat], g.Seats[(g.Turn.ActiveSeat+1)%len(g.Seats)]
}

func s833Hand(g *game.Game, p *game.Player, name, typeLine, cost string) uuid.UUID {
	id := uuid.New()
	g.WithWriteLock(func() {
		p.Hand.PushTop(game.Card{InstanceID: id, Name: name, TypeLine: typeLine, ManaCost: cost, Owner: p.ID, Controller: p.ID})
	})
	return id
}

func s833Grave(g *game.Game, p *game.Player, name, typeLine string) uuid.UUID {
	id := uuid.New()
	g.WithWriteLock(func() {
		p.Graveyard.PushTop(game.Card{InstanceID: id, Name: name, TypeLine: typeLine, Owner: p.ID, Controller: p.ID})
		g.BumpLayerVersionForTest()
	})
	return id
}

// --- Cackling Observer -------------------------------------------------------

func TestS833CacklingObserverRevealsOnlyNonlandCardsAndItsLeavingSeeksLower(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me, opp := s833Seats(g)
	g.WithWriteLock(func() {
		for opp.Hand.Size() > 0 {
			_, _ = opp.Hand.PopTop()
		}
	})
	land := s833Hand(g, opp, "Forest", "Basic Land — Forest", "")
	bear := s833Hand(g, opp, "Bear", "Creature — Bear", "{1}{G}")
	lib := effectstest.GsSetLibrary(opp,
		game.Card{Name: "Big", TypeLine: "Sorcery", ManaCost: "{3}"},
		game.Card{Name: "Island", TypeLine: "Basic Land — Island"},
		game.Card{Name: "Small", TypeLine: "Instant", ManaCost: "{U}"})
	observer := effectstest.CastCatalogSpell(t, g, "Cackling Observer", "Creature — Imp", s833CacklingOracle, nil)
	effectstest.PassPriorityAroundTable(t, g)
	if p := effectstest.LatestPickTarget(g, me.ID); p != nil {
		effectstest.PickPlayer(t, g, me.ID, opp.ID)
	}
	effectstest.PassPriorityAroundTable(t, g)
	pick := effectstest.OpenVariant(t, g)
	known := func(id uuid.UUID) bool {
		c, _ := effectstest.HandCardByID(g, opp, id)
		return c.KnownBy[me.ID]
	}
	if known(land) {
		t.Error("the land card in hand was revealed")
	}
	if !known(bear) {
		t.Error("the nonland card in hand was not revealed")
	}
	if err := g.ResolvePendingChoice(pick.ID, me.ID, []uuid.UUID{land}); err == nil {
		t.Fatal("a land card was accepted")
	}
	if err := g.ResolvePendingChoice(pick.ID, me.ID, []uuid.UUID{bear}); err != nil {
		t.Fatalf("resolve the pick: %v", err)
	}
	effectstest.PassPriorityAroundTable(t, g)
	if !effectstest.InExile(g, bear) {
		t.Fatalf("the chosen card is in %v, want exile", effectstest.ZoneOfCard(g, bear))
	}
	effectstest.KillCreature(t, g, me.ID, observer)
	effectstest.PassPriorityAroundTable(t, g)
	if !opp.Hand.Contains(lib[2]) || opp.Hand.Contains(lib[0]) || opp.Hand.Contains(lib[1]) {
		t.Error("the owner did not seek the nonland card of lesser mana value")
	}
}

// --- The Grand Tour ----------------------------------------------------------

func TestS833GrandTourWalksThePermanentThroughFiveZones(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	_, opp := s833Seats(g)
	effectstest.AdvanceToMain(t, g)
	bear := effectstest.B12Creature(g, opp.ID, "Their Bear", "Creature — Bear", 2, 2)
	effectstest.CastCatalogSpell(t, g, "The Grand Tour", "Instant", s833GrandTourOracle,
		[]game.TargetRef{{Kind: game.TargetCard, ID: bear}})
	effectstest.PassPriorityAroundTable(t, g)
	var path []string
	for _, ev := range g.EventsThisTurn() {
		if ev.CardID != bear {
			continue
		}
		switch ev.Kind {
		case game.EventZoneMove:
			path = append(path, string(ev.NewZone))
		case game.EventDiscardCard:
			path = append(path, "discard")
		}
	}
	got := strings.Join(path, ",")
	if !strings.HasSuffix(got, "exile,hand,discard,library,battlefield") {
		t.Fatalf("the card moved %s, want exile, hand, a discard, library, battlefield", got)
	}
	c, ok := g.LookupCardForEffect(bear)
	if !ok || effectstest.ZoneOfCard(g, bear) != game.ZoneBattlefield || c.Controller != opp.ID {
		t.Errorf("the card ended in %v under %v, want the battlefield under its owner", effectstest.ZoneOfCard(g, bear), c.Controller)
	}
}

// --- Guild Pact ----------------------------------------------------------------

func s833PickColor(t *testing.T, g *game.Game, chooser uuid.UUID, color string) {
	t.Helper()
	c := effectstest.LatestChoiceOfKindFor(g, game.PendingChoiceColor, chooser)
	if c == nil {
		t.Fatal("no colour prompt")
	}
	if err := g.ResolveColorChoice(c.ID, chooser, color); err != nil {
		t.Fatalf("ResolveColorChoice(%s): %v", color, err)
	}
}

func s833CastGuildPact(t *testing.T, g *game.Game, me *game.Player) {
	t.Helper()
	effectstest.AdvanceToMain(t, g)
	effectstest.CastCatalogSpell(t, g, "Guild Pact", "Instant", s833GuildPactOracle, nil)
	effectstest.PassPriorityAroundTable(t, g)
	s833PickColor(t, g, me.ID, "W")
	c := effectstest.LatestChoiceOfKindFor(g, game.PendingChoiceColor, me.ID)
	if c == nil {
		t.Fatal("no second colour prompt")
	}
	if err := g.ResolveColorChoice(c.ID, me.ID, "W"); err == nil {
		t.Fatal("the second colour could be the first")
	}
	s833PickColor(t, g, me.ID, "U")
	w, u := 0, 0
	for _, m := range me.ManaPool.Units() {
		switch m.Color {
		case "W":
			w++
		case "U":
			u++
		}
	}
	if w != 1 || u != 1 {
		t.Fatalf("pool has %d white and %d blue, want 1 and 1", w, u)
	}
}

func TestS833GuildPactAddsTwoColorsAndUnpaidLosesTheGame(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me := g.Seats[0]
	s833CastGuildPact(t, g, me)
	effectstest.WalkToUpkeepOfSeat0(t, g)
	effectstest.PassPriorityAroundTable(t, g)
	c := effectstest.AnswerPayUnless(t, g, me.ID, false)
	if c != nil && c.PayCost != "{W}{U}" {
		t.Errorf("the debt is %q, want {W}{U}", c.PayCost)
	}
	if !me.Eliminated {
		t.Error("an unpaid Guild Pact did not lose its controller the game")
	}
}

func TestS833GuildPactPaidWithTheChosenColorsKeepsYouIn(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me := g.Seats[0]
	s833CastGuildPact(t, g, me)
	effectstest.WalkToUpkeepOfSeat0(t, g)
	effectstest.PassPriorityAroundTable(t, g)
	effectstest.DcMana(t, g, me.ID, "{W}{U}")
	effectstest.AnswerPayUnless(t, g, me.ID, true)
	if me.Eliminated {
		t.Error("paying {W}{U} still lost the game")
	}
}

// --- Ano'thr, Equipment Commander ------------------------------------------

func s833Equipped(g *game.Game, me *game.Player) uuid.UUID {
	host := effectstest.B12Creature(g, me.ID, "Host", "Creature — Bear", 2, 2)
	effectstest.PushBattlefieldCardWithTimestamp(g, game.Card{
		InstanceID: uuid.New(), Name: "Test Sword", TypeLine: "Artifact — Equipment",
		Owner: me.ID, Controller: me.ID, AttachedTo: game.TargetRef{Kind: game.TargetCard, ID: host},
	})
	return host
}

func s833CastAnothr(t *testing.T, g *game.Game, me *game.Player, pair string) uuid.UUID {
	t.Helper()
	id := effectstest.CastCatalogSpell(t, g, "Ano'thr, Equipment Commander", "Legendary Creature — Kor Warrior", s833AnothrOracle, nil)
	effectstest.PassPriorityAroundTable(t, g)
	c := effectstest.PendingOfKind(g, game.PendingChoiceOptionPick)
	if c == nil {
		t.Fatal("no as-enters choice")
	}
	if n := len(effectstest.OptionWords(c)); n != 6 {
		t.Errorf("%d answers offered, want the 6 pairs of four abilities", n)
	}
	effectstest.AnswerAnchorWord(t, g, me.ID, pair)
	return id
}

func TestS833AnothrGainsOnlyTheTwoChosenAbilities(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me, _ := s833Seats(g)
	effectstest.AdvanceToMain(t, g)
	host := s833Equipped(g, me)
	s833CastAnothr(t, g, me, "Equipped creatures you control get +1/+1 + Equipped creatures you control have haste")
	if p, tough := effectstest.EffectivePower(t, g, host), effectstest.EffectiveToughness(t, g, host); p != 3 || tough != 3 {
		t.Errorf("the equipped creature is %d/%d, want 3/3", p, tough)
	}
	if !effectstest.EffectiveAbilitiesContain(t, g, host, "haste") {
		t.Error("the equipped creature lacks haste")
	}

	g2 := effectstest.NewCatalogGame(t)
	me2, _ := s833Seats(g2)
	effectstest.AdvanceToMain(t, g2)
	host2 := s833Equipped(g2, me2)
	s833CastAnothr(t, g2, me2, "Equipment spells you cast cost {1} less + Equipped creatures you control have haste")
	if p := effectstest.EffectivePower(t, g2, host2); p != 2 {
		t.Errorf("the pump was not chosen but the equipped creature has power %d", p)
	}
	if !effectstest.EffectiveAbilitiesContain(t, g2, host2, "haste") {
		t.Error("the equipped creature lacks the chosen haste")
	}
}

// --- Cogwork Progenitor -----------------------------------------------------

func TestS833CogworkProgenitorExilesFromEitherZoneThenSeeksAGnome(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me, _ := s833Seats(g)
	self := effectstest.PushCatalogPermanent(g, me.ID, "Cogwork Progenitor", "Artifact Creature — Gnome", s833CogworkOracle, false)
	bauble := effectstest.PushPermanent(g, me.ID, game.Card{Name: "Bauble", TypeLine: "Artifact"})
	grave := s833Grave(g, me, "Old Bauble", "Artifact")
	_ = s833Grave(g, me, "Old Bear", "Creature — Bear")
	lib := effectstest.GsSetLibrary(me,
		game.Card{Name: "Bear", TypeLine: "Creature — Bear", ManaCost: "{1}{G}"},
		game.Card{Name: "Lantern", TypeLine: "Artifact", ManaCost: "{2}"})
	effectstest.Batch01AdvanceToStepOf(t, g, g.Turn.ActiveSeat, game.StepEnd)
	effectstest.PassPriorityAroundTable(t, g)
	c := effectstest.LatestChoiceOfKindFor(g, game.PendingChoiceChooseCards, me.ID)
	if c == nil {
		t.Fatal("no exile pick")
	}
	offered := map[uuid.UUID]bool{}
	for _, id := range c.ChooseCards {
		offered[id] = true
	}
	if !offered[bauble] || !offered[grave] || offered[self] || len(offered) != 2 {
		t.Fatalf("offered %v, want the other artifact and the artifact card in the graveyard", c.ChooseCards)
	}
	if err := g.ResolveChooseCards(c.ID, me.ID, []uuid.UUID{grave}); err != nil {
		t.Fatalf("pick: %v", err)
	}
	effectstest.PassPriorityAroundTable(t, g)
	if !effectstest.InExile(g, grave) {
		t.Fatal("the graveyard artifact was not exiled")
	}
	if !me.Hand.Contains(lib[1]) || me.Hand.Contains(lib[0]) {
		t.Fatal("no artifact card was sought")
	}
	card, _ := effectstest.HandCardByID(g, me, lib[1])
	kinds := map[game.ModKind]bool{}
	for _, p := range card.Perpetual {
		kinds[p.Mod.Kind] = true
	}
	for _, k := range []game.ModKind{game.ModSetBasePower, game.ModSetBaseToughness, game.ModAddTypes, game.ModAddSubtypes} {
		if !kinds[k] {
			t.Errorf("the sought card lacks the perpetual %s", k)
		}
	}
}

func TestS833CogworkProgenitorDeclinedSeeksNothing(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me, _ := s833Seats(g)
	effectstest.PushCatalogPermanent(g, me.ID, "Cogwork Progenitor", "Artifact Creature — Gnome", s833CogworkOracle, false)
	bauble := effectstest.PushPermanent(g, me.ID, game.Card{Name: "Bauble", TypeLine: "Artifact"})
	lib := effectstest.GsSetLibrary(me, game.Card{Name: "Lantern", TypeLine: "Artifact", ManaCost: "{2}"})
	effectstest.Batch01AdvanceToStepOf(t, g, g.Turn.ActiveSeat, game.StepEnd)
	effectstest.PassPriorityAroundTable(t, g)
	c := effectstest.LatestChoiceOfKindFor(g, game.PendingChoiceChooseCards, me.ID)
	if c == nil {
		t.Fatal("no exile pick")
	}
	if err := g.ResolveChooseCards(c.ID, me.ID, nil); err != nil {
		t.Fatalf("decline: %v", err)
	}
	effectstest.PassPriorityAroundTable(t, g)
	if !effectstest.CardInPlay(g, bauble) || me.Hand.Contains(lib[0]) {
		t.Error("declining still exiled or sought")
	}
}

// --- Smog Smasher -----------------------------------------------------------

func s833OnBattlefieldNamed(g *game.Game, name string) uuid.UUID {
	for _, c := range g.BattlefieldCardsForEffect() {
		if c.Name == name {
			return c.InstanceID
		}
	}
	return uuid.Nil
}

func TestS833SmogSmasherConjuresADuplicateIntoExileLinkedToIt(t *testing.T) {
	g, me := effectstest.SpeedGame(t)
	opp := g.Seats[(g.Turn.ActiveSeat+1)%len(g.Seats)]
	smasher := effectstest.PushSpeedCard(t, g, me, "Smog Smasher", "Creature — Mutant Berserker", s833SmogOracle, 4, 4)
	victim := effectstest.B12Creature(g, opp.ID, "Their Bear", "Creature — Bear", 2, 2)
	effectstest.AttackWith(t, g, opp.ID, smasher)
	effectstest.PassPriorityAroundTable(t, g)
	effectstest.PickTriggerTarget(t, g, me.ID, victim)
	// Start your engines! triggers on the same damage: order the two.
	effectstest.AnswerAnyTriggerOrderPrompt(t, g, me.ID)
	effectstest.PassPriorityAroundTable(t, g)
	effectstest.PassPriorityAroundTable(t, g)
	src, _ := g.LookupCardForEffect(smasher)
	linked := g.ExiledWithForEffect(game.PermissionCardRef{ID: smasher, Epoch: src.ObjectEpoch})
	if len(linked) != 1 || linked[0].Name != "Their Bear" || linked[0].Owner != me.ID {
		t.Fatalf("exiled with the Smasher: %+v, want one duplicate of the Bear owned by its controller", linked)
	}
	if !effectstest.CardInPlay(g, victim) {
		t.Error("the original creature left the battlefield")
	}
}

func TestS833SmogSmasherAtMaxSpeedPutsItsCardsInWithHasteThenSacrifices(t *testing.T) {
	g, me := effectstest.SpeedGame(t)
	smasher := effectstest.PushSpeedCard(t, g, me, "Smog Smasher", "Creature — Mutant Berserker", s833SmogOracle, 4, 4)
	src, _ := g.LookupCardForEffect(smasher)
	dup := uuid.New()
	g.WithWriteLock(func() {
		g.Exile.PushTop(game.Card{InstanceID: dup, Name: "Duplicate Bear", TypeLine: "Creature — Bear", Power: 2, Toughness: 2,
			Owner: me.ID, Controller: me.ID, ExiledWith: game.PermissionCardRef{ID: smasher, Epoch: src.ObjectEpoch}})
	})
	g.SetSpeedForTest(me.ID, game.MaxSpeed)
	effectstest.AdvanceTo(t, g, game.StepBeginCombat)
	effectstest.PassPriorityAroundTable(t, g)
	entered := s833OnBattlefieldNamed(g, "Duplicate Bear")
	if entered == uuid.Nil {
		t.Fatal("the card exiled with the Smasher did not enter")
	}
	if !effectstest.EffectiveAbilitiesContain(t, g, entered, "haste") {
		t.Error("the card that entered has no haste")
	}
	effectstest.AdvanceTo(t, g, game.StepEnd)
	effectstest.PassPriorityAroundTable(t, g)
	if s833OnBattlefieldNamed(g, "Duplicate Bear") != uuid.Nil {
		t.Error("the card was not sacrificed at the end step")
	}
}

func TestS833SmogSmasherBelowMaxSpeedLeavesItsCardsInExile(t *testing.T) {
	g, me := effectstest.SpeedGame(t)
	smasher := effectstest.PushSpeedCard(t, g, me, "Smog Smasher", "Creature — Mutant Berserker", s833SmogOracle, 4, 4)
	src, _ := g.LookupCardForEffect(smasher)
	dup := uuid.New()
	g.WithWriteLock(func() {
		g.Exile.PushTop(game.Card{InstanceID: dup, Name: "Duplicate Bear", TypeLine: "Creature — Bear", Power: 2, Toughness: 2,
			Owner: me.ID, Controller: me.ID, ExiledWith: game.PermissionCardRef{ID: smasher, Epoch: src.ObjectEpoch}})
	})
	effectstest.AdvanceTo(t, g, game.StepBeginCombat)
	effectstest.PassPriorityAroundTable(t, g)
	if !effectstest.InExile(g, dup) {
		t.Error("the card left exile below max speed")
	}
}

// --- Unexpected Conversion -------------------------------------------------

func TestS833UnexpectedConversionSeeksOncePerCardThatLeftTheHand(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me, _ := s833Seats(g)
	effectstest.AdvanceToMain(t, g)
	lib := effectstest.GsSetLibrary(me,
		game.Card{Name: "Forest", TypeLine: "Basic Land — Forest"},
		game.Card{Name: "Forest", TypeLine: "Basic Land — Forest"},
		game.Card{Name: "Shock", TypeLine: "Instant", ManaCost: "{R}"},
		game.Card{Name: "Seek A", TypeLine: "Instant", ManaCost: "{U}"},
		game.Card{Name: "Seek B", TypeLine: "Sorcery", ManaCost: "{U}"},
		game.Card{Name: "Seek C", TypeLine: "Instant", ManaCost: "{U}"},
		game.Card{Name: "Island", TypeLine: "Basic Land — Island"})
	first := s833Hand(g, me, "Shock", "Instant", "{R}")
	second := s833Hand(g, me, "Shock", "Instant", "{R}")
	bear := s833Hand(g, me, "Bear", "Creature — Bear", "{1}{G}")
	effectstest.CastCatalogSpell(t, g, "Unexpected Conversion", "Sorcery", s833ConversionOracle, nil)
	effectstest.PassPriorityAroundTable(t, g)
	if !me.Hand.Contains(lib[0]) || !me.Hand.Contains(lib[1]) {
		t.Fatal("the spell did not draw two")
	}
	pick := effectstest.LatestChoiceOfKindFor(g, game.PendingChoiceChooseCards, me.ID)
	if pick == nil {
		t.Fatal("no exile pick")
	}
	for _, id := range pick.ChooseCards {
		if id == bear || id == lib[0] {
			t.Fatal("a card that is not an instant or sorcery is offered")
		}
	}
	if err := g.ResolveChooseCards(pick.ID, me.ID, []uuid.UUID{first}); err != nil {
		t.Fatalf("exile from hand: %v", err)
	}
	search := effectstest.SearchChoiceFor(g, me.ID)
	if search == nil {
		t.Fatal("no search of the hand and library")
	}
	if search.SearchZonesPending() {
		t.Fatal("the hand-and-library search asked which zones to search")
	}
	effectstest.AnswerSearchByID(t, g, me.ID, second, lib[2])
	effectstest.PassPriorityAroundTable(t, g)
	for _, id := range []uuid.UUID{first, second, lib[2]} {
		if !effectstest.InExile(g, id) {
			t.Errorf("a Shock is in %v, want exile", effectstest.ZoneOfCard(g, id))
		}
	}
	sought := 0
	for _, id := range lib[3:6] {
		if me.Hand.Contains(id) {
			sought++
		}
	}
	if sought != 2 {
		t.Errorf("sought %d instant or sorcery cards, want 2 (two cards left the hand)", sought)
	}
	if !me.Hand.Contains(bear) {
		t.Error("an unrelated card left the hand")
	}
}

func TestS833UnexpectedConversionDeclinedOnlyDraws(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me, _ := s833Seats(g)
	effectstest.AdvanceToMain(t, g)
	lib := effectstest.GsSetLibrary(me,
		game.Card{Name: "Forest", TypeLine: "Basic Land — Forest"},
		game.Card{Name: "Forest", TypeLine: "Basic Land — Forest"},
		game.Card{Name: "Seek A", TypeLine: "Instant", ManaCost: "{U}"})
	shock := s833Hand(g, me, "Shock", "Instant", "{R}")
	effectstest.CastCatalogSpell(t, g, "Unexpected Conversion", "Sorcery", s833ConversionOracle, nil)
	effectstest.PassPriorityAroundTable(t, g)
	pick := effectstest.LatestChoiceOfKindFor(g, game.PendingChoiceChooseCards, me.ID)
	if pick == nil {
		t.Fatal("no exile pick")
	}
	if err := g.ResolveChooseCards(pick.ID, me.ID, nil); err != nil {
		t.Fatalf("decline: %v", err)
	}
	if !me.Hand.Contains(shock) || me.Hand.Contains(lib[2]) || effectstest.SearchChoiceFor(g, me.ID) != nil {
		t.Error("declining still exiled, searched or sought")
	}
}

// --- Ghazbán Ogress -----------------------------------------------------------

const s833OgressOracle = "6eb03f6c-9293-4403-8bd1-5e32629fc791"

func TestS833GhazbanOgressIsRegisteredAndWhole(t *testing.T) {
	spec, ok := effects.Lookup(s833OgressOracle)
	if !ok || spec.Name != "Ghazbán Ogress" || spec.Completeness != effects.CompletenessFull || len(spec.Caveats) != 0 {
		t.Fatalf("Ghazbán Ogress: %v %+v", ok, spec)
	}
}

// s833StampWins sets each seat's games won today, as the lobby's stamp
// at Start would have.
func s833StampWins(g *game.Game, wins map[*game.Player]int) {
	g.WithWriteLock(func() {
		for p, n := range wins {
			p.GamesWonOn = map[string]int{game.Today(): n}
		}
	})
}

func s833OgressEnters(t *testing.T, g *game.Game, owner *game.Player) uuid.UUID {
	t.Helper()
	id := effectstest.EnterFromHand(t, g, owner.ID, "Ghazbán Ogress", "Creature — Ogre", s833OgressOracle)
	effectstest.PassPriorityAroundTable(t, g)
	return id
}

func s833ControllerOf(t *testing.T, g *game.Game, id uuid.UUID) uuid.UUID {
	t.Helper()
	for _, c := range g.BattlefieldCardsForEffect() {
		if c.InstanceID == id {
			return c.Controller
		}
	}
	t.Fatal("the Ogress is not on the battlefield")
	return uuid.Nil
}

func TestS833GhazbanOgressGoesToThePlayerWithTheMostWinsToday(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me, opp := s833Seats(g)
	s833StampWins(g, map[*game.Player]int{me: 1, opp: 3})
	id := s833OgressEnters(t, g, me)
	if got := s833ControllerOf(t, g, id); got != opp.ID {
		t.Errorf("controller = %v, want the opponent with 3 wins today", got)
	}
}

func TestS833GhazbanOgressStaysOnATieOrWithNoWins(t *testing.T) {
	for _, tc := range []struct {
		name    string
		me, opp int
	}{{"tie", 2, 2}, {"no wins", 0, 0}, {"you lead", 2, 1}} {
		t.Run(tc.name, func(t *testing.T) {
			g := effectstest.NewCatalogGame(t)
			me, opp := s833Seats(g)
			s833StampWins(g, map[*game.Player]int{me: tc.me, opp: tc.opp})
			id := s833OgressEnters(t, g, me)
			if got := s833ControllerOf(t, g, id); got != me.ID {
				t.Errorf("controller = %v, want you", got)
			}
		})
	}
}

// Yesterday's wins are not "that day", and this table's match game won
// today is.
func TestS833GhazbanOgressReadsOnlyTodayAndFoldsThisMatch(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me, opp := s833Seats(g)
	g.WithWriteLock(func() {
		opp.GamesWonOn = map[string]int{"2001-01-01": 5}
		me.GamesWonOn = map[string]int{game.Today(): 1}
		g.Match = &game.Match{BestOf: 3, Games: []game.MatchGame{
			{Kind: game.OutcomeWin, Winner: opp.ID, EndedOn: game.Today()},
			{Kind: game.OutcomeWin, Winner: opp.ID, EndedOn: game.Today()},
		}}
	})
	id := s833OgressEnters(t, g, me)
	if got := s833ControllerOf(t, g, id); got != opp.ID {
		t.Errorf("controller = %v, want the opponent with 2 match wins today", got)
	}
}

// --- Enigma Sphinx Avatar -----------------------------------------------------

const s833EnigmaOracle = "139efb5c-55a1-4890-9212-ac2e8ea4ee7d"

func TestS833EnigmaSphinxAvatarIsRegisteredAndWhole(t *testing.T) {
	spec, ok := effects.Lookup(s833EnigmaOracle)
	if !ok || spec.Name != "Enigma Sphinx Avatar" || spec.Completeness != effects.CompletenessFull || len(spec.Caveats) != 0 {
		t.Fatalf("Enigma Sphinx Avatar: %v %+v", ok, spec)
	}
}

func s833Artifact(name, cost string, colors ...string) game.Card {
	return game.Card{Name: name, TypeLine: "Artifact", ManaCost: cost, Colors: colors}
}

// s833EnigmaTable is a table at main phase with the Avatar and a library
// whose only colored artifact card of mana value below 2 is "Trinket".
func s833EnigmaTable(t *testing.T) (*game.Game, *game.Player, []uuid.UUID) {
	t.Helper()
	g := effectstest.NewCatalogGame(t)
	me := g.Seats[0]
	effectstest.GiveVanguard(t, g, me, s833EnigmaOracle, -1, 5)
	effectstest.AdvanceToMain(t, g)
	var lib []uuid.UUID
	g.WithWriteLock(func() {
		lib = effectstest.GsSetLibrary(me,
			s833Artifact("Bauble", "{1}"),            // colorless
			s833Artifact("Big Relic", "{2}{U}", "U"), // mana value 3, not less
			effectstest.GsForest(),                   // a land
			s833Artifact("Trinket", "{U}", "U"),      // the one
			game.Card{Name: "Spell", TypeLine: "Instant", ManaCost: "{U}", Colors: []string{"U"}},
		)
	})
	return g, me, lib
}

func s833CastBlueRelic(t *testing.T, g *game.Game, me *game.Player, name, cost string, n int) {
	t.Helper()
	c := s833Artifact(name, cost, "U")
	if err := effectstest.SocB19CastWithPool(g, me, c, "U", n, game.CastSpellParams{}); err != nil {
		t.Fatalf("cast %s: %v", name, err)
	}
}

func TestS833EnigmaSphinxAvatarOffersALesserColoredArtifactFree(t *testing.T) {
	g, me, lib := s833EnigmaTable(t)
	s833CastBlueRelic(t, g, me, "Blue Relic", "{1}{U}", 2)
	effectstest.PassPriorityAroundTable(t, g)
	effectstest.MustResolutionCastOffer(t, g, me.ID, game.MayCastKeywordFreeCast, lib[3])
	if c := effectstest.ResolutionCastOfferFor(g, me.ID); len(c.DiscardOptions) != 1 {
		t.Fatalf("offered %v, want only Trinket", c.DiscardOptions)
	}
	if err := effectstest.CastThroughResolutionCast(t, g, me.ID, lib[3], game.CastSpellParams{}); err != nil {
		t.Fatalf("free cast: %v", err)
	}
	effectstest.PassPriorityAroundTable(t, g)
	effectstest.PassPriorityAroundTable(t, g)
	if !effectstest.CardInPlay(g, lib[3]) {
		t.Error("Trinket was not cast onto the battlefield")
	}
	if me.ManaPool.Total() != 0 {
		t.Errorf("the free cast left %d mana in the pool", me.ManaPool.Total())
	}
}

func TestS833EnigmaSphinxAvatarDeclinedGoesToTheBottom(t *testing.T) {
	g, me, lib := s833EnigmaTable(t)
	s833CastBlueRelic(t, g, me, "Blue Relic", "{1}{U}", 2)
	effectstest.PassPriorityAroundTable(t, g)
	effectstest.DeclineResolutionCast(t, g, me.ID)
	if got := me.Library.Cards[0].InstanceID; got != lib[3] {
		t.Errorf("the bottom card is %v, want Trinket", got)
	}
	if me.Library.Size() != len(lib) {
		t.Errorf("library has %d cards, want %d", me.Library.Size(), len(lib))
	}
}

// Only the first colored artifact spell of the turn triggers it; a
// colorless artifact spell or a colored nonartifact spell before it does
// not use the turn's trigger.
func TestS833EnigmaSphinxAvatarTriggersOnlyOnTheFirstColoredArtifactSpell(t *testing.T) {
	g, me, _ := s833EnigmaTable(t)
	offered := func() bool {
		effectstest.PassPriorityAroundTable(t, g)
		return effectstest.ResolutionCastOfferFor(g, me.ID) != nil
	}
	if err := effectstest.SocB19CastWithPool(g, me, s833Artifact("Grey Relic", "{2}"), "U", 2, game.CastSpellParams{}); err != nil {
		t.Fatalf("cast a colorless artifact: %v", err)
	}
	if offered() {
		t.Fatal("a colorless artifact spell triggered it")
	}
	effectstest.PassPriorityAroundTable(t, g)
	if err := effectstest.SocB19CastWithPool(g, me, game.Card{Name: "Bolt", TypeLine: "Instant", ManaCost: "{1}{U}", Colors: []string{"U"}}, "U", 2, game.CastSpellParams{}); err != nil {
		t.Fatalf("cast an instant: %v", err)
	}
	if offered() {
		t.Fatal("a colored instant triggered it")
	}
	effectstest.PassPriorityAroundTable(t, g)
	s833CastBlueRelic(t, g, me, "Blue Relic", "{1}{U}", 2)
	if !offered() {
		t.Fatal("the first colored artifact spell did not trigger it")
	}
	effectstest.DeclineResolutionCast(t, g, me.ID)
	effectstest.PassPriorityAroundTable(t, g)
	effectstest.PassPriorityAroundTable(t, g)
	s833CastBlueRelic(t, g, me, "Second Relic", "{1}{U}", 2)
	if offered() {
		t.Error("the second colored artifact spell triggered it again")
	}
}

// A spell of mana value 1 leaves nothing lesser but mana value 0, and no
// colored artifact card has it: nothing is found or moved.
func TestS833EnigmaSphinxAvatarFindsNothingBelowTheSpell(t *testing.T) {
	g, me, lib := s833EnigmaTable(t)
	s833CastBlueRelic(t, g, me, "Tiny Relic", "{U}", 1)
	effectstest.PassPriorityAroundTable(t, g)
	if effectstest.ResolutionCastOfferFor(g, me.ID) != nil {
		t.Fatal("an offer was made with no lesser colored artifact card")
	}
	for i, id := range lib {
		if me.Library.Cards[len(lib)-1-i].InstanceID != id {
			t.Fatalf("the library moved: %v", me.Library.Cards)
		}
	}
}
