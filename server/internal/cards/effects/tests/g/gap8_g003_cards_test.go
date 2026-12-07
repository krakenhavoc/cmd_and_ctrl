package testsg

import (
	"testing"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects/effectstest"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

const (
	g3Terror   = "b0a4bbfe-cb61-4624-ac83-b50bae352d10"
	g3Sparring = "20f917f4-4430-4d91-8b31-8473a8f0baea"
	g3Lizard   = "89e00b4b-2e26-4cc2-bc8a-e62b6703d55e"
	g3Grief    = "a8ed25e1-b95c-469e-865f-738b09a7f56f"
	g3Rebel    = "2c582cc7-95c3-492d-9832-075e1e64bccb"
	g3Myco     = "422f0c13-6bd5-40d1-af03-00af5c01780e"
	g3Math     = "22463f1b-4331-4200-bf11-49a5a2cdc9b3"
	g3Left     = "9befbb7e-a44d-448a-802f-5a0cfa616d91"
	g3Bus      = "bb880c24-2c75-4f27-b2e0-2b44309f5a17"
)

func g3Find(g *game.Game, id uuid.UUID) game.Card {
	var c game.Card
	g.WithWriteLock(func() {
		g.RecomputeLayersIfStaleLocked()
		c, _ = g.LookupCardForEffect(id)
	})
	return c
}

// g3TryCast puts a card in the hand and casts it, answering the cast's error.
func g3TryCast(g *game.Game, p *game.Player, name, typeLine, cost, oracle string, params game.CastSpellParams) (uuid.UUID, error) {
	id := uuid.New()
	g.WithWriteLock(func() {
		p.Hand.PushTop(game.Card{InstanceID: id, Name: name, TypeLine: typeLine, ManaCost: cost, OracleID: oracle, Owner: p.ID, Controller: p.ID})
	})
	return id, g.CastSpell(p.ID, id, params)
}

func TestG003CardsAreFullWithNoCaveats(t *testing.T) {
	for oracle, name := range map[string]string{
		g3Terror:   "Sheoldred's Terror",
		g3Sparring: "The Goblin Sparring Grounds",
		g3Lizard:   "The Lorwyn Lizard",
		g3Grief:    "The Five Stages of Grief",
		g3Rebel:    "The Rebellious Intelligence",
		g3Myco:     "Mycosynthwave",
		g3Math:     "Math is for Blockers (Plane)",
		g3Left:     "Finally! Left-Handed Magic Cards",
		g3Bus:      "The Bus Runner",
	} {
		spec, ok := effects.Lookup(oracle)
		if !ok {
			t.Errorf("%s is not in the catalog", name)
			continue
		}
		if spec.Name != name || spec.Completeness != effects.CompletenessFull || len(spec.Caveats) != 0 {
			t.Errorf("%s: name %q, completeness %v, caveats %v", name, spec.Name, spec.Completeness, spec.Caveats)
		}
	}
}

// --- The Goblin Sparring Grounds ---------------------------------------------

func TestG003SparringGroundsEntersTappedAndGivesGoblinSpellsAnExperienceCounter(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me := g.Seats[0]
	land := effectstest.PushCatalogPermanent(g, me.ID, "The Goblin Sparring Grounds", "Legendary Land", g3Sparring, false)
	effectstest.AdvanceToMain(t, g)
	for _, tc := range []struct {
		name, typeLine string
		want           int
	}{{"Plain Bear", "Creature — Bear", 0}, {"Goblin Raider", "Creature — Goblin Warrior", 1}} {
		g.WithWriteLock(func() { effectstest.FindBattlefieldCardForTest(g, land).Tapped = false })
		before := effects.ExperienceCounters(g, me.ID)
		if err := g.ActivateManaAbility(me.ID, land, 0, game.ManaAbilityParams{}); err != nil {
			t.Fatalf("tap for mana: %v", err)
		}
		effectstest.B10ResolveAllManaPicks(t, g, me.ID, "R")
		effectstest.CastFromHandForTest(t, g, me, tc.name, tc.typeLine, "{R}", "", game.CastSpellParams{})
		effectstest.PassPriorityAroundTable(t, g)
		if got := effects.ExperienceCounters(g, me.ID) - before; got != tc.want {
			t.Errorf("%s: %d experience counters gained, want %d", tc.name, got, tc.want)
		}
	}
}

func TestG003SparringGroundsEntersTapped(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me := g.Seats[0]
	me.Hand.PushTop(game.Card{InstanceID: uuid.New(), Name: "The Goblin Sparring Grounds", TypeLine: "Legendary Land", OracleID: g3Sparring, Owner: me.ID, Controller: me.ID})
	id := me.Hand.Cards[len(me.Hand.Cards)-1].InstanceID
	if err := g.MoveCardByID(game.ZoneRef{Kind: game.ZoneHand, Owner: me.ID}, game.ZoneRef{Kind: game.ZoneBattlefield}, id); err != nil {
		t.Fatalf("enter: %v", err)
	}
	if !effectstest.RvBattlefieldCard(g, id).Tapped {
		t.Error("the land entered untapped")
	}
}

func TestG003SparringGroundsBecomesAGoblinCreatureAsBigAsYourExperience(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me := g.Seats[0]
	land := effectstest.PushCatalogPermanent(g, me.ID, "The Goblin Sparring Grounds", "Legendary Land", g3Sparring, false)
	effectstest.AdvanceToMain(t, g)
	g.WithWriteLock(func() { _ = g.AddPlayerCounterByForEffect(me.ID, me.ID, game.CounterExperience, 3) })
	effectstest.FloatMana(t, g, me, "{B}{R}")
	if err := g.ActivateCatalogAbility(me.ID, land, 0, game.ActivateAbilityParams{}); err != nil {
		t.Fatalf("{B}{R}: %v", err)
	}
	effectstest.PassPriorityAroundTable(t, g)
	c := g3Find(g, land)
	if !c.IsCreature() || !c.IsLand() || !c.HasSubtype("Goblin") {
		t.Fatalf("the land is %v — %v, want a Goblin creature land", c.Effective().Types, c.Effective().Subtypes)
	}
	if p, tt := effectstest.PtOf(t, g, land); p != 3 || tt != 3 {
		t.Errorf("the land is %d/%d with 3 experience counters, want 3/3", p, tt)
	}
	g.WithWriteLock(func() { _ = g.AddPlayerCounterByForEffect(me.ID, me.ID, game.CounterExperience, 2) })
	if p, tt := effectstest.PtOf(t, g, land); p != 5 || tt != 5 {
		t.Errorf("the land is %d/%d with 5 experience counters, want 5/5", p, tt)
	}
}

// --- The Lorwyn Lizard --------------------------------------------------------

func g3Creature(g *game.Game, owner uuid.UUID, name, typeLine string) uuid.UUID {
	return effectstest.PushBattlefieldCardWithTimestamp(g, game.Card{InstanceID: uuid.New(), Name: name, TypeLine: "Creature — " + typeLine,
		Power: 1, Toughness: 1, Owner: owner, Controller: owner})
}

func TestG003LorwynLizardMakesOneColorPerDifferentLorwynType(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me := g.Seats[0]
	lizard := effectstest.PushCatalogPermanent(g, me.ID, "The Lorwyn Lizard", "Legendary Creature — Kithkin Lizard Druid", g3Lizard, false)
	g3Creature(g, me.ID, "Elf A", "Elf")
	g3Creature(g, me.ID, "Elf B", "Elf")
	g3Creature(g, me.ID, "Goblin A", "Goblin Shaman")
	g3Creature(g, me.ID, "Bear", "Bear")
	effectstest.AdvanceToMain(t, g)
	// Kithkin (the Lizard), Elf and Goblin: three.
	effectstest.B28TapForMana(t, g, me.ID, lizard, "G")
	if got := len(effectstest.PoolColors(me)); got != 3 {
		t.Errorf("%d mana, want 3", got)
	}
}

func TestG003LorwynLizardIgnoresChangelingsAndAddsTenMoreForAllEight(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me := g.Seats[0]
	lizard := effectstest.PushCatalogPermanent(g, me.ID, "The Lorwyn Lizard", "Legendary Creature — Kithkin Lizard Druid", g3Lizard, false)
	ling := effectstest.PushBattlefieldCardWithTimestamp(g, game.Card{InstanceID: uuid.New(), Name: "Changeling", TypeLine: "Creature — Shapeshifter",
		Keywords: []string{"changeling"}, Power: 1, Toughness: 1, Owner: me.ID, Controller: me.ID})
	_ = ling
	effectstest.AdvanceToMain(t, g)
	effectstest.B28TapForMana(t, g, me.ID, lizard, "G")
	if got := len(effectstest.PoolColors(me)); got != 1 {
		t.Errorf("%d mana with a changeling and a Kithkin, want 1 (the changeling is not counted)", got)
	}
	for _, ty := range []string{"Elemental", "Elf", "Faerie", "Giant", "Goblin", "Merfolk", "Treefolk"} {
		g3Creature(g, me.ID, ty+" Friend", ty)
	}
	g.WithWriteLock(func() { effectstest.FindBattlefieldCardForTest(g, lizard).Tapped = false })
	me.ManaPool.EmptyPool()
	effectstest.B28TapForMana(t, g, me.ID, lizard, "G")
	if got := len(effectstest.PoolColors(me)); got != 8+10 {
		t.Errorf("%d mana with all eight types, want 18 (8 of one colour and WWUUBBRRGG)", got)
	}
}

func TestG003LorwynLizardDrawsForANewLorwynType(t *testing.T) {
	for _, tc := range []struct {
		name, typeLine string
		board          []string
		want           bool
	}{
		{"Elf Spell", "Creature — Elf", nil, true},
		{"Elf Spell", "Creature — Elf Warrior", []string{"Elf"}, false},
		{"Elf Goblin", "Creature — Elf Goblin", []string{"Elf"}, true},
		{"Bear Spell", "Creature — Bear", nil, false},
		{"Elf Instant", "Instant", nil, false},
	} {
		g := effectstest.NewCatalogGame(t)
		me := g.Seats[0]
		effectstest.PushCatalogPermanent(g, me.ID, "The Lorwyn Lizard", "Legendary Creature — Kithkin Lizard Druid", g3Lizard, false)
		for _, b := range tc.board {
			g3Creature(g, me.ID, b+" Friend", b)
		}
		effectstest.TrekB48Library(me, game.Card{Name: "Top", TypeLine: "Instant"})
		effectstest.AdvanceToMain(t, g)
		effectstest.FloatMana(t, g, me, "{C}{C}")
		hand := me.Hand.Size()
		effectstest.CastFromHandForTest(t, g, me, tc.name, tc.typeLine, "{1}", "", game.CastSpellParams{})
		effectstest.PassPriorityAroundTable(t, g)
		drew := me.Hand.Size() == hand+1 // the cast card was put in the hand and left it; a draw is one more
		if tc.want && !drew {
			t.Errorf("%s with board %v: no card was drawn", tc.typeLine, tc.board)
		}
		if !tc.want && drew {
			t.Errorf("%s with board %v: a card was drawn", tc.typeLine, tc.board)
		}
	}
}

// --- The Five Stages of Grief --------------------------------------------------

func g3Chapter(t *testing.T, g *game.Game, saga uuid.UUID, n int, target uuid.UUID) {
	t.Helper()
	g.WithWriteLock(func() {
		g.EmitEvent(game.Event{Kind: game.EventSagaChapter, CardID: saga, Amount: n})
	})
	if target != uuid.Nil {
		effectstest.AnswerPickTarget(t, g, target)
	}
	effectstest.PassPriorityAroundTable(t, g)
}

func g3Saga(t *testing.T) (*game.Game, *game.Player, uuid.UUID) {
	t.Helper()
	g := effectstest.NewCatalogGame(t)
	me := g.Seats[g.Turn.ActiveSeat]
	effectstest.AdvanceToMain(t, g)
	saga := effectstest.PushCatalogPermanent(g, me.ID, "The Five Stages of Grief", "Enchantment — Saga", g3Grief, false)
	return g, me, saga
}

func TestG003FiveStagesDenialTaxesEveryonesNoncreatureSpellsUntilYourNextTurn(t *testing.T) {
	g, me, saga := g3Saga(t)
	g3Chapter(t, g, saga, 1, uuid.Nil)
	effectstest.AdvanceToMain(t, g)
	effectstest.FloatMana(t, g, me, "{C}{C}")
	if _, err := g3TryCast(g, me, "Bolt", "Instant", "{1}", "", game.CastSpellParams{Strict: true}); err == nil {
		t.Error("a {1} instant was cast for {1} under the {2} tax")
	}
	effectstest.CastFromHandForTest(t, g, me, "Bear", "Creature — Bear", "{1}", "", game.CastSpellParams{Strict: true})
	effectstest.FloatMana(t, g, me, "{C}{C}")
	effectstest.CastFromHandForTest(t, g, me, "Bolt Two", "Instant", "{1}", "", game.CastSpellParams{Strict: true})
}

func TestG003FiveStagesAngerGoadsTheTarget(t *testing.T) {
	g, me, saga := g3Saga(t)
	opp := g.Seats[(g.Turn.ActiveSeat+1)%len(g.Seats)]
	victim := effectstest.PushVanillaCreature(g, opp.ID, "Victim", 2, 2)
	g3Chapter(t, g, saga, 2, victim)
	if !g3Find(g, victim).IsGoadedBy(me.ID) {
		t.Error("the creature is not goaded")
	}
}

func TestG003FiveStagesBargainingMakesEveryPlayerSacrificeAnArtifactEnchantmentOrToken(t *testing.T) {
	g, me, saga := g3Saga(t)
	opp := g.Seats[(g.Turn.ActiveSeat+1)%len(g.Seats)]
	mine := effectstest.ApaPush(g, me.ID, me.ID, game.Card{Name: "Rock", TypeLine: "Artifact"})
	theirs := effectstest.ApaPush(g, opp.ID, opp.ID, game.Card{Name: "Goblin", TypeLine: "Token Creature — Goblin", Power: 1, Toughness: 1})
	bear := effectstest.ApaPush(g, opp.ID, opp.ID, game.Card{Name: "Bear", TypeLine: "Creature — Bear", Power: 2, Toughness: 2})
	g3Chapter(t, g, saga, 3, uuid.Nil)
	// I may sacrifice the Rock or the Saga; the opponent's only candidate is
	// the token, which needs no answer.
	if effectstest.SacrificeChoiceFor(g, me.ID) != nil {
		effectstest.AnswerSacrifice(t, g, me.ID, mine)
	}
	effectstest.PassPriorityAroundTable(t, g)
	if g.Battlefield.Contains(mine) {
		t.Error("my artifact was not sacrificed")
	}
	if g.Battlefield.Contains(theirs) {
		t.Error("the opponent's token was not sacrificed")
	}
	if !g.Battlefield.Contains(bear) {
		t.Error("a nontoken creature was sacrificed")
	}
}

func TestG003FiveStagesDepressionSilencesTheTargetAndMakesAFood(t *testing.T) {
	g, me, saga := g3Saga(t)
	opp := g.Seats[(g.Turn.ActiveSeat+1)%len(g.Seats)]
	victim := effectstest.ApaPush(g, opp.ID, opp.ID, game.Card{Name: "Flier", TypeLine: "Creature — Bird", Power: 2, Toughness: 2, Keywords: []string{"flying"}})
	if !effectstest.HasKeywordOf(g, victim, "flying") {
		t.Fatal("the test creature has no flying to lose")
	}
	g3Chapter(t, g, saga, 4, victim)
	if effectstest.HasKeywordOf(g, victim, "flying") {
		t.Error("the creature kept its flying")
	}
	foods := 0
	for _, c := range g.Battlefield.Cards {
		if c.Controller == me.ID && c.Name == "Food" {
			foods++
		}
	}
	if foods != 1 {
		t.Errorf("%d Foods, want 1", foods)
	}
}

func TestG003FiveStagesAcceptanceGivesTheNextSpellEpic(t *testing.T) {
	g, me, saga := g3Saga(t)
	g3Chapter(t, g, saga, 5, uuid.Nil)
	effectstest.AdvanceToMain(t, g)
	effectstest.FloatMana(t, g, me, "{C}")
	effectstest.CastFromHandForTest(t, g, me, "Last Word", "Instant", "{1}", "", game.CastSpellParams{})
	effectstest.PassPriorityAroundTable(t, g)
	effectstest.FloatMana(t, g, me, "{C}")
	if _, err := g3TryCast(g, me, "After", "Instant", "{1}", "", game.CastSpellParams{Strict: true}); err == nil {
		t.Error("a spell was cast after the epic spell resolved")
	}
	// The next upkeep copies the spell: the delayed trigger is queued for the rest of the game.
	n := 0
	for _, dt := range g.DelayedTriggers {
		if dt != nil && dt.CopiesSpell != nil {
			n++
		}
	}
	if n != 1 {
		t.Errorf("%d epic copy triggers queued, want exactly 1", n)
	}
}

// --- The Rebellious Intelligence -----------------------------------------------

type g3Pool struct{ cards []game.Card }

func (p g3Pool) CatalogCardFacts() []game.CatalogCardFacts {
	out := make([]game.CatalogCardFacts, 0, len(p.cards))
	for _, c := range p.cards {
		out = append(out, game.FactsOfCatalogCard(c))
	}
	return out
}

func (p g3Pool) CatalogCardTemplate(oracleID string) (game.Card, bool) {
	for _, c := range p.cards {
		if c.OracleID == oracleID {
			return c, true
		}
	}
	return game.Card{}, false
}

func TestG003RebelliousIntelligencePutsARandomCatalogCardInHandEachUpkeep(t *testing.T) {
	prev := game.CatalogCardPool
	game.CatalogCardPool = g3Pool{cards: []game.Card{
		{Name: "Pool Land", TypeLine: "Land", OracleID: "pool-land"},
		{Name: "Pool Bear", TypeLine: "Creature — Bear", ManaCost: "{1}{G}", OracleID: "pool-bear", Power: 2, Toughness: 2},
	}}
	t.Cleanup(func() { game.CatalogCardPool = prev })
	g := effectstest.NewCatalogGame(t)
	me := g.Seats[0]
	effectstest.PushCatalogPermanent(g, me.ID, "The Rebellious Intelligence", "Legendary Artifact Creature — Rebel", g3Rebel, false)
	effectstest.AppToUpkeepOf(t, g, 1)
	effectstest.AppToUpkeepOf(t, g, 0)
	hand := me.Hand.Size()
	effectstest.PassPriorityAroundTable(t, g)
	if me.Hand.Size() < hand+1 {
		t.Fatalf("hand %d, want at least %d: a random catalog card was put into it", me.Hand.Size(), hand+1)
	}
	found := false
	for _, c := range me.Hand.Cards {
		found = found || c.Name == "Pool Land" || c.Name == "Pool Bear"
	}
	if !found {
		t.Error("no card of the pool is in the hand")
	}
}

func TestG003RebelliousIntelligencePutsNothingInHandWithoutACatalogPool(t *testing.T) {
	prev := game.CatalogCardPool
	game.CatalogCardPool = nil
	t.Cleanup(func() { game.CatalogCardPool = prev })
	g := effectstest.NewCatalogGame(t)
	me := g.Seats[0]
	effectstest.PushCatalogPermanent(g, me.ID, "The Rebellious Intelligence", "Legendary Artifact Creature — Rebel", g3Rebel, false)
	effectstest.AppToUpkeepOf(t, g, 1)
	effectstest.AppToUpkeepOf(t, g, 0)
	hand := me.Hand.Size()
	effectstest.PassPriorityAroundTable(t, g)
	if me.Hand.Size() > hand {
		t.Errorf("hand grew from %d to %d with no pool", hand, me.Hand.Size())
	}
}

func TestG003RebelliousIntelligenceManaCannotPayGenericCosts(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me := g.Seats[g.Turn.ActiveSeat]
	effectstest.AdvanceToMain(t, g)
	rebel := effectstest.PushCatalogPermanent(g, me.ID, "The Rebellious Intelligence", "Legendary Artifact Creature — Rebel", g3Rebel, false)
	if err := g.ActivateManaAbility(me.ID, rebel, 0, game.ManaAbilityParams{}); err != nil {
		t.Fatalf("tap for mana: %v", err)
	}
	if got := effectstest.PoolSize(g, me.ID); got != 5 {
		t.Fatalf("%d mana, want 5", got)
	}
	if _, err := g3TryCast(g, me, "Generic Spell", "Instant", "{2}", "", game.CastSpellParams{Strict: true}); err == nil {
		t.Error("the mana paid a generic cost")
	}
	effectstest.CastFromHandForTest(t, g, me, "Coloured Spell", "Instant", "{W}{U}{B}{R}{G}", "", game.CastSpellParams{Strict: true})
}

// --- Mycosynthwave ---------------------------------------------------------------

var g3MycoPlane = effectstest.PlaneFixture{Oracle: g3Myco, Name: "Mycosynthwave", TypeLine: "Plane — Secret Lair"}

func g3Chaos(t *testing.T, g *game.Game) {
	t.Helper()
	me := g.Seats[g.Turn.ActiveSeat]
	g.WithWriteLock(func() {
		g.EmitEvent(game.Event{Kind: game.EventRollDie, Actor: me.ID, Sides: 6, PlanarFace: game.PlanarFaceChaos})
	})
	g.RunStateChecksForTest()
	effectstest.PassPriorityAroundTable(t, g)
}

func TestG003MycosynthwaveMakesPermanentsArtifactsAndEveryCardColorless(t *testing.T) {
	g, _ := effectstest.NewPlaneGame(t, g3MycoPlane)
	effectstest.AdvanceToMain(t, g)
	me := g.Seats[g.Turn.ActiveSeat]
	bear := effectstest.ApaPush(g, me.ID, me.ID, game.Card{Name: "Bear", TypeLine: "Creature — Bear", Colors: []string{"G"}, Power: 2, Toughness: 2})
	hand := uuid.New()
	g.WithWriteLock(func() {
		me.Hand.PushTop(game.Card{InstanceID: hand, Name: "Red Bolt", TypeLine: "Instant", ManaCost: "{R}", Colors: []string{"R"}, Owner: me.ID, Controller: me.ID})
		me.Library.PushTop(game.Card{InstanceID: uuid.New(), Name: "Blue Card", TypeLine: "Sorcery", ManaCost: "{U}", Colors: []string{"U"}, Owner: me.ID, Controller: me.ID})
	})
	g.BumpLayerVersionForTest()
	c := g3Find(g, bear)
	if !c.IsArtifact() || !c.IsCreature() {
		t.Errorf("the Bear is %v, want an artifact creature", c.Effective().Types)
	}
	if len(c.EffectiveColors()) != 0 {
		t.Errorf("the Bear is %v, want colorless", c.EffectiveColors())
	}
	if h := g3Find(g, hand); len(h.EffectiveColors()) != 0 {
		t.Errorf("a card in hand is %v, want colorless", h.EffectiveColors())
	}
	for _, lc := range me.Library.Cards {
		if lc.Name == "Blue Card" && len(g3Find(g, lc.InstanceID).EffectiveColors()) != 0 {
			t.Errorf("a card in the library is %v, want colorless", g3Find(g, lc.InstanceID).EffectiveColors())
		}
	}
}

func TestG003MycosynthwaveLetsPlayersSpendManaOfAnyColorAndChaosGivesAffinity(t *testing.T) {
	g, _ := effectstest.NewPlaneGame(t, g3MycoPlane)
	effectstest.AdvanceToMain(t, g)
	me := g.Seats[g.Turn.ActiveSeat]
	effectstest.FloatMana(t, g, me, "{R}")
	effectstest.CastFromHandForTest(t, g, me, "White Spell", "Instant", "{W}", "", game.CastSpellParams{Strict: true})
	effectstest.PassPriorityAroundTable(t, g)
	effectstest.AdvanceToMain(t, g)
	effectstest.ApaPush(g, me.ID, me.ID, game.Card{Name: "Bear A", TypeLine: "Creature — Bear", Power: 1, Toughness: 1})
	effectstest.ApaPush(g, me.ID, me.ID, game.Card{Name: "Bear B", TypeLine: "Creature — Bear", Power: 1, Toughness: 1})
	if _, err := g3TryCast(g, me, "Costly Spell", "Instant", "{2}", "", game.CastSpellParams{Strict: true}); err == nil {
		t.Fatal("a {2} spell was cast for free before chaos")
	}
	g3Chaos(t, g)
	if _, err := g3TryCast(g, me, "Costly Spell Two", "Instant", "{2}", "", game.CastSpellParams{Strict: true}); err != nil {
		t.Errorf("after chaos the next spell has affinity for artifacts and two permanents are artifacts: %v", err)
	}
}

// --- Math is for Blockers (Plane) ----------------------------------------------

var g3MathPlane = effectstest.PlaneFixture{Oracle: g3Math, Name: "Math is for Blockers (Plane)", TypeLine: "Plane — Secret Lair"}

func TestG003MathExilesANontokenAttackerAndReturnsItAttackingOnItsOwnersNextTurn(t *testing.T) {
	g, _ := effectstest.NewPlaneGame(t, g3MathPlane)
	effectstest.AdvanceToMain(t, g)
	me, opp := g.Seats[g.Turn.ActiveSeat], g.Seats[(g.Turn.ActiveSeat+1)%len(g.Seats)]
	myIndex := g.Turn.ActiveSeat
	bear := effectstest.ApaPush(g, me.ID, me.ID, game.Card{Name: "Bear", TypeLine: "Creature — Bear", Power: 2, Toughness: 2})
	token := effectstest.ApaPush(g, me.ID, me.ID, game.Card{Name: "Soldier", TypeLine: "Token Creature — Soldier", Power: 1, Toughness: 1})
	effectstest.DeclareAttack(t, g, opp.ID, bear, token)
	effectstest.PassPriorityAroundTable(t, g)
	if !g.Exile.Contains(bear) || g.Battlefield.Contains(bear) {
		t.Fatal("the nontoken attacker was not exiled")
	}
	if !g.Battlefield.Contains(token) {
		t.Error("the token attacker was exiled")
	}
	for i := 0; i < len(g.Seats)-1; i++ {
		effectstest.EndTurn(t, g)
		effectstest.AdvanceTo(t, g, game.StepDeclareAttackers)
		effectstest.PassPriorityAroundTable(t, g)
		if !g.Exile.Contains(bear) {
			t.Fatalf("returned on another player's turn %d", i+1)
		}
	}
	effectstest.EndTurn(t, g)
	effectstest.AssertTurnOf(t, g, myIndex, false, "its owner's next turn")
	effectstest.AdvanceTo(t, g, game.StepDeclareAttackers)
	effectstest.PassPriorityAroundTable(t, g)
	if pc := effectstest.LatestOptionPickFor(g, me.ID); pc != nil {
		if err := g.ResolveOptionPick(pc.ID, me.ID, 0); err != nil {
			t.Fatalf("ResolveOptionPick: %v", err)
		}
		effectstest.PassPriorityAroundTable(t, g)
	}
	var c game.Card
	for _, bc := range g.Battlefield.Cards {
		if bc.Name == "Bear" {
			c = bc
		}
	}
	if c.InstanceID == uuid.Nil {
		t.Fatal("the Bear did not return to the battlefield")
	}
	if !c.Tapped || c.AttackingTarget == uuid.Nil || c.Controller != me.ID {
		t.Errorf("returned tapped=%v attacking=%v controller=%v, want tapped and attacking under its owner's control", c.Tapped, c.AttackingTarget, c.Controller)
	}
}

func TestG003MathChaosGoadsTheTarget(t *testing.T) {
	g, _ := effectstest.NewPlaneGame(t, g3MathPlane)
	effectstest.AdvanceToMain(t, g)
	me := g.Seats[g.Turn.ActiveSeat]
	opp := g.Seats[(g.Turn.ActiveSeat+1)%len(g.Seats)]
	victim := effectstest.PushVanillaCreature(g, opp.ID, "Victim", 2, 2)
	g.WithWriteLock(func() {
		g.EmitEvent(game.Event{Kind: game.EventRollDie, Actor: me.ID, Sides: 6, PlanarFace: game.PlanarFaceChaos})
	})
	g.RunStateChecksForTest()
	effectstest.AnswerPickTarget(t, g, victim)
	effectstest.PassPriorityAroundTable(t, g)
	if !g3Find(g, victim).IsGoadedBy(me.ID) {
		t.Error("the creature is not goaded by the planar controller")
	}
}

// --- Finally! Left-Handed Magic Cards ---------------------------------------------

var g3LeftPlane = effectstest.PlaneFixture{Oracle: g3Left, Name: "Finally! Left-Handed Magic Cards", TypeLine: "Plane — Secret Lair"}

func TestG003LeftHandedSwapsEveryCreaturesPrintedPowerAndToughness(t *testing.T) {
	g, _ := effectstest.NewPlaneGame(t, g3LeftPlane)
	effectstest.AdvanceToMain(t, g)
	me := g.Seats[g.Turn.ActiveSeat]
	opp := g.Seats[(g.Turn.ActiveSeat+1)%len(g.Seats)]
	wall := effectstest.ApaPush(g, me.ID, me.ID, game.Card{Name: "Wall", TypeLine: "Creature — Wall", Power: 0, Toughness: 4})
	theirs := effectstest.ApaPush(g, opp.ID, opp.ID, game.Card{Name: "Ogre", TypeLine: "Creature — Ogre", Power: 4, Toughness: 1})
	g.BumpLayerVersionForTest()
	if p, tt := effectstest.PtOf(t, g, wall); p != 4 || tt != 0 {
		// A 4/0 dies to state-based actions at once.
		if g.Battlefield.Contains(wall) {
			t.Errorf("the Wall is %d/%d, want 4/0", p, tt)
		}
	}
	if p, tt := effectstest.PtOf(t, g, theirs); p != 1 || tt != 4 {
		t.Errorf("the opponent's Ogre is %d/%d, want 1/4", p, tt)
	}
	// A +1/+1 counter and an anthem apply on top of the swapped base.
	g.WithWriteLock(func() {
		effectstest.FindBattlefieldCardForTest(g, theirs).Counters = map[string]int{game.CounterPlusOne: 2}
	})
	g.BumpLayerVersionForTest()
	if p, tt := effectstest.PtOf(t, g, theirs); p != 3 || tt != 6 {
		t.Errorf("the Ogre with two counters is %d/%d, want 3/6", p, tt)
	}
}

func TestG003LeftHandedChaosDrawsFromTheBottomOfYourLibrary(t *testing.T) {
	g, _ := effectstest.NewPlaneGame(t, g3LeftPlane)
	effectstest.AdvanceToMain(t, g)
	me := g.Seats[g.Turn.ActiveSeat]
	var bottom, top uuid.UUID
	g.WithWriteLock(func() {
		bottom = effectstest.PushLibraryTyped(me, "Bottom Card", "Sorcery")
		for i := 0; i < 3; i++ {
			effectstest.PushLibraryTyped(me, "Filler", "Sorcery")
		}
		top = effectstest.PushLibraryTyped(me, "Top Card", "Sorcery")
		// The first card pushed sits deepest only if it is the bottom of the pile.
		if me.Library.Cards[0].InstanceID != bottom {
			z := me.Library
			c, _ := z.Remove(bottom)
			z.PushBottom(c)
		}
	})
	g3Chaos(t, g)
	if !me.Hand.Contains(bottom) {
		t.Error("the bottom card was not drawn")
	}
	if me.Hand.Contains(top) {
		t.Error("the top card was drawn")
	}
}

// --- The Bus Runner ---------------------------------------------------------------

func g3Enter(t *testing.T, g *game.Game, p *game.Player, c game.Card) uuid.UUID {
	t.Helper()
	c.InstanceID = uuid.New()
	c.Owner, c.Controller = p.ID, p.ID
	p.Hand.PushTop(c)
	if err := g.MoveCardByID(game.ZoneRef{Kind: game.ZoneHand, Owner: p.ID}, game.ZoneRef{Kind: game.ZoneBattlefield}, c.InstanceID); err != nil {
		t.Fatalf("enter %s: %v", c.Name, err)
	}
	return c.InstanceID
}

func g3DesertVehicle(g *game.Game, controller uuid.UUID) (game.Card, bool) {
	for _, c := range g.Battlefield.Cards {
		if c.Controller == controller && c.Name == "Desert Vehicle" {
			return c, true
		}
	}
	return game.Card{}, false
}

func TestG003BusRunnerMakesADesertVehicleWithEightHourCounters(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me := g.Seats[g.Turn.ActiveSeat]
	g3Enter(t, g, me, game.Card{Name: "The Bus Runner", TypeLine: "Legendary Creature — Human Gamer", OracleID: g3Bus,
		ManaCost: "{1}{B}{G}{U}", Power: 3, Toughness: 4})
	effectstest.PassPriorityAroundTable(t, g)
	bus, ok := g3DesertVehicle(g, me.ID)
	if !ok {
		t.Fatal("no Desert Vehicle token")
	}
	if !bus.IsToken() || !bus.IsArtifact() || !bus.IsLand() || !bus.HasSubtype("Vehicle") || !bus.HasSubtype("Desert") {
		t.Errorf("the token is %v — %v, want an artifact land Desert Vehicle", g3Find(g, bus.InstanceID).Effective().Types, g3Find(g, bus.InstanceID).Effective().Subtypes)
	}
	if bus.Power != 4 || bus.Toughness != 4 {
		t.Errorf("the token is %d/%d, want 4/4", bus.Power, bus.Toughness)
	}
	if n := effectstest.CounterCountOf(t, g, bus.InstanceID, effects.HourCounter); n != 8 {
		t.Errorf("%d hour counters, want 8", n)
	}
	if err := g.ActivateManaAbility(me.ID, bus.InstanceID, 0, game.ManaAbilityParams{}); err != nil {
		t.Fatalf("{T}: Add {C}: %v", err)
	}
	if got := effectstest.PoolSize(g, me.ID); got != 1 {
		t.Errorf("%d mana, want 1", got)
	}
}

func TestG003BusRunnerHoursCountDownWhenTheTokenOrAGamerBecomesTappedThenDrain(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me := g.Seats[g.Turn.ActiveSeat]
	g3Enter(t, g, me, game.Card{Name: "The Bus Runner", TypeLine: "Legendary Creature — Human Gamer", OracleID: g3Bus,
		ManaCost: "{1}{B}{G}{U}", Power: 3, Toughness: 4})
	effectstest.PassPriorityAroundTable(t, g)
	bus, _ := g3DesertVehicle(g, me.ID)
	gamer := effectstest.PushVanillaCreature(g, me.ID, "Other Gamer", 1, 1)
	g.WithWriteLock(func() { effectstest.FindBattlefieldCardForTest(g, gamer).TypeLine = "Creature — Human Gamer" })
	bear := effectstest.PushVanillaCreature(g, me.ID, "Bear", 2, 2)
	tapEvent := func(id uuid.UUID) {
		g.WithWriteLock(func() { g.EmitEvent(game.Event{Kind: game.EventTapCard, CardID: id}) })
		effectstest.PassPriorityAroundTable(t, g)
	}
	tapEvent(bear)
	if n := effectstest.CounterCountOf(t, g, bus.InstanceID, effects.HourCounter); n != 8 {
		t.Fatalf("a non-Gamer tapping changed the hours: %d", n)
	}
	tapEvent(gamer)
	tapEvent(bus.InstanceID)
	if n := effectstest.CounterCountOf(t, g, bus.InstanceID, effects.HourCounter); n != 6 {
		t.Fatalf("%d hour counters after two taps, want 6", n)
	}
	life := map[uuid.UUID]int{}
	for _, s := range g.Seats {
		life[s.ID] = s.Life
	}
	g.WithWriteLock(func() {
		effectstest.FindBattlefieldCardForTest(g, bus.InstanceID).Counters = map[string]int{effects.HourCounter: 1}
	})
	tapEvent(gamer)
	for _, s := range g.Seats {
		want := life[s.ID] - 1
		if s.ID == me.ID {
			want = life[s.ID] + 1
		}
		if s.Life != want {
			t.Errorf("%s is at %d, want %d", s.Name, s.Life, want)
		}
	}
	if n := effectstest.CounterCountOf(t, g, bus.InstanceID, effects.HourCounter); n != 8 {
		t.Errorf("%d hour counters after the drain, want 8", n)
	}
}
