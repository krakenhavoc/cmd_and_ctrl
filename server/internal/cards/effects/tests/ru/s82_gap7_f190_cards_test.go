package testsru

import (
	"slices"
	"testing"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects/effectstest"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// s82_gap7_f190_cards_test.go — S82 GAP7 batches f190 and f192 (#6479):
// the double team cards, built on seam S7-15 (game/double_team.go).

const (
	f190ChampionsOracle = "628c2561-8464-49b1-bdaf-5d19f639bbd3"
	f190RabbleOracle    = "6911fbc7-03d7-4aaf-a68e-83b9d04726f9"
	f190BeetlesOracle   = "a1f1cadd-6fdb-4cce-8ad5-7ed58d098607"
	f190GnollOracle     = "207ffafa-f73d-4cc9-af4d-48b0ba6e97fb"
	f190LiaraOracle     = "8965647b-1032-4b82-825e-fcdaf2ba6f45"
	f190LizardfolkOrcl  = "f3415dda-2800-4f25-b46d-fcb07e18c0cb"
	f190MoradinOracle   = "4fb56f53-108e-4cbc-86ad-48d9cfd08e32"
	f190RangerOracle    = "c43290ec-d390-493d-9754-950a9606bddd"
	f190SoldiersOracle  = "84d5269b-6d5d-4d0d-bd12-207f359fe48c"
	f190SwornOracle     = "128bf227-c9a2-4712-a285-9b4a5efcab2a"
	f192AinokOracle     = "2579d430-e22c-4cb2-b7a6-113e8f2e4519"
	f192TwinsOracle     = "6eefc7fe-3f9d-45d6-8538-cf2ac1cb7094"
	f192SyrOracle       = "b7d76572-fa63-4514-ade3-28700c9cfde0"
)

func TestF190EveryCardIsRegisteredFull(t *testing.T) {
	for oracle, name := range map[string]string{
		f190RabbleOracle: "Genasi Rabble-Rouser", f190BeetlesOracle: "Giant Fire Beetles",
		f190GnollOracle: "Gnoll Hunting Party", f190LiaraOracle: "Liara of the Flaming Fist",
		f190LizardfolkOrcl: "Lizardfolk Librarians", f190MoradinOracle: "Moradin's Disciples",
		f190RangerOracle: "Ranger Squadron", f190SoldiersOracle: "Soldiers of the Watch",
		f190SwornOracle: "Sworn to the Legion", f192AinokOracle: "Amber-Plate Ainok",
		f192TwinsOracle: "Dragonblood Twins", f192SyrOracle: "Syr Joshua and Syr Saxon",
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
	// Champions of Tyr was a declared skip here: its boon's "enters the
	// battlefield with your choice of a +1/+1 counter, a flying counter,
	// or a lifelink counter" needed a choice made as the creature enters.
	// S9-15 (GAP9 h026) built that choice mark and the card; its tests are
	// in tests/s82m/s82_seam9_15_test.go.
	if spec, ok := effects.Lookup(f190ChampionsOracle); !ok || spec.Completeness != effects.CompletenessFull {
		t.Error("Champions of Tyr is not registered Full (S9-15)")
	}
}

// --- helpers -------------------------------------------------------------

func f190Card(g *game.Game, id uuid.UUID) (game.Card, bool) {
	var c game.Card
	var ok bool
	g.WithWriteLock(func() {
		g.RecomputeLayersIfStaleLocked()
		c, ok = g.LookupCardForEffect(id)
	})
	return c, ok
}

func f190HasAbility(g *game.Game, id uuid.UUID, kw string) bool {
	c, ok := f190Card(g, id)
	if !ok {
		return false
	}
	return slices.Contains(game.EffectiveOf(&c).Abilities, kw)
}

func f190Settle(t *testing.T, g *game.Game, me uuid.UUID) {
	t.Helper()
	for i := 0; i < 12; i++ {
		effectstest.AnswerOpenOrderingIfAny(t, g, me)
		effectstest.PassPriorityAroundTable(t, g)
		if len(g.PendingChoices) == 0 && g.Stack.Size() == 0 {
			return
		}
	}
}

// f190Conjured lists the conjured cards named `name` in a zone.
func f190Conjured(z *game.Zone, name string) []game.Card {
	var out []game.Card
	for _, c := range z.Cards {
		if c.Conjured && c.Name == name {
			out = append(out, c)
		}
	}
	return out
}

func f190Active(g *game.Game) (*game.Player, *game.Player) {
	me := g.Seats[g.Turn.ActiveSeat]
	return me, g.Seats[(g.Turn.ActiveSeat+1)%len(g.Seats)]
}

// --- double team ---------------------------------------------------------

// Soldiers of the Watch attacks: a duplicate is conjured into my hand, and
// both it and the attacker perpetually lose double team. The duplicate,
// cast, is a Soldiers of the Watch without double team, and the next
// attack conjures nothing.
func TestF190SoldiersOfTheWatchDoubleTeam(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me, opp := f190Active(g)
	soldiers := effectstest.B27Push(g, me.ID, "Soldiers of the Watch", "Creature — Human Soldier", f190SoldiersOracle, "{1}{W}", 2, 1)
	if !f190HasAbility(g, soldiers, game.KeywordDoubleTeam) {
		t.Fatal("Soldiers of the Watch has no double team")
	}
	effectstest.DeclareAttack(t, g, opp.ID, soldiers)
	f190Settle(t, g, me.ID)
	dups := f190Conjured(me.Hand, "Soldiers of the Watch")
	if len(dups) != 1 {
		t.Fatalf("%d duplicates in hand, want 1", len(dups))
	}
	dup := dups[0]
	if dup.OracleID != f190SoldiersOracle || dup.Owner != me.ID {
		t.Errorf("duplicate oracle %q owner %v", dup.OracleID, dup.Owner)
	}
	if f190HasAbility(g, dup.InstanceID, game.KeywordDoubleTeam) {
		t.Error("the duplicate in hand still has double team")
	}
	if f190HasAbility(g, soldiers, game.KeywordDoubleTeam) {
		t.Error("the attacker still has double team")
	}
	// The duplicate is cast in the second main phase and resolves: no
	// double team on the battlefield.
	effectstest.AdvanceTo(t, g, game.StepPostcombatMain)
	if err := g.CastSpell(me.ID, dup.InstanceID, game.CastSpellParams{}); err != nil {
		t.Fatalf("cast the duplicate: %v", err)
	}
	f190Settle(t, g, me.ID)
	if !effects.OnBattlefield(g, dup.InstanceID) {
		t.Fatal("the duplicate did not resolve onto the battlefield")
	}
	if f190HasAbility(g, dup.InstanceID, game.KeywordDoubleTeam) {
		t.Error("the duplicate on the battlefield has double team")
	}
}

// A token copy of a double team creature conjures nothing (the
// intervening "if it's not a token").
func TestF190DoubleTeamTokenConjuresNothing(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me, opp := f190Active(g)
	tok := effectstest.B27Push(g, me.ID, "Soldiers of the Watch", "Token Creature — Human Soldier", f190SoldiersOracle, "{1}{W}", 2, 1)
	before := me.Hand.Size()
	effectstest.DeclareAttack(t, g, opp.ID, tok)
	f190Settle(t, g, me.ID)
	if me.Hand.Size() != before {
		t.Errorf("a token's attack changed my hand from %d to %d cards", before, me.Hand.Size())
	}
}

func TestF190BeetlesAndRangerHaveTheirKeywords(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me, _ := f190Active(g)
	beetles := effectstest.B27Push(g, me.ID, "Giant Fire Beetles", "Creature — Insect", f190BeetlesOracle, "{2}{R}", 2, 2)
	ranger := effectstest.B27Push(g, me.ID, "Ranger Squadron", "Creature — Cat Ranger", f190RangerOracle, "{4}{W}{W}", 3, 4)
	for _, kw := range []string{"menace", game.KeywordDoubleTeam} {
		if !f190HasAbility(g, beetles, kw) {
			t.Errorf("Giant Fire Beetles lacks %s", kw)
		}
	}
	for _, kw := range []string{"flying", game.KeywordDoubleTeam} {
		if !f190HasAbility(g, ranger, kw) {
			t.Errorf("Ranger Squadron lacks %s", kw)
		}
	}
}

// --- Lizardfolk Librarians -----------------------------------------------

func TestF190LizardfolkLibrariansScriesTwoOnEntry(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me, _ := f190Active(g)
	effectstest.AdvanceToMain(t, g)
	effectstest.CastFromHandForTest(t, g, me, "Lizardfolk Librarians", "Creature — Lizard", "{3}{U}", f190LizardfolkOrcl, game.CastSpellParams{})
	effectstest.PassPriorityAroundTable(t, g)
	effectstest.PassPriorityAroundTable(t, g)
	var scry *game.PendingChoice
	for _, c := range g.PendingChoices {
		if c != nil && c.Chooser == me.ID && c.Kind == game.PendingChoiceScry {
			scry = c
		}
	}
	if scry == nil {
		t.Fatal("no scry prompt after Lizardfolk Librarians entered")
	}
}

// --- Moradin's Disciples -------------------------------------------------

func TestF190MoradinsDisciplesTapsAndDoublesTeams(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me, opp := f190Active(g)
	disciples := effectstest.B27Push(g, me.ID, "Moradin's Disciples", "Creature — Dwarf Cleric", f190MoradinOracle, "{3}{W}", 2, 3)
	victim := effectstest.B12Creature(g, opp.ID, "Their Bear", "Creature — Bear", 2, 2)
	effectstest.DeclareAttack(t, g, opp.ID, disciples)
	for i := 0; i < 6; i++ {
		effectstest.AnswerOpenOrderingIfAny(t, g, me.ID)
		if effectstest.LatestPickTarget(g, me.ID) != nil {
			effectstest.PickCard(t, g, me.ID, victim)
		}
		effectstest.PassPriorityAroundTable(t, g)
		if len(g.PendingChoices) == 0 && g.Stack.Size() == 0 {
			break
		}
	}
	if c, _ := f190Card(g, victim); !c.Tapped {
		t.Error("the defending player's creature is not tapped")
	}
	if n := len(f190Conjured(me.Hand, "Moradin's Disciples")); n != 1 {
		t.Errorf("%d duplicates in hand, want 1", n)
	}
}

// --- Genasi Rabble-Rouser ------------------------------------------------

func TestF190GenasiRabbleRouserPumpsOnlyItsNamesakes(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me, opp := f190Active(g)
	effectstest.AdvanceToMain(t, g)
	first := effectstest.B12Push(g, me.ID, "Genasi Rabble-Rouser", "Creature — Elemental Shaman", f190RabbleOracle, 1, 3)
	second := effectstest.B12Push(g, me.ID, "Genasi Rabble-Rouser", "Creature — Elemental Shaman", f190RabbleOracle, 1, 3)
	other := effectstest.B12Creature(g, me.ID, "Other Bear", "Creature — Bear", 2, 2)
	theirs := effectstest.B12Push(g, opp.ID, "Genasi Rabble-Rouser", "Creature — Elemental Shaman", f190RabbleOracle, 1, 3)
	effectstest.B06AddMana(me, "R")
	if err := g.ActivateCatalogAbility(me.ID, first, 0, game.ActivateAbilityParams{Strict: true}); err == nil {
		t.Fatal("{1}{R} was paid with one red mana")
	}
	effectstest.B06AddMana(me, "R")
	if err := g.ActivateCatalogAbility(me.ID, first, 0, game.ActivateAbilityParams{Strict: true}); err != nil {
		t.Fatalf("activate: %v", err)
	}
	effectstest.PassPriorityAroundTable(t, g)
	for id, want := range map[uuid.UUID]int{first: 2, second: 2, other: 2, theirs: 1} {
		if p, _ := effectstest.PtOf(t, g, id); p != want {
			t.Errorf("a creature has power %d, want %d", p, want)
		}
	}
}

// --- Gnoll Hunting Party -------------------------------------------------

func f190Cost(t *testing.T, g *game.Game, me *game.Player) int {
	t.Helper()
	id := effectstest.HandCardFull(me, "Gnoll Hunting Party", "Creature — Gnoll", "{5}{R}", f190GnollOracle, nil)
	var card game.Card
	for _, c := range me.Hand.Cards {
		if c.InstanceID == id {
			card = c
		}
	}
	price, err := g.PriceCast(me.ID, card, game.CastSpellParams{})
	if err != nil {
		t.Fatalf("PriceCast: %v", err)
	}
	return price.Total.Generic
}

func TestF190GnollHuntingPartyDiscountAndFirstStrikeOnYourTurn(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me, opp := f190Active(g)
	a := effectstest.B12Creature(g, me.ID, "Bear A", "Creature — Bear", 2, 2)
	b := effectstest.B12Creature(g, me.ID, "Bear B", "Creature — Bear", 2, 2)
	effectstest.AdvanceToMain(t, g)
	if got := f190Cost(t, g, me); got != 5 {
		t.Fatalf("no attackers: %d generic, want 5", got)
	}
	effectstest.DeclareAttack(t, g, opp.ID, a, b)
	if got := f190Cost(t, g, me); got != 3 {
		t.Errorf("two attackers: %d generic, want 3", got)
	}
	mine := effectstest.B12Push(g, me.ID, "Gnoll Hunting Party", "Creature — Gnoll", f190GnollOracle, 4, 4)
	theirs := effectstest.B12Push(g, opp.ID, "Gnoll Hunting Party", "Creature — Gnoll", f190GnollOracle, 4, 4)
	if !f190HasAbility(g, mine, "first strike") {
		t.Error("the active player's Gnoll Hunting Party has no first strike")
	}
	if f190HasAbility(g, theirs, "first strike") {
		t.Error("a Gnoll Hunting Party has first strike on its controller's opponent's turn")
	}
	if !f190HasAbility(g, theirs, game.KeywordDoubleTeam) {
		t.Error("Gnoll Hunting Party has no double team")
	}
}

// --- Liara of the Flaming Fist -------------------------------------------

func TestF190LiaraGrantsDoubleTeamOnceAtSorcerySpeed(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me, opp := f190Active(g)
	effectstest.AdvanceToMain(t, g)
	liara := effectstest.B12Push(g, me.ID, "Liara of the Flaming Fist", "Legendary Creature — Human Soldier", f190LiaraOracle, 2, 2)
	bear := effectstest.B12Creature(g, me.ID, "Grizzly Bears", "Creature — Bear", 2, 2)
	tok := effectstest.B12Creature(g, me.ID, "Soldier", "Token Creature — Soldier", 1, 1)
	activate := func(target uuid.UUID) error {
		return g.ActivateCatalogAbility(me.ID, liara, 0, game.ActivateAbilityParams{
			Strict: true, Targets: []game.TargetRef{{Kind: game.TargetCard, ID: target}},
		})
	}
	effectstest.B06AddMana(me, "C", "R", "W")
	if err := activate(tok); err == nil {
		t.Fatal("Liara targeted a token")
	}
	if err := activate(liara); err == nil {
		t.Fatal("Liara targeted herself")
	}
	if err := activate(bear); err != nil {
		t.Fatalf("activate: %v", err)
	}
	effectstest.PassPriorityAroundTable(t, g)
	if !f190HasAbility(g, bear, "first strike") || !f190HasAbility(g, bear, game.KeywordDoubleTeam) {
		t.Fatal("the target lacks first strike or double team")
	}
	effectstest.B06AddMana(me, "C", "R", "W")
	if err := activate(bear); err == nil {
		t.Error("Liara's ability was activated twice")
	}
	effectstest.DeclareAttack(t, g, opp.ID, bear)
	f190Settle(t, g, me.ID)
	if n := len(f190Conjured(me.Hand, "Grizzly Bears")); n != 1 {
		t.Fatalf("%d duplicates of the Bears in hand, want 1", n)
	}
	if f190HasAbility(g, bear, game.KeywordDoubleTeam) {
		t.Error("the Bears kept double team after it triggered")
	}
	if !f190HasAbility(g, bear, "first strike") {
		t.Error("the Bears lost first strike")
	}
}

func TestF190LiaraPumpsNamesakesAtEachCombat(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me, _ := f190Active(g)
	effectstest.B12Push(g, me.ID, "Liara of the Flaming Fist", "Legendary Creature — Human Soldier", f190LiaraOracle, 2, 2)
	twinA := effectstest.B12Creature(g, me.ID, "Twin", "Creature — Human", 2, 2)
	twinB := effectstest.B12Creature(g, me.ID, "Twin", "Creature — Human", 2, 2)
	ghost := effectstest.B12Creature(g, me.ID, "Ghost", "Creature — Spirit", 2, 2)
	effectstest.PushGraveyardPermanent(me, "Ghost", "Creature — Spirit", "{1}{W}")
	loner := effectstest.B12Creature(g, me.ID, "Loner", "Creature — Wolf", 2, 2)
	effectstest.AdvanceTo(t, g, game.StepBeginCombat)
	f190Settle(t, g, me.ID)
	for id, want := range map[uuid.UUID]int{twinA: 3, twinB: 3, ghost: 3, loner: 2} {
		if p, _ := effectstest.PtOf(t, g, id); p != want {
			t.Errorf("a creature has power %d, want %d", p, want)
		}
	}
}

// --- Sworn to the Legion -------------------------------------------------

func TestF190SwornToTheLegionGivesDoubleTeamPerpetually(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me, _ := f190Active(g)
	effectstest.AdvanceToMain(t, g)
	bear := effectstest.B12Creature(g, me.ID, "Grizzly Bears", "Creature — Bear", 2, 2)
	tok := effectstest.B12Creature(g, me.ID, "Soldier", "Token Creature — Soldier", 1, 1)
	effectstest.CastFromHandForTest(t, g, me, "Sworn to the Legion", "Enchantment", "{4}{W}{W}", f190SwornOracle, game.CastSpellParams{})
	f190Settle(t, g, me.ID)
	if c, _ := f190Card(g, bear); !slices.Contains(c.PerpetualKeywords, game.KeywordDoubleTeam) {
		t.Errorf("the Bears did not perpetually gain double team: %v", c.PerpetualKeywords)
	}
	if !f190HasAbility(g, bear, game.KeywordDoubleTeam) {
		t.Error("the Bears have no double team")
	}
	if f190HasAbility(g, tok, game.KeywordDoubleTeam) {
		t.Error("a token gained double team")
	}
	spell := effectstest.CastFromHandForTest(t, g, me, "Hill Giant", "Creature — Giant", "{3}{R}", "", game.CastSpellParams{})
	f190Settle(t, g, me.ID)
	if c, _ := f190Card(g, spell); !slices.Contains(c.PerpetualKeywords, game.KeywordDoubleTeam) {
		t.Errorf("the creature spell did not perpetually gain double team: %v", c.PerpetualKeywords)
	}
}

// --- Amber-Plate Ainok ---------------------------------------------------

func TestF192AmberPlateAinokEnduresWhenTapped(t *testing.T) {
	for _, tapped := range []bool{true, false} {
		g := effectstest.NewCatalogGame(t)
		me, _ := f190Active(g)
		ainok := effectstest.B12Push(g, me.ID, "Amber-Plate Ainok", "Creature — Dog Mercenary", f192AinokOracle, 2, 2)
		if tapped {
			g.WithWriteLock(func() { _ = g.TapTargetForEffect(ainok) })
		}
		effectstest.AdvanceTo(t, g, game.StepPostcombatMain)
		triggered := effectstest.TriggerOnStack(g, ainok) != nil
		for _, p := range g.PendingTriggers {
			if p.SourceCardID == ainok {
				triggered = true
			}
		}
		if triggered != tapped {
			t.Fatalf("tapped=%v: triggered=%v", tapped, triggered)
		}
		if !tapped {
			continue
		}
		effectstest.PassPriorityAroundTable(t, g)
		if effectstest.LatestOptionPickFor(g, me.ID) == nil {
			t.Fatal("no endure choice")
		}
		effectstest.AnswerOptionPick(t, g, me.ID, 1) // index 1: the counter
		f190Settle(t, g, me.ID)
		if c, _ := f190Card(g, ainok); c.Counters[game.CounterPlusOne] != 1 {
			t.Errorf("Ainok has %d +1/+1 counters, want 1", c.Counters[game.CounterPlusOne])
		}
	}
}

// --- Dragonblood Twins ---------------------------------------------------

func TestF192DragonbloodTwinsFlurry(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me, _ := f190Active(g)
	effectstest.AdvanceToMain(t, g)
	twins := effectstest.B12Push(g, me.ID, "Dragonblood Twins", "Creature — Human Monk", f192TwinsOracle, 2, 2)
	effectstest.CastFromHandForTest(t, g, me, "Grizzly Bears", "Creature — Bear", "{1}{G}", "", game.CastSpellParams{})
	f190Settle(t, g, me.ID)
	if p, tt := effectstest.PtOf(t, g, twins); p != 2 || tt != 2 || f190HasAbility(g, twins, "flying") {
		t.Fatalf("after one spell: %d/%d flying=%v", p, tt, f190HasAbility(g, twins, "flying"))
	}
	effectstest.CastFromHandForTest(t, g, me, "Hill Giant", "Creature — Giant", "{3}{R}", "", game.CastSpellParams{})
	f190Settle(t, g, me.ID)
	if p, tt := effectstest.PtOf(t, g, twins); p != 4 || tt != 4 {
		t.Errorf("after the second spell: %d/%d, want 4/4", p, tt)
	}
	if !f190HasAbility(g, twins, "flying") {
		t.Error("no flying after the second spell")
	}
}

// --- Syr Joshua and Syr Saxon --------------------------------------------

func TestF192SyrJoshuaAndSyrSaxonPairAndBattleCry(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me, opp := f190Active(g)
	const name, typeLine = "Syr Joshua and Syr Saxon", "Legendary Creature — Human Knight"
	a := effectstest.B12Push(g, me.ID, name, typeLine, f192SyrOracle, 2, 3)
	b := effectstest.B12Push(g, me.ID, name, typeLine, f192SyrOracle, 2, 3)
	bear := effectstest.B12Creature(g, me.ID, "Grizzly Bears", "Creature — Bear", 2, 2)
	g.RunStateChecksForTest()
	if !effects.OnBattlefield(g, a) || !effects.OnBattlefield(g, b) {
		t.Fatal("the legend rule applied to the pair")
	}
	if !f190HasAbility(g, a, "battle cry") || !f190HasAbility(g, b, "battle cry") {
		t.Fatal("each of the pair should have battle cry from the other")
	}
	effectstest.DeclareAttack(t, g, opp.ID, a, b, bear)
	f190Settle(t, g, me.ID)
	// Each Syr's battle cry gives every OTHER attacker +1/+0: the Bears get
	// +2, each Syr +1 from the other.
	for id, want := range map[uuid.UUID]int{a: 3, b: 3, bear: 4} {
		if p, _ := effectstest.PtOf(t, g, id); p != want {
			t.Errorf("an attacker has power %d, want %d", p, want)
		}
	}
	// A third legendary one breaks the pair: the legend rule applies and
	// asks me which to keep.
	effectstest.B12Push(g, me.ID, name, typeLine, f192SyrOracle, 2, 3)
	g.RunStateChecksForTest()
	asked := false
	for _, c := range g.PendingChoices {
		if c != nil && c.Chooser == me.ID && c.Kind == game.PendingChoiceLegendRule {
			asked = true
		}
	}
	if !asked {
		t.Error("with three, the legend rule did not apply")
	}
}
