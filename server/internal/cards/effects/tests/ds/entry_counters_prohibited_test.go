package testsds

import (
	"testing"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects/effectstest"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// #7884: a permanent that can't have counters put on it enters without
// them. Solemnity's rulings (2017-07-14, Scryfall): it "stops counters from
// being put on an artifact, creature, enchantment, or land as it enters the
// battlefield", and "If an artifact, creature, enchantment, or land would
// enter the battlefield with counters on it at the same time that Solemnity
// enters the battlefield, Solemnity doesn't stop it from getting those
// counters."

const ecpConstruct = "Artifact Creature — Construct"

// ecpTable is a table on the active player's main phase where the opponent
// controls the named permanents, in order.
func ecpTable(t *testing.T, theirs ...string) *game.Game {
	t.Helper()
	g := effectstest.NewCatalogGame(t)
	effectstest.AdvanceTo(t, g, game.StepPrecombatMain)
	for _, name := range theirs {
		ecpPush(g, g.Seats[1], name)
	}
	return g
}

func ecpPush(g *game.Game, owner *game.Player, name string) uuid.UUID {
	typeLine := "Enchantment"
	if name == "Blightbeetle" || name == "Metallic Mimic" {
		typeLine = "Creature — Insect"
	}
	return effectstest.PushCatalogPermanent(g, owner.ID, name, typeLine, effectstest.OracleByName(name), false)
}

func ecpCard(owner *game.Player, name, typeLine string) game.Card {
	c := game.NewCard(name, owner.ID)
	c.TypeLine = typeLine
	c.OracleID = effectstest.OracleByName(name)
	c.Power, c.Toughness = 1, 1
	owner.Graveyard.PushTop(c)
	return c
}

// ecpPut puts cards from the graveyard onto the battlefield as one entry.
func ecpPut(t *testing.T, g *game.Game, opts game.ZoneEntryOptions, cards ...game.Card) {
	t.Helper()
	var batch []game.BatchEntry
	for _, c := range cards {
		batch = append(batch, game.BatchEntry{CardID: c.InstanceID, From: game.ZoneGraveyard})
	}
	g.WithWriteLock(func() {
		if err := g.PutOntoBattlefieldTogetherKeyedForEffect(batch, opts, game.KeyedTail{}); err != nil {
			t.Fatal(err)
		}
	})
}

func ecpWant(t *testing.T, g *game.Game, name, kind string, want int) game.Card {
	t.Helper()
	for _, c := range g.Battlefield.Cards {
		if c.Name == name {
			if c.Counters[kind] != want {
				t.Errorf("%s has %v, want %d %s", name, c.Counters, want, kind)
			}
			return c
		}
	}
	t.Errorf("%s is not on the battlefield", name)
	return game.Card{}
}

func TestSolemnityStopsAPermanentsOwnEntryCounters(t *testing.T) {
	for _, tc := range []struct {
		theirs []string
		want   int
	}{{nil, 3}, {[]string{"Solemnity"}, 0}, {[]string{"Blightbeetle"}, 0}} {
		// Its own replacement row.
		g := ecpTable(t, tc.theirs...)
		ecpPut(t, g, game.ZoneEntryOptions{}, ecpCard(g.Seats[0], "Triskelion", ecpConstruct))
		ecpWant(t, g, "Triskelion", game.CounterPlusOne, tc.want)

		// Counted from the cast.
		g = ecpTable(t, tc.theirs...)
		me := g.Seats[0]
		id := effectstest.PushCatalogHandCard(me, "Hangarback Walker", ecpConstruct, effectstest.OracleByName("Hangarback Walker"))
		if err := g.CastSpell(me.ID, id, game.CastSpellParams{XValue: 3}); err != nil {
			t.Fatal(err)
		}
		effectstest.PassPriorityAroundTable(t, g)
		ecpWant(t, g, "Hangarback Walker", game.CounterPlusOne, tc.want)

		// Modular, a keyword's entry counter.
		g = ecpTable(t, tc.theirs...)
		ecpPut(t, g, game.ZoneEntryOptions{}, ecpCard(g.Seats[0], "Arcbound Ravager", "Artifact Creature — Beast"))
		ecpWant(t, g, "Arcbound Ravager", game.CounterPlusOne, min(tc.want, 1))
	}
}

// Everflowing Chalice's counters are charge counters on a noncreature.
func TestSolemnityStopsKickedChargeCounters(t *testing.T) {
	for _, tc := range []struct {
		theirs []string
		want   int
	}{{nil, 2}, {[]string{"Solemnity"}, 0}} {
		g := ecpTable(t, tc.theirs...)
		me := g.Seats[0]
		id := effectstest.PushCatalogHandCard(me, "Everflowing Chalice", "Artifact", effectstest.OracleByName("Everflowing Chalice"))
		if err := g.CastSpell(me.ID, id, game.CastSpellParams{OptionalCosts: []int{0, 0}}); err != nil {
			t.Fatal(err)
		}
		effectstest.PassPriorityAroundTable(t, g)
		ecpWant(t, g, "Everflowing Chalice", "charge", tc.want)
	}
}

func TestSolemnityStopsPersistAndUndyingCounters(t *testing.T) {
	for _, tc := range []struct {
		name, typeLine, kind string
	}{
		{"Kitchen Finks", "Creature — Ouphe", game.CounterMinusOne},
		{"Young Wolf", "Creature — Wolf", game.CounterPlusOne},
	} {
		for _, solemnity := range []bool{false, true} {
			g := ecpTable(t)
			want := 1
			if solemnity {
				ecpPush(g, g.Seats[1], "Solemnity")
				want = 0
			}
			me := g.Seats[0]
			id := effectstest.PushCatalogPermanent(g, me.ID, tc.name, tc.typeLine, effectstest.OracleByName(tc.name), false)
			g.WithWriteLock(func() {
				for i := range g.Battlefield.Cards {
					if g.Battlefield.Cards[i].InstanceID == id {
						g.Battlefield.Cards[i].Toughness = 3
					}
				}
				if err := g.DestroyPermanentForEffect(id); err != nil {
					t.Fatal(err)
				}
			})
			g.RunStateChecksForTest()
			effectstest.PassPriorityAroundTable(t, g)
			ecpWant(t, g, tc.name, tc.kind, want)
		}
	}
}

// Counters another object gives, and a token's: the permanent's own
// prohibition (Tatterkite, Melira's Keepers) refuses them as well, and
// Blightbeetle refuses +1/+1 counters only, on its opponents' creatures.
func TestCountersFromAnotherObjectAreRefusedAsAPermanentEnters(t *testing.T) {
	bear := func(owner *game.Player) game.Card {
		c := game.NewCard("Bear", owner.ID)
		c.TypeLine, c.Power, c.Toughness = "Creature — Bear", 2, 2
		owner.Graveyard.PushTop(c)
		return c
	}
	both := map[string]int{game.CounterPlusOne: 1, "shield": 1}
	for _, tc := range []struct {
		name         string
		theirs       []string
		card         func(*game.Player) game.Card
		plus, shield int
	}{
		{"Bear", nil, bear, 1, 1},
		{"Bear", []string{"Solemnity"}, bear, 0, 0},
		{"Bear", []string{"Solemnity", "Doubling Season"}, bear, 0, 0},
		{"Bear", []string{"Blightbeetle"}, bear, 0, 1},
		{"Tatterkite", nil, func(p *game.Player) game.Card { return ecpCard(p, "Tatterkite", "Artifact Creature — Scarecrow") }, 0, 0},
		{"Melira's Keepers", nil, func(p *game.Player) game.Card { return ecpCard(p, "Melira's Keepers", "Creature — Human Warrior") }, 0, 0},
	} {
		g := ecpTable(t, tc.theirs...)
		ecpPut(t, g, game.ZoneEntryOptions{EntersWithCounters: both}, tc.card(g.Seats[0]))
		ecpWant(t, g, tc.name, game.CounterPlusOne, tc.plus)
		ecpWant(t, g, tc.name, "shield", tc.shield)
	}

	// Blightbeetle's own controller is not an opponent.
	g := ecpTable(t, "Blightbeetle")
	ecpPut(t, g, game.ZoneEntryOptions{EntersWithCounters: both}, bear(g.Seats[1]))
	ecpWant(t, g, "Bear", game.CounterPlusOne, 1)

	// A token.
	for _, theirs := range [][]string{nil, {"Solemnity"}} {
		g := ecpTable(t, theirs...)
		tok := game.Card{Name: "Bear", TypeLine: "Creature — Bear", Power: 2, Toughness: 2}
		g.WithWriteLock(func() {
			if _, err := g.CreateTokensForEffect(g.Seats[0].ID, tok, 1, game.TokenEntryOptions{Counters: both}); err != nil {
				t.Fatal(err)
			}
		})
		ecpWant(t, g, "Bear", game.CounterPlusOne, 1-len(theirs))
	}
}

// The types are the ones it would have on the battlefield (CR 614.12):
// Blightbeetle names creatures, so a card that enters as a noncreature
// keeps its +1/+1 counter and an artifact March of the Machines makes a
// creature doesn't.
func TestEntryCountersAreJudgedByTheTypeItWouldHave(t *testing.T) {
	plus := map[string]int{game.CounterPlusOne: 1}
	bear := func(g *game.Game, typeLine string) game.Card {
		c := game.NewCard("Bear", g.Seats[0].ID)
		c.TypeLine, c.ManaCost, c.Power, c.Toughness = typeLine, "{2}", 2, 2
		g.Seats[0].Graveyard.PushTop(c)
		return c
	}
	asFood := &game.EntersAs{Types: []string{"Artifact"}, Subtypes: []string{"Food"}}

	g := ecpTable(t, "Blightbeetle")
	ecpPut(t, g, game.ZoneEntryOptions{EntersWithCounters: plus, EntersAs: asFood}, bear(g, "Creature — Bear"))
	ecpWant(t, g, "Bear", game.CounterPlusOne, 1)

	g = ecpTable(t, "Solemnity")
	ecpPut(t, g, game.ZoneEntryOptions{EntersWithCounters: plus, EntersAs: asFood}, bear(g, "Creature — Bear"))
	ecpWant(t, g, "Bear", game.CounterPlusOne, 0)

	g = ecpTable(t, "Blightbeetle", "March of the Machines")
	ecpPut(t, g, game.ZoneEntryOptions{EntersWithCounters: plus}, bear(g, "Artifact"))
	ecpWant(t, g, "Bear", game.CounterPlusOne, 0)

	// Melira says the same of -1/-1 counters.
	g = ecpTable(t)
	ecpPush(g, g.Seats[0], "Melira, Sylvok Outcast")
	ecpPush(g, g.Seats[1], "March of the Machines")
	ecpPut(t, g, game.ZoneEntryOptions{EntersWithCounters: map[string]int{game.CounterMinusOne: 1}}, bear(g, "Artifact"))
	ecpWant(t, g, "Bear", game.CounterMinusOne, 0)
}

// A face-down permanent is a creature, whatever the card is.
func TestSolemnityStopsAFaceDownPermanentsEntryCounters(t *testing.T) {
	for _, theirs := range [][]string{nil, {"Solemnity"}} {
		g := ecpTable(t, theirs...)
		card := ecpCard(g.Seats[0], "Triskelion", ecpConstruct)
		ecpPut(t, g, game.ZoneEntryOptions{FaceDown: game.FaceDownManifested, EntersWithCounters: map[string]int{game.CounterPlusOne: 1}}, card)
		var found bool
		for _, c := range g.Battlefield.Cards {
			if c.Owner == g.Seats[0].ID && c.FaceDown {
				found = true
				if got := c.Counters[game.CounterPlusOne]; got != 1-len(theirs) {
					t.Errorf("%v: the manifested card has %d counters", theirs, got)
				}
			}
		}
		if !found {
			t.Error("nothing was manifested")
		}
	}
}

// Planeswalkers and battles aren't named, so they keep loyalty and defense;
// one that is also an artifact or a creature is named, and enters with none.
func TestSolemnityLeavesLoyaltyAndDefenseAlone(t *testing.T) {
	for _, tc := range []struct {
		typeLine, kind string
		want           int
	}{
		{"Legendary Planeswalker — Test", game.CounterLoyalty, 4},
		{"Battle — Siege", game.CounterDefense, 4},
		{"Legendary Creature Planeswalker — Test", game.CounterLoyalty, 0},
		{"Legendary Artifact Planeswalker — Test", game.CounterLoyalty, 0},
	} {
		g := ecpTable(t, "Solemnity")
		c := game.NewCard("Test Permanent", g.Seats[0].ID)
		c.TypeLine, c.Power, c.Toughness, c.StartingLoyalty, c.StartingDefense = tc.typeLine, 2, 2, 4, 4
		g.Seats[0].Graveyard.PushTop(c)
		ecpPut(t, g, game.ZoneEntryOptions{}, c)
		ecpWant(t, g, "Test Permanent", tc.kind, tc.want)
	}

	// An additional loyalty counter lands on top of the printed ones, and
	// Doubling Season still sees them.
	g := ecpTable(t, "Solemnity")
	ecpPush(g, g.Seats[0], "Doubling Season")
	c := game.NewCard("Test Permanent", g.Seats[0].ID)
	c.TypeLine, c.StartingLoyalty = "Legendary Planeswalker — Test", 4
	g.Seats[0].Graveyard.PushTop(c)
	ecpPut(t, g, game.ZoneEntryOptions{EntersWithCounters: map[string]int{game.CounterLoyalty: 1}}, c)
	ecpWant(t, g, "Test Permanent", game.CounterLoyalty, 10)
}

// Solemnity entering in the same batch stops nothing, wherever it sits in
// the batch, a Saga's first lore counter included.
func TestSolemnityEnteringBesideAPermanentDoesNotStopItsCounters(t *testing.T) {
	for _, first := range []bool{true, false} {
		g := ecpTable(t)
		me := g.Seats[0]
		sol := ecpCard(me, "Solemnity", "Enchantment")
		others := []game.Card{
			ecpCard(me, "Triskelion", ecpConstruct),
			ecpCard(me, "Arcbound Ravager", "Artifact Creature — Beast"),
			ecpCard(me, "Urza's Saga", "Enchantment Land — Urza's Saga"),
		}
		cards := append([]game.Card{sol}, others...)
		if !first {
			cards = append(others, sol)
		}
		ecpPut(t, g, game.ZoneEntryOptions{}, cards...)
		ecpWant(t, g, "Triskelion", game.CounterPlusOne, 3)
		ecpWant(t, g, "Arcbound Ravager", game.CounterPlusOne, 1)
		ecpWant(t, g, "Urza's Saga", game.CounterLore, 1)
	}
	// One already there does stop it.
	g := ecpTable(t, "Solemnity")
	ecpPut(t, g, game.ZoneEntryOptions{}, ecpCard(g.Seats[0], "Urza's Saga", "Enchantment Land — Urza's Saga"))
	ecpWant(t, g, "Urza's Saga", game.CounterLore, 0)
}

// Riot's ruling (2019-01-25): "If a creature entering the battlefield has
// riot but can't have a +1/+1 counter put onto it, it gains haste."
func TestRiotGivesHasteWhenTheCounterCantBePutOn(t *testing.T) {
	for _, static := range []string{"Solemnity", "Blightbeetle"} {
		g := ecpTable(t, static)
		ecpPut(t, g, game.ZoneEntryOptions{}, ecpCard(g.Seats[0], "Zhur-Taa Goblin", "Creature — Goblin Berserker"))
		if len(g.PendingChoices) != 0 {
			t.Errorf("%s: riot asked %v", static, g.PendingChoices)
		}
		c := ecpWant(t, g, "Zhur-Taa Goblin", game.CounterPlusOne, 0)
		g.WithWriteLock(func() {
			g.RecomputeLayersIfStaleLocked()
			if live, ok := g.LookupCardForEffect(c.InstanceID); !ok || !game.HasKeyword(&live, "haste") {
				t.Errorf("%s: the Goblin has no haste", static)
			}
		})
	}
	g := ecpTable(t)
	ecpPut(t, g, game.ZoneEntryOptions{}, ecpCard(g.Seats[0], "Zhur-Taa Goblin", "Creature — Goblin Berserker"))
	if effectstest.PendingOfKind(g, game.PendingChoiceEntryRiot) == nil {
		t.Error("riot should ask without a prohibition")
	}
}

func TestUnleashAsksNothingWhenTheCounterCantBePutOn(t *testing.T) {
	for _, theirs := range [][]string{nil, {"Solemnity"}} {
		g := ecpTable(t, theirs...)
		ecpPut(t, g, game.ZoneEntryOptions{}, ecpCard(g.Seats[0], "Rakdos Cackler", "Creature — Devil"))
		if len(g.PendingChoices) != 1-len(theirs) {
			t.Errorf("%v: asked %v", theirs, g.PendingChoices)
		}
	}
}

// Solemnity's ruling (2017-07-14): "If a creature with tribute is entering
// the battlefield, the chosen opponent can't pay tribute even if they want
// to." So Ornitharch's "if tribute wasn't paid" is true.
func TestTributeCantBePaidUnderSolemnity(t *testing.T) {
	g := ecpTable(t, "Solemnity")
	me := g.Seats[0]
	ecpPut(t, g, game.ZoneEntryOptions{}, ecpCard(me, "Ornitharch", "Creature — Archon"))
	for _, c := range g.PendingChoices {
		if c.Kind != game.PendingChoiceEntryController {
			t.Fatalf("asked %s %q", c.Kind, c.Reason)
		}
		if err := g.ResolveEntryController(c.ID, c.Chooser, 0); err != nil {
			t.Fatal(err)
		}
	}
	if len(g.PendingChoices) != 0 {
		t.Errorf("the opponent was asked to pay: %v", g.PendingChoices)
	}
	if c := ecpWant(t, g, "Ornitharch", game.CounterPlusOne, 0); c.TributePaid {
		t.Error("tribute counts as paid")
	}
}

// An entry that paused gives the same answer once it resumes, restored from
// a snapshot or not: a Clone becoming a Triskelion gets no counters.
func TestAPausedEntryStillRefusesCounters(t *testing.T) {
	for _, tc := range []struct {
		theirs  []string
		restore bool
		want    int
	}{{nil, false, 3}, {[]string{"Solemnity"}, false, 0}, {[]string{"Solemnity"}, true, 0}} {
		g := ecpTable(t, tc.theirs...)
		orig := effectstest.PushCatalogPermanent(g, g.Seats[1].ID, "Triskelion", ecpConstruct, effectstest.OracleByName("Triskelion"), false)
		clone := ecpCard(g.Seats[0], "Clone", "Creature — Shapeshifter")
		ecpPut(t, g, game.ZoneEntryOptions{}, clone)
		if tc.restore {
			g = effectstest.RestoreRoundTrip(t, g, true)
		}
		p := effectstest.PendingOfKind(g, game.PendingChoiceCopyTarget)
		if p == nil {
			t.Fatalf("Clone asked nothing: %v", g.PendingChoices)
		}
		if err := g.ResolveCopyTarget(p.ID, p.Chooser, orig); err != nil {
			t.Fatal(err)
		}
		c, ok := effectstest.AangCardOnBF(g, clone.InstanceID)
		if !ok || c.Counters[game.CounterPlusOne] != tc.want {
			t.Errorf("%v restored %v: on the battlefield %v with %v, want %d counters", tc.theirs, tc.restore, ok, c.Counters, tc.want)
		}
	}
}
