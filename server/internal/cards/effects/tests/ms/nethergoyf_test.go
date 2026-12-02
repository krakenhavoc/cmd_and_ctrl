package testsms

import (
	"encoding/json"
	"testing"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/actions"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects/effectstest"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/legal"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// nethergoyf_test.go — Nethergoyf (Modern Horizons 3, #6084): "Escape—
// {2}{B}, Exile any number of other cards from your graveyard with four or
// more card types among them." An any-number graveyard exile whose floor is
// the card types among the cards named (CR 702.138a), through the real cast
// path, the view and the bot enumerator; and its */1+* size (CR 604.3).

const nethergoyfOracle = "040cbd8a-a9e5-454b-a5ae-9b66bb66b8e9"

func TestNethergoyfIsRegisteredFull(t *testing.T) {
	spec, ok := effects.Lookup(nethergoyfOracle)
	if !ok {
		t.Fatal("Nethergoyf is not registered")
	}
	if spec.Name != "Nethergoyf" || spec.Completeness != effects.CompletenessFull || len(spec.Caveats) != 0 {
		t.Errorf("name %q, completeness %s, caveats %v", spec.Name, spec.Completeness, spec.Caveats)
	}
	offers := game.AlternativeCostsOfferedFromZone(nethergoyfOracle, game.ZoneGraveyard)
	if len(offers) != 1 || offers[0].Key != "escape" || offers[0].ManaCost != "{2}{B}" ||
		offers[0].ExileAnyFromGraveyard == nil || offers[0].ExileAnyFromGraveyard.CardTypesAtLeast != 4 {
		t.Fatalf("graveyard offers = %+v, want escape {2}{B} with four card types", offers)
	}
	if want := "Escape—{2}{B}, Exile any number of other cards from your graveyard with four or more card types among them"; offers[0].Label != want {
		t.Errorf("label %q, want %q", offers[0].Label, want)
	}
}

// ngTable is a main phase with Nethergoyf in the active seat's graveyard
// beside an instant, a sorcery and a land: three card types among the
// OTHER cards, Nethergoyf's own Creature not counted. {B}{B}{B} floats.
type ngTable struct {
	g                               *game.Game
	me                              *game.Player
	goyf, instant, sorcery, land    uuid.UUID
	artifactCreature, plainCreature uuid.UUID
}

func ngSetup(t *testing.T, withArtifactCreature bool) ngTable {
	t.Helper()
	g := effectstest.NewCatalogGame(t)
	me := g.Seats[g.Turn.ActiveSeat]
	w := ngTable{g: g, me: me}
	w.instant = effectstest.GyCard(me, "Fast Instant", "Instant", "{U}", "")
	w.sorcery = effectstest.GyCard(me, "Slow Sorcery", "Sorcery", "{2}{R}", "")
	w.land = effectstest.GyCard(me, "A Swamp", "Basic Land — Swamp", "", "")
	w.plainCreature = effectstest.GyCard(me, "Plain Bear", "Creature — Bear", "{1}{G}", "")
	if withArtifactCreature {
		w.artifactCreature = effectstest.GyCard(me, "Iron Golem", "Artifact Creature — Golem", "{3}", "")
	}
	w.goyf = effectstest.SeedGraveyardCard(t, g, "Nethergoyf", "Creature — Lhurgoyf", nethergoyfOracle)
	effectstest.FillPoolColored(me, "B", 3)
	// A graveyard is public: every seat knows its cards.
	known := map[uuid.UUID]bool{}
	for _, p := range g.Seats {
		known[p.ID] = true
	}
	for i := range me.Graveyard.Cards {
		me.Graveyard.Cards[i].KnownBy = known
	}
	return w
}

func (w ngTable) cast(ids ...uuid.UUID) error {
	return w.g.CastSpell(w.me.ID, w.goyf, game.CastSpellParams{
		FromZone: "graveyard", Strict: true, AlternativeCost: "escape", AltCostIDs: ids,
	})
}

// Three card types among the other cards is short: the offer is withheld
// (CR 118.3), and Nethergoyf's own Creature type does not make up the
// fourth ("other cards", CR 601.2a).
func TestNethergoyfEscapeWithheldBelowFourOtherTypes(t *testing.T) {
	w := ngSetup(t, false)
	if effectstest.OfferWithKey(effectstest.GrantedCardOffers(w.g, w.me.ID, w.goyf, game.ZoneGraveyard), "escape") == nil {
		// Instant, Sorcery, Land and the Bear's Creature are four.
		t.Fatal("escape not offered over four card types among the other cards")
	}
	// Exile the Bear: three types are left among the others.
	w.g.WithWriteLock(func() {
		if _, err := game.MoveCard(w.me.Graveyard, w.g.Exile, w.plainCreature); err != nil {
			t.Fatal(err)
		}
	})
	if effectstest.OfferWithKey(effectstest.GrantedCardOffers(w.g, w.me.ID, w.goyf, game.ZoneGraveyard), "escape") != nil {
		t.Error("escape offered over three card types among the other cards")
	}
	if err := w.cast(w.instant, w.sorcery, w.land); err == nil {
		t.Error("an escape naming three card types was accepted")
	}
}

// A short, repeated or foreign pick is refused with nothing paid; four
// types among the named cards pay it, a card of two types counting both,
// and only the named cards are exiled.
func TestNethergoyfEscapePaysWithFourCardTypes(t *testing.T) {
	w := ngSetup(t, true)
	opp := w.g.Seats[(w.g.Turn.ActiveSeat+1)%len(w.g.Seats)]
	theirs := effectstest.GyCard(opp, "Their Enchantment", "Enchantment", "{1}", "")
	for name, ids := range map[string][]uuid.UUID{
		"three types":          {w.instant, w.sorcery, w.land},
		"nothing":              nil,
		"a card twice":         {w.instant, w.sorcery, w.artifactCreature, w.artifactCreature},
		"an opponent's card":   {w.instant, w.sorcery, w.land, theirs},
		"Nethergoyf itself":    {w.instant, w.sorcery, w.land, w.goyf},
		"two of a type, three": {w.plainCreature, w.artifactCreature, w.land},
	} {
		if err := w.cast(ids...); err == nil {
			t.Fatalf("%s: escape accepted", name)
		}
	}
	if w.me.Graveyard.Size() != 6 || w.g.Stack.Size() != 0 {
		t.Fatal("a refused escape paid something")
	}
	// Instant, Sorcery, and the Golem's Artifact and Creature: four.
	if err := w.cast(w.instant, w.sorcery, w.artifactCreature); err != nil {
		t.Fatalf("escape with four card types: %v", err)
	}
	for _, id := range []uuid.UUID{w.instant, w.sorcery, w.artifactCreature} {
		if !effectstest.InExile(w.g, id) {
			t.Errorf("named card %s was not exiled", id)
		}
	}
	if !w.me.Graveyard.Contains(w.land) || !w.me.Graveyard.Contains(w.plainCreature) {
		t.Error("a card that was not named left the graveyard")
	}
	effectstest.PassPriorityAroundTable(t, w.g)
	if !w.g.Battlefield.Contains(w.goyf) {
		t.Fatal("the escaped Nethergoyf is not on the battlefield")
	}
	// Land and Creature are left in the graveyard: a 2/3.
	if p, tough := effectstest.EffectivePTOf(t, w.g, w.goyf); p != 2 || tough != 3 {
		t.Errorf("Nethergoyf is %d/%d, want 2/3", p, tough)
	}
}

// The view ships the floor, the graveyard options without Nethergoyf and
// each option's card types; the bot's enumerated escape names a minimal
// set of four types and, dispatched, casts it.
func TestNethergoyfViewAndEnumerator(t *testing.T) {
	w := ngSetup(t, true)
	var offer *protocol.AlternativeCostView
	v := protocol.ViewOfGameFor(w.g, w.me.ID.String())
	for _, s := range v.Seats {
		if s.ID != w.me.ID.String() {
			continue
		}
		for _, c := range s.Graveyard.Cards {
			if c.InstanceID != w.goyf.String() {
				continue
			}
			for i := range c.AlternativeCosts {
				if c.AlternativeCosts[i].Key == "escape" {
					offer = &c.AlternativeCosts[i]
				}
			}
		}
	}
	if offer == nil {
		t.Fatal("no escape offer in the view")
	}
	if offer.CardTypesAtLeast != 4 || offer.PayOptions == nil || len(offer.PayOptions.Cards) != 5 || offer.PayOptions.Min != 1 {
		t.Fatalf("offer view %+v, want a floor of four over five graveyard cards", offer)
	}
	for _, id := range offer.PayOptions.Cards {
		if id == w.goyf.String() {
			t.Error("Nethergoyf is offered to pay for itself")
		}
	}
	if got := offer.PayCardTypes[w.artifactCreature.String()]; len(got) != 2 || got[0] != "Artifact" || got[1] != "Creature" {
		t.Errorf("pay_card_types for the Golem = %v, want [Artifact Creature]", got)
	}
	if got := offer.PayCardTypes[w.land.String()]; len(got) != 1 || got[0] != "Land" {
		t.Errorf("pay_card_types for the Swamp = %v, want [Land]", got)
	}

	var move *legal.Move
	var pay []uuid.UUID
	for _, m := range legal.EnumerateFor(w.g, w.me.ID) {
		if m.Type != legal.TypeCastSpell || m.Source != w.goyf {
			continue
		}
		var p struct {
			AlternativeCost string      `json:"alternative_cost"`
			AltCostIDs      []uuid.UUID `json:"alt_cost_ids"`
		}
		if err := json.Unmarshal(m.Params, &p); err != nil {
			t.Fatal(err)
		}
		if p.AlternativeCost == "escape" {
			move, pay = &m, p.AltCostIDs
		}
	}
	if move == nil {
		t.Fatal("no enumerated escape")
	}
	var named []game.Card
	w.g.ReadSnapshot(func() {
		for _, id := range pay {
			for _, c := range w.me.Graveyard.Cards {
				if c.InstanceID == id {
					named = append(named, c)
				}
			}
		}
	})
	if len(named) != len(pay) || game.DistinctCardTypeCount(named) < 4 {
		t.Fatalf("enumerated payment %v holds %d card types, want four", pay, game.DistinctCardTypeCount(named))
	}
	for i := range named {
		rest := append(append([]game.Card(nil), named[:i]...), named[i+1:]...)
		if game.DistinctCardTypeCount(rest) >= 4 {
			t.Errorf("enumerated payment %v is not minimal: %s is not needed", pay, named[i].Name)
		}
	}
	if err := actions.Dispatch(w.g, actions.Action{Type: actions.Type(move.Type), Player: w.me.ID, Caller: w.me.ID, Params: move.Params}); err != nil {
		t.Fatalf("move %q: %v", move.Label, err)
	}
	if w.me.Graveyard.Contains(w.goyf) || w.g.Stack.Size() != 1 {
		t.Error("the enumerated escape did not cast Nethergoyf")
	}
}
