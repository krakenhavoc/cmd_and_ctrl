package testsds

import (
	"testing"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects/effectstest"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Blood Moon's ruling (2020-08-07, Scryfall): "If a nonbasic land has an
// ability that causes it to enter the battlefield tapped, it will lose that
// ability before it can apply. The same is also true of any other abilities
// that modify how a land enters the battlefield or apply "as" a land enters
// the battlefield, such as the first ability of Cavern of Souls."

func playLandUnder(t *testing.T, static, staticType, land, landType string) (*game.Game, uuid.UUID) {
	t.Helper()
	g := effectstest.NewCatalogGame(t)
	me, opp := g.Seats[0], g.Seats[1]
	effectstest.AdvanceTo(t, g, game.StepPrecombatMain)
	effectstest.PushCatalogPermanent(g, opp.ID, "Island", "Basic Land — Island", "", false) // for Vesuva to copy
	if static != "" {
		effectstest.PushCatalogPermanent(g, opp.ID, static, staticType, effectstest.OracleByName(static), false)
	}
	id := effectstest.PushCatalogHandCard(me, land, landType, effectstest.OracleByName(land))
	if err := g.CastSpell(me.ID, id, game.CastSpellParams{}); err != nil {
		t.Fatalf("playing %s: %v", land, err)
	}
	return g, id
}

// putUnder is playLandUnder for a card an effect puts onto the battlefield.
func putUnder(t *testing.T, static, staticType, name, typeLine string) (*game.Game, uuid.UUID) {
	t.Helper()
	g := effectstest.NewCatalogGame(t)
	effectstest.PushCatalogPermanent(g, g.Seats[1].ID, "Island", "Basic Land — Island", "", false)
	if static != "" {
		effectstest.PushCatalogPermanent(g, g.Seats[1].ID, static, staticType, effectstest.OracleByName(static), false)
	}
	me := g.Seats[0]
	effectstest.Pr8Enter(t, g, me, name, typeLine, effectstest.OracleByName(name))
	c, ok := battlefieldByName(g, name)
	if !ok {
		return g, uuid.Nil
	}
	return g, c.InstanceID
}

func battlefieldByName(g *game.Game, name string) (game.Card, bool) {
	for _, c := range g.Battlefield.Cards {
		if c.Name == name {
			return c, true
		}
	}
	return game.Card{}, false
}

func TestANonbasicLandUnderBloodMoonEntersUntappedAndAsksNothing(t *testing.T) {
	statics := []struct{ name, typeLine string }{
		{"Blood Moon", "Enchantment"},
		{"Magus of the Moon", "Creature — Human Wizard"},
	}
	lands := []struct{ name, typeLine string }{
		{"Hallowed Fountain", "Land — Plains Island"},
		{"Temple of Triumph", "Land"},
		{"Raugrin Triome", "Land — Island Mountain Plains"},
		{"Cavern of Souls", "Land"},
		{"Vesuva", "Land"},
	}
	enter := map[string]func(t *testing.T, static, staticType, land, landType string) (*game.Game, uuid.UUID){
		"played":        playLandUnder,
		"put by effect": putUnder,
	}
	for how, put := range enter {
		for _, s := range statics {
			for _, l := range lands {
				t.Run(how+"/"+s.name+"/"+l.name, func(t *testing.T) {
					g, id := put(t, s.name, s.typeLine, l.name, l.typeLine)
					for _, c := range g.PendingChoices {
						t.Errorf("asked %s %q: the land has lost the ability that asks", c.Kind, c.Reason)
					}
					card, ok := effectstest.AangCardOnBF(g, id)
					if !ok {
						t.Fatal("the land is not on the battlefield")
					}
					if card.Tapped {
						t.Error("the land entered tapped: it has lost the ability that taps it")
					}
				})
			}
		}
	}
}

// The control: without Blood Moon the same lands keep those abilities.
func TestTheSameLandsWithoutBloodMoonKeepTheirEntryAbilities(t *testing.T) {
	g, id := playLandUnder(t, "", "", "Temple of Triumph", "Land")
	if card, ok := effectstest.AangCardOnBF(g, id); !ok || !card.Tapped {
		t.Error("Temple of Triumph should enter tapped")
	}
	if g, _ := playLandUnder(t, "", "", "Vesuva", "Land"); len(g.PendingChoices) != 1 {
		t.Errorf("Vesuva should ask what to copy: %v", g.PendingChoices)
	}
	g, _ = playLandUnder(t, "", "", "Hallowed Fountain", "Land — Plains Island")
	if len(g.PendingChoices) != 1 || g.PendingChoices[0].Kind != game.PendingChoiceEntryPayLife {
		t.Errorf("Hallowed Fountain should ask for 2 life: %v", g.PendingChoices)
	}
}

// A Saga's first lore counter is a rule about Sagas and not one of its
// abilities, so Urza's Saga keeps it under Blood Moon.
func TestUrzasSagaUnderBloodMoonStillGetsItsLoreCounter(t *testing.T) {
	g, id := playLandUnder(t, "Blood Moon", "Enchantment", "Urza's Saga", "Enchantment Land — Urza's Saga")
	c, ok := effectstest.AangCardOnBF(g, id)
	if !ok || c.Counters[game.CounterLore] != 1 {
		t.Errorf("Urza's Saga: on the battlefield %v, counters %v, want one lore counter", ok, c.Counters)
	}
}

// CR 614.12 looks at effects that already existed: a Blood Moon arriving
// in the same batch takes nothing from the lands arriving with it.
func TestBloodMoonEnteringWithALandDoesNotTouchItsEntry(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me := g.Seats[0]
	var batch []game.BatchEntry
	ids := map[string]uuid.UUID{}
	for _, c := range []struct{ name, typeLine string }{
		{"Blood Moon", "Enchantment"}, {"Temple of Triumph", "Land"}, {"Cavern of Souls", "Land"},
	} {
		card := game.NewCard(c.name, me.ID)
		card.TypeLine, card.OracleID = c.typeLine, effectstest.OracleByName(c.name)
		me.Graveyard.PushTop(card)
		ids[c.name] = card.InstanceID
		batch = append(batch, game.BatchEntry{CardID: card.InstanceID, From: game.ZoneGraveyard})
	}
	g.WithWriteLock(func() {
		if err := g.PutOntoBattlefieldTogetherKeyedForEffect(batch, game.ZoneEntryOptions{}, game.KeyedTail{}); err != nil {
			t.Fatal(err)
		}
	})
	if c, ok := effectstest.AangCardOnBF(g, ids["Temple of Triumph"]); !ok || !c.Tapped {
		t.Error("Temple of Triumph should enter tapped beside Blood Moon")
	}
	if len(g.PendingChoices) != 1 {
		t.Errorf("Cavern of Souls should ask for a creature type: %v", g.PendingChoices)
	}
}

func TestACreatureUnderDressDownEntersWithoutItsOwnCounters(t *testing.T) {
	for _, tc := range []struct {
		static string
		want   int
	}{{"", 3}, {"Dress Down", 0}} {
		t.Run("Triskelion/"+tc.static, func(t *testing.T) {
			g, id := putUnder(t, tc.static, "Enchantment", "Triskelion", "Artifact Creature — Construct")
			if c, _ := effectstest.AangCardOnBF(g, id); c.Counters[game.CounterPlusOne] != tc.want {
				t.Errorf("counters = %v, want %d", c.Counters, tc.want)
			}
		})
		t.Run("Hangarback Walker/"+tc.static, func(t *testing.T) {
			g, id := castWalker(t, tc.static, 3)
			effectstest.PassPriorityAroundTable(t, g)
			if c, ok := effectstest.AangCardOnBF(g, id); !ok || c.Counters[game.CounterPlusOne] != tc.want {
				t.Errorf("on the battlefield %v with %v, want %d counters", ok, c.Counters, tc.want)
			}
		})
		t.Run("copied Hangarback Walker/"+tc.static, func(t *testing.T) {
			g, id := castWalker(t, tc.static, 3)
			me := g.Seats[0]
			g.WithWriteLock(func() {
				if err := g.CopySpellForEffect(id, me.ID, false, nil); err != nil {
					t.Fatal(err)
				}
			})
			effectstest.PassPriorityAroundTable(t, g)
			c, ok := battlefieldByName(g, "Hangarback Walker")
			if !ok || c.Counters[game.CounterPlusOne] != tc.want {
				t.Errorf("token on the battlefield %v with %v, want %d counters", ok, c.Counters, tc.want)
			}
		})
	}
}

func castWalker(t *testing.T, static string, x int) (*game.Game, uuid.UUID) {
	t.Helper()
	g := effectstest.NewCatalogGame(t)
	me := g.Seats[0]
	effectstest.AdvanceTo(t, g, game.StepPrecombatMain)
	if static != "" {
		effectstest.PushCatalogPermanent(g, g.Seats[1].ID, static, "Enchantment", effectstest.OracleByName(static), false)
	}
	id := effectstest.PushCatalogHandCard(me, "Hangarback Walker", "Artifact Creature — Construct", effectstest.OracleByName("Hangarback Walker"))
	if err := g.CastSpell(me.ID, id, game.CastSpellParams{XValue: x}); err != nil {
		t.Fatal(err)
	}
	return g, id
}

func TestCloneUnderDressDownIsNotAskedWhatToCopy(t *testing.T) {
	for _, tc := range []struct {
		static string
		asks   int
	}{{"", 1}, {"Dress Down", 0}} {
		t.Run(tc.static, func(t *testing.T) {
			g := effectstest.NewCatalogGame(t)
			me, opp := g.Seats[0], g.Seats[1]
			if tc.static != "" {
				effectstest.PushCatalogPermanent(g, opp.ID, tc.static, "Enchantment", effectstest.OracleByName(tc.static), false)
			}
			effectstest.PushCatalogPermanent(g, opp.ID, "Bear", "Creature — Bear", "", false)
			effectstest.Pr8Enter(t, g, me, "Clone", "Creature — Shapeshifter", effectstest.OracleByName("Clone"))
			if len(g.PendingChoices) != tc.asks {
				t.Errorf("asked %v, want %d questions", g.PendingChoices, tc.asks)
			}
		})
	}
}

// What ANOTHER object does to the entry is not the permanent's ability:
// Kismet still taps it and the returning effect's counter still lands.
func TestOtherCardsStillModifyAnEntryUnderDressDown(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me, opp := g.Seats[0], g.Seats[1]
	effectstest.PushCatalogPermanent(g, opp.ID, "Dress Down", "Enchantment", effectstest.OracleByName("Dress Down"), false)
	effectstest.PushCatalogPermanent(g, opp.ID, "Kismet", "Enchantment", effectstest.OracleByName("Kismet"), false)
	card := game.NewCard("Triskelion", me.ID)
	card.TypeLine, card.OracleID = "Artifact Creature — Construct", effectstest.OracleByName("Triskelion")
	me.Graveyard.PushTop(card)
	g.WithWriteLock(func() {
		if _, err := g.ReturnFromGraveyardWithCountersForEffect(card.InstanceID, me.ID, false, map[string]int{game.CounterPlusOne: 1}); err != nil {
			t.Fatal(err)
		}
	})
	c, ok := effectstest.AangCardOnBF(g, card.InstanceID)
	if !ok || !c.Tapped || c.Counters[game.CounterPlusOne] != 1 {
		t.Errorf("on the battlefield %v, tapped %v, counters %v, want tapped with one counter", ok, c.Tapped, c.Counters)
	}
}

// A paused entry resumes to the same answer, restored or not: the riot
// Rhythm of the Wild grants after Dress Down's removal (CR 613.6) still
// asks, and Triskelion's own three counters stay lost.
func TestAPausedEntryUnderDressDownStaysWithoutItsOwnCounters(t *testing.T) {
	for _, restore := range []bool{false, true} {
		g := effectstest.NewCatalogGame(t)
		me := g.Seats[0]
		effectstest.PushCatalogPermanent(g, g.Seats[1].ID, "Dress Down", "Enchantment", effectstest.OracleByName("Dress Down"), false)
		effectstest.PushCatalogPermanent(g, me.ID, "Rhythm of the Wild", "Enchantment", effectstest.OracleByName("Rhythm of the Wild"), false)
		effectstest.Pr8Enter(t, g, me, "Triskelion", "Artifact Creature — Construct", effectstest.OracleByName("Triskelion"))
		if restore {
			g = effectstest.RestoreRoundTrip(t, g, true)
		}
		p := effectstest.PendingOfKind(g, game.PendingChoiceEntryRiot)
		if p == nil {
			t.Fatalf("restored %v: riot was not asked: %v", restore, g.PendingChoices)
		}
		if err := g.ResolveEntryRiot(p.ID, p.Chooser, true); err != nil {
			t.Fatal(err)
		}
		if c, ok := battlefieldByName(g, "Triskelion"); !ok || c.Counters[game.CounterPlusOne] != 1 {
			t.Errorf("restored %v: on the battlefield %v with %v, want riot's one counter", restore, ok, c.Counters)
		}
	}
}

// Losing ONE entry row leaves the others: a token copy of Triskelion
// that lacks its counters row enters with none, and one that lacks an
// unrelated row keeps them.
func TestLosingOneEntryRowLeavesTheOthers(t *testing.T) {
	for _, tc := range []struct{ row, want int }{{0, 0}, {1, 3}} {
		g := effectstest.NewCatalogGame(t)
		me := g.Seats[0]
		tok := game.Card{
			Name: "Triskelion", TypeLine: "Artifact Creature — Construct", Power: 1, Toughness: 1,
			OracleID:          effectstest.OracleByName("Triskelion"),
			CopyLostAbilities: []game.OwnAbilityRemoval{{Slot: game.AbilitySlotReplacement, Row: tc.row}},
		}
		g.WithWriteLock(func() {
			if err := g.CreateTokenForEffect(me.ID, tok, 1); err != nil {
				t.Fatal(err)
			}
		})
		if c, ok := battlefieldByName(g, "Triskelion"); !ok || c.Counters[game.CounterPlusOne] != tc.want {
			t.Errorf("row %d lost: on the battlefield %v with %v, want %d counters", tc.row, ok, c.Counters, tc.want)
		}
	}
}

// A perpetual grant is judged by its timestamp against the removal
// (CR 613.6): Divine Purge's "enters tapped" survives a Dress Down that
// was already there and is lost to one that came later. Triskelion's own
// counters are lost either way.
func TestAPerpetualEntryGrantUnderDressDownFollowsTimestamps(t *testing.T) {
	for _, grantLast := range []bool{true, false} {
		g := effectstest.NewCatalogGame(t)
		me := g.Seats[0]
		id := effectstest.PushCatalogHandCard(me, "Triskelion", "Artifact Creature — Construct", effectstest.OracleByName("Triskelion"))
		grant := func() {
			g.WithWriteLock(func() {
				if err := g.PerpetuallyModifyForEffect(id, "Divine Purge", game.GrantAbilitiesMod("divine-purge/enters-tapped")); err != nil {
					t.Fatal(err)
				}
			})
		}
		if !grantLast {
			grant()
		}
		effectstest.PushCatalogPermanent(g, g.Seats[1].ID, "Dress Down", "Enchantment", effectstest.OracleByName("Dress Down"), false)
		if grantLast {
			grant()
		}
		g.WithWriteLock(func() {
			if _, err := g.PutFromHandOntoBattlefieldForEffect(id, game.HandEntryOptions{Controller: me.ID}); err != nil {
				t.Fatal(err)
			}
		})
		c, ok := battlefieldByName(g, "Triskelion")
		if !ok || c.Tapped != grantLast || c.Counters[game.CounterPlusOne] != 0 {
			t.Errorf("grant last %v: on the battlefield %v, tapped %v, counters %v", grantLast, ok, c.Tapped, c.Counters)
		}
	}
}
