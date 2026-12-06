package testsru

import (
	"testing"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects/effectstest"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// s82_gap7_f191_cards_test.go — S82 GAP7 batch f191 (#6479): ten double team
// and conjure cards built on S7-13, S7-15 and S7-16.

const (
	f191EvokersOracle   = "9649a8ed-0151-40ed-8423-e3234a81300b"
	f191OutcastsOracle  = "4988fd7c-49a7-4022-b0d9-fe1f53dcda75"
	f191UlderOracle     = "56fb41b6-90dd-4917-8c5d-8d9308f2c972"
	f191AlliesOracle    = "b954c5b9-b24e-4999-905a-fcb390509a45"
	f191TiamatOracle    = "c9356f2f-473c-451a-99e3-2d9f4b164ebb"
	f191ChroniclersOrcl = "89faf26a-1a52-4d14-8069-483e61fd68c6"
	f191TerrorsOracle   = "6894bbfd-69c0-47d5-80f1-c194ed567b34"
	f191FriendshipOrcl  = "62ad4969-a700-4d68-b518-d8bd6a45fa91"
	f191EchogoyfsOracle = "e733e56d-9bef-4bd1-b8d8-2a28e58f550f"
	f191TanJolomOracle  = "69bc6cdf-19f3-4c65-a422-8c7fb7350f82"
	f191PetroglyphsOrcl = "e6eff050-f1f6-49ce-a92e-1d1e13e51084"
)

func TestF191EveryCardIsRegisteredFull(t *testing.T) {
	for oracle, name := range map[string]string{
		f191EvokersOracle: "Thayan Evokers", f191OutcastsOracle: "Tiefling Outcasts",
		f191UlderOracle: "Ulder Ravengard, Marshal", f191AlliesOracle: "Unexpected Allies",
		f191TiamatOracle: "Warriors of Tiamat", f191ChroniclersOrcl: "Great Fang Chroniclers",
		f191TerrorsOracle: "Terrors of the Track", f191FriendshipOrcl: "Enduring Friendship",
		f191EchogoyfsOracle: "Echogoyfs", f191TanJolomOracle: "Tan Jolom, the Worldwalker",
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

// --- Warriors of Tiamat and Tiefling Outcasts ---------------------------

func TestF191WarriorsOfTiamatHasHasteAndConjuresADuplicateWhenAttacking(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me, opp := f190Active(g)
	w := effectstest.B27Push(g, me.ID, "Warriors of Tiamat", "Creature — Dragon Warrior", f191TiamatOracle, "{4}{R}", 4, 2)
	for _, kw := range []string{"haste", game.KeywordDoubleTeam} {
		if !f190HasAbility(g, w, kw) {
			t.Errorf("Warriors of Tiamat lacks %s", kw)
		}
	}
	effectstest.DeclareAttack(t, g, opp.ID, w)
	f190Settle(t, g, me.ID)
	if n := len(f190Conjured(me.Hand, "Warriors of Tiamat")); n != 1 {
		t.Fatalf("%d duplicates in hand, want 1", n)
	}
	if f190HasAbility(g, w, game.KeywordDoubleTeam) {
		t.Error("the attacker kept double team")
	}
}

func TestF191TieflingOutcastsPumpsOtherDemonsDevilsImpsAndTieflingsYouControl(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me, opp := f190Active(g)
	outcasts := effectstest.B27Push(g, me.ID, "Tiefling Outcasts", "Creature — Tiefling Peasant", f191OutcastsOracle, "{R}", 1, 1)
	demon := effectstest.B12Creature(g, me.ID, "A Demon", "Creature — Demon", 2, 2)
	devil := effectstest.B12Creature(g, me.ID, "A Devil", "Creature — Devil", 2, 2)
	imp := effectstest.B12Creature(g, me.ID, "An Imp", "Creature — Imp", 2, 2)
	tiefling := effectstest.B12Creature(g, me.ID, "A Tiefling", "Creature — Tiefling", 2, 2)
	bear := effectstest.B12Creature(g, me.ID, "A Bear", "Creature — Bear", 2, 2)
	theirs := effectstest.B12Creature(g, opp.ID, "Their Devil", "Creature — Devil", 2, 2)
	for id, want := range map[uuid.UUID]int{outcasts: 1, demon: 3, devil: 3, imp: 3, tiefling: 3, bear: 2, theirs: 2} {
		if p, _ := effectstest.PtOf(t, g, id); p != want {
			t.Errorf("a creature has power %d, want %d", p, want)
		}
	}
	if !f190HasAbility(g, outcasts, game.KeywordDoubleTeam) {
		t.Fatal("Tiefling Outcasts has no double team")
	}
	effectstest.DeclareAttack(t, g, opp.ID, outcasts)
	f190Settle(t, g, me.ID)
	dups := f190Conjured(me.Hand, "Tiefling Outcasts")
	if len(dups) != 1 {
		t.Fatalf("%d duplicates in hand, want 1", len(dups))
	}
}

// --- Thayan Evokers ------------------------------------------------------

func TestF191ThayanEvokersConjuresABoltDiscardsAndGrowsPerConjure(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me, _ := f190Active(g)
	effectstest.AdvanceToMain(t, g)
	g.WithWriteLock(func() { me.Hand.Cards = nil })
	filler := effectstest.HandCardFull(me, "Filler", "Sorcery", "{3}", "", nil)
	id := effectstest.CastFromHandForTest(t, g, me, "Thayan Evokers", "Creature — Human Wizard", "{2}{U}", f191EvokersOracle, game.CastSpellParams{})
	f190Settle(t, g, me.ID)
	// A discard prompt is open: discard the filler, keep the Bolt.
	var open *game.PendingChoice
	for _, c := range g.PendingChoices {
		if c != nil && c.Chooser == me.ID {
			open = c
		}
	}
	if open == nil {
		t.Fatal("no discard prompt after the Evokers' conjure")
	}
	if err := g.ResolveChooseCards(open.ID, me.ID, []uuid.UUID{filler}); err != nil {
		t.Fatalf("discard: %v (prompt kind %s)", err, open.Kind)
	}
	f190Settle(t, g, me.ID)
	if n := len(f190Conjured(me.Hand, "Lightning Bolt")); n != 1 {
		t.Fatalf("%d conjured Lightning Bolts in hand, want 1", n)
	}
	if me.Hand.Size() != 1 {
		t.Errorf("hand size %d, want 1 (the Bolt)", me.Hand.Size())
	}
	if got := effectstest.CounterOnBattlefieldCard(g, id, game.CounterPlusOne); got != 1 {
		t.Errorf("%d +1/+1 counters after the conjure, want 1", got)
	}
	if !f190HasAbility(g, id, game.KeywordDoubleTeam) {
		t.Error("Thayan Evokers has no double team")
	}
	// Its own attack conjures a duplicate, which is another conjure: a
	// second Evokers that has been here since the turn began gets a counter.
	old := effectstest.B27Push(g, me.ID, "Thayan Evokers", "Creature — Human Wizard", f191EvokersOracle, "{2}{U}", 1, 1)
	opp := g.Seats[(g.Turn.ActiveSeat+1)%len(g.Seats)]
	effectstest.DeclareAttack(t, g, opp.ID, old)
	f190Settle(t, g, me.ID)
	if got := effectstest.CounterOnBattlefieldCard(g, old, game.CounterPlusOne); got != 1 {
		t.Errorf("%d +1/+1 counters after the duplicate, want 1", got)
	}
	if got := effectstest.CounterOnBattlefieldCard(g, id, game.CounterPlusOne); got != 2 {
		t.Errorf("the first Evokers has %d counters after a conjure, want 2", got)
	}
}

// --- Terrors of the Track ------------------------------------------------

func TestF191TerrorsOfTheTrackDrainsOncePerTurnForAnyCreature(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me, opp := f190Active(g)
	effectstest.B27Push(g, me.ID, "Terrors of the Track", "Creature — Dinosaur", f191TerrorsOracle, "{1}{B}", 2, 1)
	a := effectstest.B12Creature(g, opp.ID, "Victim A", "Creature — Bear", 2, 2)
	b := effectstest.B12Creature(g, me.ID, "Victim B", "Creature — Bear", 2, 2)
	lifeMe, lifeOpp := me.Life, opp.Life
	effectstest.B27Kill(g, a)
	f190Settle(t, g, me.ID)
	if me.Life != lifeMe+1 || opp.Life != lifeOpp-1 {
		t.Fatalf("after the first death: me %d (was %d), opponent %d (was %d)", me.Life, lifeMe, opp.Life, lifeOpp)
	}
	effectstest.B27Kill(g, b)
	f190Settle(t, g, me.ID)
	if me.Life != lifeMe+1 || opp.Life != lifeOpp-1 {
		t.Errorf("a second death the same turn drained again: me %d, opponent %d", me.Life, opp.Life)
	}
}

// --- Great Fang Chroniclers ----------------------------------------------

func TestF191GreatFangChroniclersConjuresPetroglyphsThenLosesTheAbility(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me, _ := f190Active(g)
	effectstest.AdvanceToMain(t, g)
	chron := effectstest.B27Push(g, me.ID, "Great Fang Chroniclers", "Creature — Ape Druid", f191ChroniclersOrcl, "{1}{G}", 2, 2)
	activate := func() error {
		return g.ActivateCatalogAbility(me.ID, chron, 0, game.ActivateAbilityParams{Strict: true})
	}
	effectstest.B06AddMana(me, "G")
	if err := activate(); err == nil {
		t.Fatal("{3}{G} was paid with one green mana")
	}
	effectstest.B06AddMana(me, "G", "G", "G", "G")
	if err := activate(); err != nil {
		t.Fatalf("activate: %v", err)
	}
	f190Settle(t, g, me.ID)
	n := 0
	for _, c := range g.Battlefield.Cards {
		if c.Conjured && c.Name == "Muraganda Petroglyphs" && c.Controller == me.ID {
			n++
		}
	}
	if n != 1 {
		t.Fatalf("%d conjured Muraganda Petroglyphs on the battlefield, want 1", n)
	}
	effectstest.B06AddMana(me, "G", "G", "G", "G")
	if err := activate(); err == nil {
		t.Error("the creature still has its conjure ability")
	}
}

func TestF191GreatFangChroniclersOnlyAtSorcerySpeed(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me, opp := f190Active(g)
	chron := effectstest.B27Push(g, me.ID, "Great Fang Chroniclers", "Creature — Ape Druid", f191ChroniclersOrcl, "{1}{G}", 2, 2)
	effectstest.AdvanceToMain(t, g)
	effectstest.B06AddMana(me, "G", "G", "G", "G")
	effectstest.AdvanceToDeclareAttackersOf(t, g, g.Turn.ActiveSeat)
	effectstest.DeclareAttack(t, g, opp.ID, chron)
	if err := g.ActivateCatalogAbility(me.ID, chron, 0, game.ActivateAbilityParams{Strict: true}); err == nil {
		t.Error("the ability was activated in combat")
	}
}

// --- Enduring Friendship -------------------------------------------------

func TestF191EnduringFriendshipPumpsOttersAndEnchantmentsOnInstantsAndSorceries(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me, _ := f190Active(g)
	effectstest.AdvanceToMain(t, g)
	friend := effectstest.B27Push(g, me.ID, "Enduring Friendship", "Enchantment Creature — Otter Glimmer", f191FriendshipOrcl, "{1}{U}{R}", 2, 2)
	otter := effectstest.B12Creature(g, me.ID, "An Otter", "Creature — Otter", 2, 2)
	ench := effectstest.B12Creature(g, me.ID, "An Enchanted", "Enchantment Creature — Spirit", 2, 2)
	bear := effectstest.B12Creature(g, me.ID, "A Bear", "Creature — Bear", 2, 2)
	effectstest.CastFromHandForTest(t, g, me, "Shock Tactic", "Sorcery", "{0}", "", game.CastSpellParams{})
	f190Settle(t, g, me.ID)
	for id, want := range map[uuid.UUID]int{friend: 3, otter: 3, ench: 3, bear: 2} {
		if p, _ := effectstest.PtOf(t, g, id); p != want {
			t.Errorf("a creature has power %d, want %d", p, want)
		}
	}
	// A creature spell does not trigger it.
	effectstest.CastFromHandForTest(t, g, me, "Another Bear", "Creature — Bear", "{0}", "", game.CastSpellParams{})
	f190Settle(t, g, me.ID)
	if p, _ := effectstest.PtOf(t, g, otter); p != 3 {
		t.Errorf("a creature spell pumped the otter again: power %d", p)
	}
}

func TestF191EnduringFriendshipReturnsAsAnEnchantmentOnce(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me, _ := f190Active(g)
	friend := effectstest.B27Push(g, me.ID, "Enduring Friendship", "Enchantment Creature — Otter Glimmer", f191FriendshipOrcl, "{1}{U}{R}", 2, 2)
	effectstest.B27Kill(g, friend)
	f190Settle(t, g, me.ID)
	var back *game.Card
	for i := range g.Battlefield.Cards {
		if g.Battlefield.Cards[i].OracleID == f191FriendshipOrcl {
			back = &g.Battlefield.Cards[i]
		}
	}
	if back == nil {
		t.Fatal("Enduring Friendship did not return")
	}
	id := back.InstanceID
	if c, _ := f190Card(g, id); c.IsCreature() {
		t.Error("it returned as a creature")
	}
	effectstest.B27Kill(g, id)
	f190Settle(t, g, me.ID)
	if effects.OnBattlefield(g, id) {
		t.Error("it returned a second time")
	}
}

// --- Echogoyfs -----------------------------------------------------------

func TestF191EchogoyfsCountsSpellsNotFromYourStartingDeck(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me, _ := f190Active(g)
	effectstest.AdvanceToMain(t, g)
	g.WithWriteLock(func() { me.StartingDeckSet = true })
	id := effectstest.B27Push(g, me.ID, "Echogoyfs", "Creature — Lhurgoyf", f191EchogoyfsOracle, "{U}", 0, 1)
	if p, tough := effectstest.PtOf(t, g, id); p != 0 || tough != 1 {
		t.Fatalf("before any spell: %d/%d, want 0/1", p, tough)
	}
	// A spell from the starting deck does not count.
	f193CastFromHand(t, g, me, "Plain Spell", "Sorcery", "", false)
	f190Settle(t, g, me.ID)
	if p, tough := effectstest.PtOf(t, g, id); p != 0 || tough != 1 {
		t.Fatalf("after a deck spell: %d/%d, want 0/1", p, tough)
	}
	// Two conjured spells do.
	f193CastFromHand(t, g, me, "Conjured One", "Sorcery", "", true)
	f190Settle(t, g, me.ID)
	f193CastFromHand(t, g, me, "Conjured Two", "Sorcery", "", true)
	f190Settle(t, g, me.ID)
	if p, tough := effectstest.PtOf(t, g, id); p != 2 || tough != 3 {
		t.Fatalf("after two conjured spells: %d/%d, want 2/3", p, tough)
	}
	if !f190HasAbility(g, id, game.KeywordDoubleTeam) {
		t.Error("Echogoyfs has no double team")
	}
}

// --- Ulder Ravengard, Marshal --------------------------------------------

func TestF191UlderGrantsDoubleTeamOnEntryAndConjuresADuplicateOnAttack(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me, _ := f190Active(g)
	effectstest.AdvanceToMain(t, g)
	bear := effectstest.B12Creature(g, me.ID, "Grizzly Bears", "Creature — Bear", 2, 2)
	tok := effectstest.B12Creature(g, me.ID, "Soldier", "Token Creature — Soldier", 1, 1)
	effectstest.CastFromHandForTest(t, g, me, "Ulder Ravengard, Marshal", "Legendary Creature — Human Noble Soldier", "{1}{R}{W}", f191UlderOracle, game.CastSpellParams{})
	effectstest.PassPriorityAroundTable(t, g)
	if p := effectstest.LatestPickTarget(g, me.ID); p != nil {
		for _, legal := range p.PickTargetCards {
			if legal == tok {
				t.Fatal("a token is a legal target")
			}
		}
		effectstest.PickCard(t, g, me.ID, bear)
	}
	f190Settle(t, g, me.ID)
	if !f190HasAbility(g, bear, game.KeywordDoubleTeam) {
		t.Fatal("the targeted creature did not gain double team")
	}
	ulder, ok := effectstest.B43BattlefieldByName(g, "Ulder Ravengard, Marshal")
	if !ok {
		t.Fatal("Ulder did not enter")
	}
	if f190HasAbility(g, ulder, game.KeywordDoubleTeam) {
		t.Error("Ulder targeted himself")
	}
}

func TestF191UlderConjuresADuplicateOfAnotherNontokenAttacker(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me, opp := f190Active(g)
	ulder := effectstest.B27Push(g, me.ID, "Ulder Ravengard, Marshal", "Legendary Creature — Human Noble Soldier", f191UlderOracle, "{1}{R}{W}", 3, 3)
	bear := effectstest.B12Creature(g, me.ID, "Grizzly Bears", "Creature — Bear", 2, 2)
	tok := effectstest.B12Creature(g, me.ID, "Soldier", "Token Creature — Soldier", 1, 1)
	effectstest.DeclareAttack(t, g, opp.ID, ulder, bear, tok)
	for i := 0; i < 12; i++ {
		effectstest.AnswerOpenOrderingIfAny(t, g, me.ID)
		if p := effectstest.LatestPickTarget(g, me.ID); p != nil {
			for _, c := range p.PickTargetCards {
				if c == tok || c == ulder {
					t.Fatalf("an illegal target (token or Ulder) is offered")
				}
			}
			effectstest.PickCard(t, g, me.ID, bear)
		}
		effectstest.PassPriorityAroundTable(t, g)
		if len(g.PendingChoices) == 0 && g.Stack.Size() == 0 {
			break
		}
	}
	if n := len(f190Conjured(me.Hand, "Grizzly Bears")); n != 1 {
		t.Errorf("%d duplicates of the Bears in hand, want 1", n)
	}
	if n := len(f190Conjured(me.Hand, "Soldier")) + len(f190Conjured(me.Hand, "Ulder Ravengard, Marshal")); n != 0 {
		t.Errorf("%d duplicates of the token or Ulder, want 0", n)
	}
}

// --- Unexpected Allies ---------------------------------------------------

func TestF191UnexpectedAlliesPumpsAndGrantsDoubleTeam(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me, _ := f190Active(g)
	effectstest.AdvanceToMain(t, g)
	bear := effectstest.B12Creature(g, me.ID, "Grizzly Bears", "Creature — Bear", 2, 2)
	effectstest.B12Creature(g, me.ID, "Other Bear", "Creature — Bear", 2, 2)
	tok := effectstest.B12Creature(g, me.ID, "Soldier", "Token Creature — Soldier", 1, 1)
	if err := effectstest.CastCatalogSpellErr(t, g, "Unexpected Allies", "Sorcery", f191AlliesOracle, []game.TargetRef{{Kind: game.TargetCard, ID: tok}}); err == nil {
		t.Fatal("Unexpected Allies targeted a token")
	}
	effectstest.CastCatalogSpell(t, g, "Unexpected Allies", "Sorcery", f191AlliesOracle, []game.TargetRef{{Kind: game.TargetCard, ID: bear}})
	effectstest.PassPriorityAroundTable(t, g)
	if p, tough := effectstest.PtOf(t, g, bear); p != 4 || tough != 2 {
		t.Errorf("the target is %d/%d, want 4/2", p, tough)
	}
	if !f190HasAbility(g, bear, game.KeywordDoubleTeam) {
		t.Error("the target lacks double team")
	}
	if f190HasAbility(g, bear, "first strike") {
		t.Error("the target has first strike with no namesake")
	}
}

func TestF191UnexpectedAlliesGivesFirstStrikeToANamesake(t *testing.T) {
	for _, via := range []string{"battlefield", "graveyard"} {
		g := effectstest.NewCatalogGame(t)
		me, _ := f190Active(g)
		effectstest.AdvanceToMain(t, g)
		bear := effectstest.B12Creature(g, me.ID, "Grizzly Bears", "Creature — Bear", 2, 2)
		if via == "battlefield" {
			effectstest.B12Creature(g, me.ID, "Grizzly Bears", "Creature — Bear", 2, 2)
		} else {
			effectstest.PushGraveyardPermanent(me, "Grizzly Bears", "Creature — Bear", "{1}{G}")
		}
		effectstest.CastCatalogSpell(t, g, "Unexpected Allies", "Sorcery", f191AlliesOracle, []game.TargetRef{{Kind: game.TargetCard, ID: bear}})
		effectstest.PassPriorityAroundTable(t, g)
		if !f190HasAbility(g, bear, "first strike") || !f190HasAbility(g, bear, game.KeywordDoubleTeam) {
			t.Errorf("%s: the target lacks first strike or double team", via)
		}
	}
}

// --- Tan Jolom, the Worldwalker -------------------------------------------

func TestF191TanJolomAnimatesALandAtBeginningOfCombat(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me, _ := f190Active(g)
	effectstest.B27Push(g, me.ID, "Tan Jolom, the Worldwalker", "Legendary Creature — Spirit", f191TanJolomOracle, "{1}{G}{W}{U}", 3, 3)
	land := effectstest.PushLand(g, me.ID, "Forest")
	effectstest.AdvanceTo(t, g, game.StepBeginCombat)
	for i := 0; i < 8; i++ {
		if effectstest.LatestPickTarget(g, me.ID) != nil {
			effectstest.PickCard(t, g, me.ID, land)
		}
		effectstest.PassPriorityAroundTable(t, g)
		if len(g.PendingChoices) == 0 && g.Stack.Size() == 0 {
			break
		}
	}
	c, ok := f190Card(g, land)
	if !ok || !c.IsCreature() || !c.IsLand() || !c.HasSubtype("Spirit") {
		t.Fatalf("the land is not a Spirit land creature: %q", c.TypeLine)
	}
	if p, tough := effectstest.PtOf(t, g, land); p != 3 || tough != 3 {
		t.Errorf("the land is %d/%d, want 3/3", p, tough)
	}
	for _, kw := range []string{"vigilance", game.KeywordDoubleTeam} {
		if !f190HasAbility(g, land, kw) {
			t.Errorf("the land lacks %s", kw)
		}
	}
	// It lasts until end of turn only.
	effectstest.AdvanceTo(t, g, game.StepEnd)
	effectstest.AdvanceToUpkeepOfSeat(t, g, (g.Turn.ActiveSeat+1)%len(g.Seats))
	if c, _ := f190Card(g, land); c.IsCreature() {
		t.Error("the land is still a creature after the turn ended")
	}
}
