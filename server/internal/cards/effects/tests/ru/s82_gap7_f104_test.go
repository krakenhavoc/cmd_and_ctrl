package testsru

import (
	"testing"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects/effectstest"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// s82_gap7_f104_test.go — GAP7 batch f104 (#6479): seam S7-03, seek, and
// the Historic Horizons seek cards. Every test plays the real catalog
// entry through the real cast, activation and trigger paths.

const (
	f104BlackGate  = "0c4f9284-8b68-46c1-913c-9bd5b2653d06"
	f104GreenGate  = "eb64ece7-e75f-4812-89cc-9522beb5219e"
	f104BlueGate   = "357132e0-1d8d-4d2d-a73d-b3e0f4196310"
	f104RedGate    = "d95a2bc0-011a-4506-88ce-d950585f44e2"
	f104WhiteGate  = "ee6fe023-5917-4055-b379-0d3958b40ce7"
	f104Kardum     = "b0d26fe5-9669-4ecd-8df7-9c1dc1a12254"
	f104Knowledge  = "5a335534-f2de-4c9a-8584-1bb9b301034d"
	f104Signature  = "9aa6d116-b7a0-4f3a-90fc-5bbee8c0c3da"
	f104Sune       = "2728b2d4-a207-4a2a-aa66-4d9c8865b26d"
	f104Verdant    = "ce65e82b-2849-418d-8965-86765388e4be"
	f104PulseField = "fc401c08-514d-43ea-9f57-6c3afe7c2652" // Pulse of the Fields, a catalog instant
)

func TestF104CardsAreRegisteredFull(t *testing.T) {
	for oracle, name := range map[string]string{
		f104BlackGate: "Gate of the Black Dragon", f104GreenGate: "Gate to Manorborn", f104BlueGate: "Gate to Seatower",
		f104RedGate: "Gate to Tumbledown", f104WhiteGate: "Gate to the Citadel", f104Kardum: "Kardum, Patron of Flames",
		f104Knowledge: "Seek New Knowledge", f104Signature: "Signature Spells", f104Sune: "Sune's Intervention",
		f104Verdant: "Verdant Rejuvenation",
	} {
		effectstest.StdRegisteredFull(t, oracle, name)
	}
}

// f104Library replaces p's library with cards, top first.
func f104Library(p *game.Player, cards ...game.Card) []uuid.UUID {
	return effectstest.GsSetLibrary(p, cards...)
}

func f104Land(name string) game.Card {
	return game.Card{Name: name, TypeLine: "Basic Land — Forest"}
}

func f104Spell(name, typeLine, cost string) game.Card {
	return game.Card{Name: name, TypeLine: typeLine, ManaCost: cost}
}

func f104LibraryIDs(p *game.Player) []uuid.UUID {
	var ids []uuid.UUID
	for _, c := range p.Library.Cards {
		ids = append(ids, c.InstanceID)
	}
	return ids
}

func f104Without(ids []uuid.UUID, gone uuid.UUID) []uuid.UUID {
	var out []uuid.UUID
	for _, id := range ids {
		if id != gone {
			out = append(out, id)
		}
	}
	return out
}

func f104SameOrder(a, b []uuid.UUID) bool {
	if len(a) != len(b) {
		return false
	}
	for i := range a {
		if a[i] != b[i] {
			return false
		}
	}
	return true
}

func f104Count(ids []uuid.UUID, in func(uuid.UUID) bool) int {
	n := 0
	for _, id := range ids {
		if in(id) {
			n++
		}
	}
	return n
}

// f104Gate puts the Gate on the battlefield untapped, gives its
// controller {3}{C} and activates the seek.
func f104ActivateGate(t *testing.T, g *game.Game, me *game.Player, gate uuid.UUID, color string) {
	t.Helper()
	effectstest.ApaMana(me, color, "C", "C", "C")
	effectstest.ApaActivate(t, g, me, gate, 0, game.ActivateAbilityParams{})
}

// --- the seam, through the Gates ---

func TestF104GateSeeksTheOnlyNonlandCardIntoTheHandWithoutShuffling(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me := g.Seats[0]
	effectstest.AdvanceToMain(t, g)
	ids := f104Library(me, f104Land("Forest A"), f104Land("Forest B"), f104Spell("Opt", "Instant", "{U}"), f104Land("Forest C"))
	gate := effectstest.ApaPush(g, me.ID, me.ID, game.Card{Name: "Gate of the Black Dragon", OracleID: f104BlackGate, TypeLine: "Land — Swamp Gate"})
	before := f104LibraryIDs(me)
	f104ActivateGate(t, g, me, gate, "B")
	if !me.Hand.Contains(ids[2]) {
		t.Fatal("the nonland card was not sought into the hand")
	}
	if got, want := f104LibraryIDs(me), f104Without(before, ids[2]); !f104SameOrder(got, want) {
		t.Errorf("the library is %v, want the lands left in order %v (a seek does not shuffle)", got, want)
	}
	if !effectstest.ApaLive(g, gate).Tapped {
		t.Error("the Gate did not tap as its cost")
	}
}

func TestF104GateFindsNothingInALibraryOfLands(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me := g.Seats[0]
	effectstest.AdvanceToMain(t, g)
	f104Library(me, f104Land("Forest A"), f104Land("Forest B"))
	hand := len(me.Hand.Cards)
	gate := effectstest.ApaPush(g, me.ID, me.ID, game.Card{Name: "Gate to Manorborn", OracleID: f104GreenGate, TypeLine: "Land — Forest Gate"})
	f104ActivateGate(t, g, me, gate, "G")
	if len(me.Hand.Cards) != hand || len(me.Library.Cards) != 2 {
		t.Errorf("hand %d (was %d), library %d (was 2): a seek with no match moves nothing", len(me.Hand.Cards), hand, len(me.Library.Cards))
	}
}

func TestF104GateActivatesOnlyOnce(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me := g.Seats[0]
	effectstest.AdvanceToMain(t, g)
	f104Library(me, f104Spell("Opt", "Instant", "{U}"), f104Spell("Shock", "Instant", "{R}"))
	gate := effectstest.ApaPush(g, me.ID, me.ID, game.Card{Name: "Gate to Seatower", OracleID: f104BlueGate, TypeLine: "Land — Island Gate"})
	f104ActivateGate(t, g, me, gate, "U")
	g.WithWriteLock(func() { effectstest.FindBattlefieldCardForTest(g, gate).Tapped = false })
	effectstest.ApaMana(me, "U", "C", "C", "C")
	if err := g.ActivateCatalogAbility(me.ID, gate, 0, game.ActivateAbilityParams{Strict: true}); err == nil {
		t.Error("the Gate's seek was activated a second time")
	}
}

func TestF104GateEntersTapped(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	gate := effectstest.PlayLandFromHand(t, g, "Gate to Tumbledown", f104RedGate)
	if c := effectstest.FindBattlefieldCardForTest(g, gate); c == nil || !c.Tapped {
		t.Error("the Gate did not enter tapped")
	}
}

// TestF104SeekReplaysTheSameCardFromTheSameState is ADR 0054's promise for
// the seam: the pick comes from the keyed, persisted stream, so the same
// game state (an undo, a restore) seeks the same card, and only a card
// that matches.
func TestF104SeekReplaysTheSameCardFromTheSameState(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me := g.Seats[0]
	effectstest.AdvanceToMain(t, g)
	var cards []game.Card
	for _, n := range []string{"A", "B", "C", "D", "E", "F", "G", "H"} {
		cards = append(cards, f104Spell("Spell "+n, "Sorcery", "{1}"), f104Land("Land "+n))
	}
	f104Library(me, cards...)
	gate := effectstest.ApaPush(g, me.ID, me.ID, game.Card{Name: "Gate to the Citadel", OracleID: f104WhiteGate, TypeLine: "Land — Plains Gate"})
	twin := g.Clone()
	sought := func(g *game.Game) uuid.UUID {
		me := g.Seats[0]
		before := map[uuid.UUID]bool{}
		for _, c := range me.Hand.Cards {
			before[c.InstanceID] = true
		}
		f104ActivateGate(t, g, me, gate, "W")
		var got []uuid.UUID
		for _, c := range me.Hand.Cards {
			if !before[c.InstanceID] {
				got = append(got, c.InstanceID)
				if c.IsLand() {
					t.Errorf("the seek found a land, %s", c.Name)
				}
			}
		}
		if len(got) != 1 {
			t.Fatalf("%d cards sought, want 1", len(got))
		}
		return got[0]
	}
	if a, b := sought(g), sought(twin); a != b {
		t.Errorf("the same state sought %v and %v", a, b)
	}
}

// --- Seek New Knowledge ---

func TestF104SeekNewKnowledgeSeeksTwoThenTucksAChosenCard(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me := g.Seats[0]
	ids := f104Library(me, f104Land("Forest A"), f104Spell("Opt", "Instant", "{U}"), f104Land("Forest B"),
		f104Spell("Bear", "Creature — Bear", "{1}{G}"), f104Land("Forest C"))
	effectstest.CastCatalogSpell(t, g, "Seek New Knowledge", "Instant", f104Knowledge, nil)
	effectstest.PassPriorityAroundTable(t, g)
	if !me.Hand.Contains(ids[1]) || !me.Hand.Contains(ids[3]) {
		t.Fatal("the two nonland cards were not sought into the hand")
	}
	c := effectstest.ChooseCardsChoiceFor(g, me.ID)
	if c == nil {
		t.Fatal("no prompt to put a card from the hand on the bottom")
	}
	if c.ChooseMin != 1 || c.ChooseMax != 1 || len(c.ChooseCards) != len(me.Hand.Cards) {
		t.Errorf("the pick is %d–%d over %d cards, want exactly one of the %d in hand", c.ChooseMin, c.ChooseMax, len(c.ChooseCards), len(me.Hand.Cards))
	}
	effectstest.AnswerChooseCards(t, g, me.ID, ids[1])
	lib := me.Library.Cards
	if len(lib) != 4 || lib[0].InstanceID != ids[1] {
		t.Errorf("the chosen card is not on the bottom of the library")
	}
	if me.Hand.Contains(ids[1]) || !me.Hand.Contains(ids[3]) {
		t.Error("the hand is wrong after the tuck")
	}
}

func TestF104SeekNewKnowledgeSeeksWhatThereIs(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me := g.Seats[0]
	for _, seat := range g.Seats {
		seat.Hand.Cards = nil
	}
	ids := f104Library(me, f104Land("Forest A"), f104Spell("Opt", "Instant", "{U}"))
	effectstest.CastCatalogSpell(t, g, "Seek New Knowledge", "Instant", f104Knowledge, nil)
	effectstest.PassPriorityAroundTable(t, g)
	if len(me.Hand.Cards) != 1 || !me.Hand.Contains(ids[1]) {
		t.Fatalf("hand %d, want the one nonland card", len(me.Hand.Cards))
	}
	effectstest.AnswerChooseCards(t, g, me.ID, ids[1])
	if len(me.Hand.Cards) != 0 || len(me.Library.Cards) != 2 {
		t.Errorf("hand %d, library %d after the tuck, want 0 and 2", len(me.Hand.Cards), len(me.Library.Cards))
	}
}

// --- Sune's Intervention ---

func TestF104SunesInterventionSeeksOnlyANonlandPermanentOfValueThreeOrLess(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me := g.Seats[0]
	ids := f104Library(me,
		f104Land("Forest"),
		f104Spell("Cheap Instant", "Instant", "{W}"),
		f104Spell("Big Bear", "Creature — Bear", "{3}{G}"),
		f104Spell("Small Bear", "Creature — Bear", "{1}{G}"),
		f104Spell("Big Glyph", "Enchantment", "{2}{W}{W}"),
	)
	effectstest.CastModal(t, g, "Sune's Intervention", "Instant", f104Sune, []int{1}, nil)
	effectstest.PassPriorityAroundTable(t, g)
	if !me.Hand.Contains(ids[3]) {
		t.Fatal("the one nonland permanent card of mana value 3 or less was not sought")
	}
	for _, i := range []int{0, 1, 2, 4} {
		if me.Hand.Contains(ids[i]) {
			t.Errorf("library card %d was sought", i)
		}
	}
}

func TestF104SunesInterventionKnightsAndLife(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me, opp := g.Seats[0], g.Seats[1]
	life := opp.Life
	effectstest.CastModal(t, g, "Sune's Intervention", "Instant", f104Sune, []int{0, 4}, []game.TargetRef{effectstest.PlayerTarget(opp.ID)})
	effectstest.PassPriorityAroundTable(t, g)
	knights := 0
	g.ReadSnapshot(func() {
		for _, c := range g.BattlefieldCardsForEffect() {
			if c.Controller == me.ID && c.IsToken() && c.HasSubtype("Knight") && c.Power == 2 && c.Toughness == 2 {
				knights++
			}
		}
	})
	if knights != 2 {
		t.Errorf("%d 2/2 Knight tokens, want 2", knights)
	}
	if opp.Life != life+3 {
		t.Errorf("the target player is at %d, want %d", opp.Life, life+3)
	}
}

func TestF104SunesInterventionDestroysAnArtifactAndAnEnchantment(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	opp := g.Seats[1]
	art := effectstest.B12Permanent(g, opp.ID, "Rock", "Artifact")
	ench := effectstest.B12Permanent(g, opp.ID, "Glyph", "Enchantment")
	effectstest.CastModal(t, g, "Sune's Intervention", "Instant", f104Sune, []int{2, 3},
		[]game.TargetRef{{Kind: game.TargetCard, ID: art}, {Kind: game.TargetCard, ID: ench}})
	effectstest.PassPriorityAroundTable(t, g)
	if !opp.Graveyard.Contains(art) || !opp.Graveyard.Contains(ench) {
		t.Error("the artifact and the enchantment were not destroyed")
	}
}

// --- Verdant Rejuvenation ---

func TestF104VerdantRejuvenationSeeksXOntoTheBattlefield(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me := g.Seats[0]
	effectstest.PushCostedPermanentForTest(g, me.ID, "Three Drop", "Creature — Bear", "{2}{G}")
	effectstest.PushCostedPermanentForTest(g, me.ID, "One Drop", "Creature — Elf", "{G}")
	ids := f104Library(me,
		f104Land("Forest"),
		f104Spell("Instant", "Instant", "{G}"),
		f104Spell("Bear A", "Creature — Bear", "{1}{G}"),
		f104Spell("Glyph", "Enchantment", "{1}{W}"),
		f104Spell("Bear B", "Creature — Bear", "{1}{G}"),
		f104Spell("Bear C", "Creature — Bear", "{1}{G}"),
	)
	effectstest.CastCatalogSpell(t, g, "Verdant Rejuvenation", "Sorcery", f104Verdant, nil)
	effectstest.PassPriorityAroundTable(t, g)
	onField := func(id uuid.UUID) bool {
		c := effectstest.FindBattlefieldCardForTest(g, id)
		return c != nil && c.Controller == me.ID
	}
	if n := f104Count(ids[2:], onField); n != 3 {
		t.Errorf("%d of the four matching cards entered, want X = 3", n)
	}
	if onField(ids[0]) || onField(ids[1]) || !effectstest.LibraryContains(me, ids[0]) || !effectstest.LibraryContains(me, ids[1]) {
		t.Error("a land or an instant was sought")
	}
}

func TestF104VerdantRejuvenationWithNoCreaturesSeeksNothing(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me := g.Seats[0]
	f104Library(me, f104Spell("Bear A", "Creature — Bear", "{1}{G}"), f104Spell("Bear B", "Creature — Bear", "{1}{G}"))
	effectstest.CastCatalogSpell(t, g, "Verdant Rejuvenation", "Sorcery", f104Verdant, nil)
	effectstest.PassPriorityAroundTable(t, g)
	if len(me.Library.Cards) != 2 {
		t.Errorf("library %d, want 2: X is 0 with no creatures", len(me.Library.Cards))
	}
}

// --- Signature Spells ---

func f104ExiledWith(g *game.Game, source uuid.UUID) []uuid.UUID {
	var out []uuid.UUID
	g.WithWriteLock(func() {
		c := effectstest.FindBattlefieldCardForTest(g, source)
		if c == nil {
			return
		}
		for _, e := range g.ExiledWithForEffect(game.PermissionCardRef{ID: c.InstanceID, Epoch: c.ObjectEpoch}) {
			out = append(out, e.InstanceID)
		}
	})
	return out
}

func TestF104SignatureSpellsExilesTwoSoughtSpellsLinked(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me := g.Seats[0]
	ids := f104Library(me,
		f104Spell("Three Instant A", "Instant", "{1}{U}{U}"),
		f104Spell("Two Instant", "Instant", "{1}{U}"),
		f104Spell("Three Creature", "Creature — Bear", "{2}{G}"),
		f104Spell("Three Sorcery", "Sorcery", "{2}{R}"),
		f104Spell("Three Instant B", "Instant", "{2}{U}"),
	)
	ss := effectstest.CastCatalogSpell(t, g, "Signature Spells", "Enchantment", f104Signature, nil)
	effectstest.PassPriorityAroundTable(t, g)
	effectstest.PassPriorityAroundTable(t, g)
	linked := f104ExiledWith(g, ss)
	if len(linked) != 2 {
		t.Fatalf("%d cards exiled with Signature Spells, want 2", len(linked))
	}
	matches := map[uuid.UUID]bool{ids[0]: true, ids[3]: true, ids[4]: true}
	for _, id := range linked {
		if !matches[id] {
			t.Errorf("exiled %v, which is not an instant or sorcery with mana value 3", id)
		}
		if c := effectstest.GsExiled(g, id); c == nil || c.FaceDown {
			t.Errorf("exiled card %v is not face up in exile", id)
		}
	}
	if !effectstest.LibraryContains(me, ids[1]) || !effectstest.LibraryContains(me, ids[2]) {
		t.Error("a card without the quality left the library")
	}
}

func TestF104SignatureSpellsCopiesAndCastsAnExiledCardAtUpkeep(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me := g.Seats[0]
	pulse := game.Card{Name: "Pulse of the Fields", TypeLine: "Instant", OracleID: f104PulseField, ManaCost: "{1}{W}{W}"}
	ids := f104Library(me, pulse, f104Land("Forest"))
	effectstest.CastCatalogSpell(t, g, "Signature Spells", "Enchantment", f104Signature, nil)
	effectstest.PassPriorityAroundTable(t, g)
	effectstest.PassPriorityAroundTable(t, g)
	if !effectstest.InExile(g, ids[0]) {
		t.Fatal("the only matching card was not exiled")
	}
	life := me.Life
	effectstest.AdvanceToUpkeepOfSeat(t, g, 0)
	effectstest.AnswerLatestTriggerPrompt(t, g, me.ID, true)
	effectstest.PassPriorityAroundTable(t, g)
	cp := effectstest.CopyOf(t, g, "Pulse of the Fields")
	if err := effectstest.CastCopy(g, me.ID, cp.InstanceID, true); err != nil {
		t.Fatalf("casting the copy free: %v", err)
	}
	effectstest.PassPriorityAroundTable(t, g)
	if me.Life != life+4 {
		t.Errorf("life %d → %d, want the copy to gain 4", life, me.Life)
	}
	if !effectstest.InExile(g, ids[0]) {
		t.Error("the exiled card left exile")
	}
}

// --- Kardum, Patron of Flames ---

func f104KardumAttacks(t *testing.T, g *game.Game, kardum uuid.UUID) {
	t.Helper()
	effectstest.AdvanceTo(t, g, game.StepBeginCombat)
	effectstest.PassPriorityAroundTable(t, g)
	effectstest.AdvanceTo(t, g, game.StepDeclareAttackers)
	if err := g.DeclareAttacker(kardum, g.Seats[1].ID); err != nil {
		t.Fatalf("DeclareAttacker: %v", err)
	}
	effectstest.LockInAttacks(t, g)
	effectstest.PassPriorityAroundTable(t, g)
}

func TestF104KardumExilesASoughtCardOfItsFlameCountFaceDown(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me := g.Seats[g.Turn.ActiveSeat]
	ids := f104Library(me, f104Land("Forest"), f104Spell("Two", "Sorcery", "{1}{R}"), f104Spell("One", "Instant", "{R}"))
	kardum := effectstest.B12Push(g, me.ID, "Kardum, Patron of Flames", "Legendary Creature — Demon", f104Kardum, 4, 3)
	f104KardumAttacks(t, g, kardum)
	if n := effectstest.FindBattlefieldCardForTest(g, kardum).Counters["flame"]; n != 1 {
		t.Fatalf("%d flame counters, want 1", n)
	}
	linked := f104ExiledWith(g, kardum)
	if len(linked) != 1 || linked[0] != ids[2] {
		t.Fatalf("exiled with Kardum %v, want the mana value 1 card", linked)
	}
	if c := effectstest.GsExiled(g, ids[2]); c == nil || !c.FaceDown {
		t.Error("the card is not exiled face down")
	}
	if !effectstest.LibraryContains(me, ids[0]) || !effectstest.LibraryContains(me, ids[1]) {
		t.Error("a card of another mana value left the library")
	}
}

func TestF104KardumWithNoCardOfThatValueExilesNothing(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me := g.Seats[g.Turn.ActiveSeat]
	f104Library(me, f104Spell("Two", "Sorcery", "{1}{R}"))
	kardum := effectstest.B12Push(g, me.ID, "Kardum, Patron of Flames", "Legendary Creature — Demon", f104Kardum, 4, 3)
	f104KardumAttacks(t, g, kardum)
	if len(me.Library.Cards) != 1 || len(f104ExiledWith(g, kardum)) != 0 {
		t.Error("a card was exiled though none has mana value 1")
	}
}

func TestF104KardumDiesReturnsTheCardsThenDiscardsThemAtYourNextEndStep(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	seat := g.Turn.ActiveSeat
	me := g.Seats[seat]
	ids := f104Library(me, f104Spell("One", "Instant", "{R}"), f104Land("Forest"))
	kardum := effectstest.B12Push(g, me.ID, "Kardum, Patron of Flames", "Legendary Creature — Demon", f104Kardum, 4, 3)
	f104KardumAttacks(t, g, kardum)
	if !effectstest.InExile(g, ids[0]) {
		t.Fatal("the attack trigger exiled nothing")
	}
	effectstest.AdvanceTo(t, g, game.StepPostcombatMain)
	effectstest.KillCreature(t, g, me.ID, kardum)
	effectstest.PassPriorityAroundTable(t, g)
	if !me.Hand.Contains(ids[0]) {
		t.Fatal("the dies trigger did not put the exiled card into the hand")
	}
	effectstest.AdvanceToEndStep(t, g)
	effectstest.PassPriorityAroundTable(t, g)
	if !me.Hand.Contains(ids[0]) {
		t.Fatal("the card was discarded at this turn's end step, not the next turn's")
	}
	effectstest.AdvanceToNextSeatsTurn(t, g)
	effectstest.AdvanceToEndStepOf(t, g, seat)
	effectstest.PassPriorityAroundTable(t, g)
	if me.Hand.Contains(ids[0]) || !me.Graveyard.Contains(ids[0]) {
		t.Error("the card was not discarded at the end step of your next turn")
	}
}

func TestF104KardumDiesKeepsTheCardsAnotherPlayerOwnsInExile(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me, opp := g.Seats[g.Turn.ActiveSeat], g.Seats[(g.Turn.ActiveSeat+1)%len(g.Seats)]
	ids := f104Library(me, f104Spell("One", "Instant", "{R}"))
	kardum := effectstest.B12Push(g, me.ID, "Kardum, Patron of Flames", "Legendary Creature — Demon", f104Kardum, 4, 3)
	f104KardumAttacks(t, g, kardum)
	g.WithWriteLock(func() {
		for i := range g.Exile.Cards {
			if g.Exile.Cards[i].InstanceID == ids[0] {
				g.Exile.Cards[i].Owner = opp.ID
			}
		}
	})
	effectstest.AdvanceTo(t, g, game.StepPostcombatMain)
	effectstest.KillCreature(t, g, me.ID, kardum)
	effectstest.PassPriorityAroundTable(t, g)
	if me.Hand.Contains(ids[0]) || opp.Hand.Contains(ids[0]) || !effectstest.InExile(g, ids[0]) {
		t.Error("a card another player owns left exile")
	}
	if len(g.DelayedTriggers) != 0 {
		t.Error("a discard was scheduled with no card put into the hand")
	}
}

func TestF104KardumLeavingBeforeItsAttackTriggerStillSeeksByLastKnownCounters(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me := g.Seats[g.Turn.ActiveSeat]
	ids := f104Library(me, f104Spell("Zero", "Artifact", "{0}"), f104Spell("One", "Instant", "{R}"))
	kardum := effectstest.B12Push(g, me.ID, "Kardum, Patron of Flames", "Legendary Creature — Demon", f104Kardum, 4, 3)
	effectstest.AdvanceTo(t, g, game.StepBeginCombat)
	effectstest.PassPriorityAroundTable(t, g)
	effectstest.AdvanceTo(t, g, game.StepDeclareAttackers)
	if err := g.DeclareAttacker(kardum, g.Seats[1].ID); err != nil {
		t.Fatalf("DeclareAttacker: %v", err)
	}
	effectstest.LockInAttacks(t, g)
	if effectstest.TriggerOnStack(g, kardum) == nil {
		t.Fatal("no attack trigger on the stack")
	}
	effectstest.ExileCreature(t, g, kardum)
	effectstest.PassPriorityAroundTable(t, g)
	// It had no flame counter as it last existed, so the seek is for a
	// card with mana value 0, exiled linked to nothing.
	if !effectstest.InExile(g, ids[0]) || !effectstest.LibraryContains(me, ids[1]) {
		t.Fatal("the seek did not read Kardum's last-known flame counters (none)")
	}
	if c := effectstest.GsExiled(g, ids[0]); c == nil || !c.FaceDown || c.ExiledWith.ID != uuid.Nil {
		t.Error("the card is not exiled face down and unlinked")
	}
}
