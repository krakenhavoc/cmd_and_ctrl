package testsr

import (
	"encoding/json"
	"testing"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects/effectstest"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/legal"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// redemptor_dreadnought_test.go — #6092: Redemptor Dreadnought's
// "Fallen Warrior — As an additional cost to cast this spell, you may
// exile a creature card from your graveyard." and "Plasma Incinerator —
// Whenever this creature attacks, if a card is exiled with it, it gets
// +X/+X until end of turn, where X is the power of the exiled card."
// (CR 601.2b, 607.2q, 603.4).

const redemptorOracle = "bcd48403-7c4b-4b57-8a28-4007b36fe4d7"

func TestRedemptorDreadnoughtIsFull(t *testing.T) {
	spec, ok := effects.Lookup(redemptorOracle)
	if !ok {
		t.Fatal("Redemptor Dreadnought is not registered")
	}
	if spec.Completeness != effects.CompletenessFull || len(spec.Caveats) != 0 {
		t.Errorf("Completeness = %v, Caveats = %v", spec.Completeness, spec.Caveats)
	}
}

// redemptorGraveyardCreature puts a creature card of the given power into
// p's graveyard.
func redemptorGraveyardCreature(g *game.Game, p *game.Player, typeLine string, power int) uuid.UUID {
	id := uuid.New()
	g.WithWriteLock(func() {
		p.Graveyard.PushTop(game.Card{
			InstanceID: id, Name: "Fallen", TypeLine: typeLine, ManaCost: "{3}",
			Power: power, Toughness: power, Owner: p.ID, Controller: p.ID,
		})
	})
	return id
}

// redemptorCast casts Redemptor Dreadnought from my hand for {5}, taking
// Fallen Warrior when `exile` names cards.
func redemptorCast(t *testing.T, g *game.Game, exile []uuid.UUID) (uuid.UUID, error) {
	t.Helper()
	me := g.Seats[0]
	effectstest.ToMainForCost(t, g)
	id := effectstest.TmtB11Hand(g, me, "Redemptor Dreadnought", "Artifact Creature — Astartes Dreadnought", redemptorOracle, "{5}", 4, 4)
	effectstest.FloatMana(t, g, me, "{C}{C}{C}{C}{C}")
	params := game.CastSpellParams{Strict: true, ExileIDs: exile}
	if len(exile) > 0 {
		params.OptionalCosts = []int{0}
	}
	return id, g.CastSpell(me.ID, id, params)
}

// redemptorLinked is the cards in exile linked to the Dreadnought as the
// object it is now.
func redemptorLinked(g *game.Game, id uuid.UUID) []uuid.UUID {
	var out []uuid.UUID
	g.ReadSnapshot(func() {
		c := effectstest.FindBattlefieldCardForTest(g, id)
		if c == nil {
			return
		}
		for _, e := range g.ExiledWithForEffect(game.PermissionCardRef{ID: id, Epoch: c.ObjectEpoch}) {
			out = append(out, e.InstanceID)
		}
	})
	return out
}

// redemptorAttack readies the Dreadnought and attacks the next seat with
// it, leaving its attack trigger (if any) on the stack.
func redemptorAttack(t *testing.T, g *game.Game, id uuid.UUID) {
	t.Helper()
	g.WithWriteLock(func() {
		for i := range g.Battlefield.Cards {
			if g.Battlefield.Cards[i].InstanceID == id {
				g.Battlefield.Cards[i].SummonedThisTurn = false
			}
		}
	})
	effectstest.AdvanceTo(t, g, game.StepDeclareAttackers)
	if err := g.DeclareAttacker(id, g.Seats[1].ID); err != nil {
		t.Fatalf("attack: %v", err)
	}
	effectstest.LockInAttacks(t, g)
}

// A creature card exiled for Fallen Warrior is linked to the permanent,
// and the attack gives +X/+X with X its power, until end of turn.
func TestRedemptorDreadnoughtExiledCreatureGivesItsPowerOnAttack(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me := g.Seats[0]
	giant := redemptorGraveyardCreature(g, me, "Creature — Giant", 6)
	id, err := redemptorCast(t, g, []uuid.UUID{giant})
	if err != nil {
		t.Fatalf("cast with Fallen Warrior: %v", err)
	}
	if !effectstest.InExile(g, giant) {
		t.Fatal("the named creature card was not exiled")
	}
	effectstest.PassPriorityAroundTable(t, g)
	if !g.Battlefield.Contains(id) {
		t.Fatal("the Dreadnought did not resolve")
	}
	if got := redemptorLinked(g, id); len(got) != 1 || got[0] != giant {
		t.Fatalf("cards exiled with the Dreadnought = %v, want the Giant (CR 607.2q)", got)
	}
	redemptorAttack(t, g, id)
	if n := effectstest.TriggersOnStackFrom(g, id); n != 1 {
		t.Fatalf("%d Plasma Incinerator triggers on the stack, want 1", n)
	}
	effectstest.PassPriorityAroundTable(t, g)
	if p, tough := effectstest.EffectivePTOf(t, g, id); p != 10 || tough != 10 {
		t.Errorf("Dreadnought is %d/%d after the attack, want 10/10 (4/4 + the Giant's 6)", p, tough)
	}
	effectstest.AdvanceTo(t, g, game.StepEnd)
	for i := 0; i < 40 && g.Turn.Step != game.StepUpkeep; i++ {
		if _, err := g.AdvanceStep(); err != nil {
			t.Fatalf("AdvanceStep: %v", err)
		}
	}
	if p, tough := effectstest.EffectivePTOf(t, g, id); p != 4 || tough != 4 {
		t.Errorf("Dreadnought is %d/%d next turn, want its printed 4/4", p, tough)
	}
}

// Declining Fallen Warrior exiles nothing, and with nothing exiled the
// attack does not trigger (CR 603.4).
func TestRedemptorDreadnoughtWithoutFallenWarriorDoesNotTrigger(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me := g.Seats[0]
	giant := redemptorGraveyardCreature(g, me, "Creature — Giant", 6)
	id, err := redemptorCast(t, g, nil)
	if err != nil {
		t.Fatalf("cast without Fallen Warrior: %v", err)
	}
	effectstest.PassPriorityAroundTable(t, g)
	if !effectstest.InGraveyard(me, giant) || g.Exile.Size() != 0 {
		t.Fatal("a cast that declined Fallen Warrior exiled a card")
	}
	redemptorAttack(t, g, id)
	if n := effectstest.TriggersOnStackFrom(g, id); n != 0 {
		t.Errorf("%d Plasma Incinerator triggers with nothing exiled, want 0", n)
	}
	effectstest.PassPriorityAroundTable(t, g)
	if p, tough := effectstest.EffectivePTOf(t, g, id); p != 4 || tough != 4 {
		t.Errorf("Dreadnought is %d/%d, want 4/4", p, tough)
	}
}

// The exiled card leaving exile before the trigger resolves fails the
// intervening "if" on resolution: no bonus.
func TestRedemptorDreadnoughtCardLeftExileBeforeResolutionGivesNothing(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me := g.Seats[0]
	giant := redemptorGraveyardCreature(g, me, "Creature — Giant", 6)
	id, err := redemptorCast(t, g, []uuid.UUID{giant})
	if err != nil {
		t.Fatalf("cast: %v", err)
	}
	effectstest.PassPriorityAroundTable(t, g)
	redemptorAttack(t, g, id)
	if n := effectstest.TriggersOnStackFrom(g, id); n != 1 {
		t.Fatalf("%d triggers, want 1", n)
	}
	g.WithWriteLock(func() {
		c, err := g.Exile.Remove(giant)
		if err != nil {
			t.Fatalf("take the Giant out of exile: %v", err)
		}
		c.ExiledWith = game.PermissionCardRef{}
		me.Graveyard.PushTop(c)
	})
	effectstest.PassPriorityAroundTable(t, g)
	if p, tough := effectstest.EffectivePTOf(t, g, id); p != 4 || tough != 4 {
		t.Errorf("Dreadnought is %d/%d, want 4/4: the exiled card is gone", p, tough)
	}
}

// Fallen Warrior takes exactly one creature card from the caster's own
// graveyard; anything else is refused and moves nothing.
func TestRedemptorDreadnoughtRefusesAnIllegalExile(t *testing.T) {
	for name, build := range map[string]func(g *game.Game, me, opp *game.Player) []uuid.UUID{
		"a noncreature card": func(g *game.Game, me, _ *game.Player) []uuid.UUID {
			return []uuid.UUID{redemptorGraveyardCreature(g, me, "Sorcery", 0)}
		},
		"an opponent's creature card": func(g *game.Game, _, opp *game.Player) []uuid.UUID {
			return []uuid.UUID{redemptorGraveyardCreature(g, opp, "Creature — Giant", 6)}
		},
		"two creature cards": func(g *game.Game, me, _ *game.Player) []uuid.UUID {
			return []uuid.UUID{
				redemptorGraveyardCreature(g, me, "Creature — Giant", 6),
				redemptorGraveyardCreature(g, me, "Creature — Giant", 6),
			}
		},
	} {
		t.Run(name, func(t *testing.T) {
			g := effectstest.NewCatalogGame(t)
			me, opp := g.Seats[0], g.Seats[1]
			ids := build(g, me, opp)
			if _, err := redemptorCast(t, g, ids); err == nil {
				t.Fatal("the cast was accepted")
			}
			if g.Exile.Size() != 0 {
				t.Errorf("a refused cast exiled %d cards", g.Exile.Size())
			}
		})
	}
}

// Taking the offer with no card named is refused: the cost is one card.
func TestRedemptorDreadnoughtTakenOfferNeedsACard(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me := g.Seats[0]
	redemptorGraveyardCreature(g, me, "Creature — Giant", 6)
	effectstest.ToMainForCost(t, g)
	id := effectstest.TmtB11Hand(g, me, "Redemptor Dreadnought", "Artifact Creature — Astartes Dreadnought", redemptorOracle, "{5}", 4, 4)
	effectstest.FloatMana(t, g, me, "{C}{C}{C}{C}{C}")
	if err := g.CastSpell(me.ID, id, game.CastSpellParams{Strict: true, OptionalCosts: []int{0}}); err == nil {
		t.Fatal("Fallen Warrior taken with no card named was accepted")
	}
}

// A countered Dreadnought links nothing: the card stays exiled with no
// permanent to read it.
func TestRedemptorDreadnoughtCounteredLinksNothing(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me := g.Seats[0]
	giant := redemptorGraveyardCreature(g, me, "Creature — Giant", 6)
	id, err := redemptorCast(t, g, []uuid.UUID{giant})
	if err != nil {
		t.Fatalf("cast: %v", err)
	}
	effectstest.CounterNow(t, g, id)
	if !effectstest.InExile(g, giant) {
		t.Error("the exiled card came back when the spell was countered (CR 601.2h)")
	}
	if got := redemptorLinked(g, id); len(got) != 0 {
		t.Errorf("a countered Dreadnought has %d linked cards", len(got))
	}
}

// The hand view offers Fallen Warrior with the graveyard picker the
// client opens for a ticked offer that exiles graveyard cards.
func TestRedemptorDreadnoughtViewOffersTheGraveyardPicker(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me := g.Seats[0]
	giant := redemptorGraveyardCreature(g, me, "Creature — Giant", 6)
	redemptorGraveyardCreature(g, me, "Sorcery", 0)
	id := effectstest.TmtB11Hand(g, me, "Redemptor Dreadnought", "Artifact Creature — Astartes Dreadnought", redemptorOracle, "{5}", 4, 4)
	var card *protocol.CardView
	v := protocol.ViewOfGameFor(g, me.ID.String())
	for _, s := range v.Seats {
		for i, c := range s.Hand.Cards {
			if c.InstanceID == id.String() {
				card = &s.Hand.Cards[i]
			}
		}
	}
	if card == nil {
		t.Fatal("the Dreadnought is not in the caster's hand view")
	}
	if len(card.OptionalCosts) != 1 {
		t.Fatalf("optional_costs = %+v, want Fallen Warrior", card.OptionalCosts)
	}
	o := card.OptionalCosts[0]
	if o.Key != effects.OptionalGraveyardExileKey || o.ExileCostN != 1 || o.MaxTimes != 1 {
		t.Errorf("offer = key %q, exile_cost_n %d, max_times %d; want %q, 1, 1", o.Key, o.ExileCostN, o.MaxTimes, effects.OptionalGraveyardExileKey)
	}
	if len(o.ExileCostOptions) != 1 || o.ExileCostOptions[0] != giant.String() {
		t.Errorf("exile_cost_options = %v, want only the creature card", o.ExileCostOptions)
	}
	if o.CollectEvidence != 0 || o.EvidenceOptions != nil {
		t.Error("the offer is shipped as collect evidence")
	}
}

// The bot casts it both ways, naming one creature card when it takes the
// offer.
func TestRedemptorDreadnoughtEnumeratorNamesOneCreatureCard(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	effectstest.AdvanceToMain(t, g)
	me := g.Seats[0]
	giant := redemptorGraveyardCreature(g, me, "Creature — Giant", 6)
	redemptorGraveyardCreature(g, me, "Sorcery", 0)
	id := effectstest.TmtB11Hand(g, me, "Redemptor Dreadnought", "Artifact Creature — Astartes Dreadnought", redemptorOracle, "{5}", 4, 4)
	effectstest.FillPoolColored(me, "B", 5)
	seen := map[int]bool{}
	for _, m := range legal.EnumerateFor(g, me.ID) {
		if m.Type != "cast_spell" || m.Source != id {
			continue
		}
		var p struct {
			OptionalCosts []int    `json:"optional_costs"`
			ExileIDs      []string `json:"exile_ids"`
		}
		if err := json.Unmarshal(m.Params, &p); err != nil {
			t.Fatal(err)
		}
		if len(p.OptionalCosts) == 1 && (len(p.ExileIDs) != 1 || p.ExileIDs[0] != giant.String()) {
			t.Errorf("a move takes Fallen Warrior naming %v, want the creature card", p.ExileIDs)
		}
		if len(p.OptionalCosts) == 0 && len(p.ExileIDs) != 0 {
			t.Errorf("a move declines Fallen Warrior and still names %v", p.ExileIDs)
		}
		seen[len(p.OptionalCosts)] = true
	}
	if !seen[0] || !seen[1] {
		t.Errorf("offer counts seen %v, want both the plain cast and Fallen Warrior", seen)
	}
}

// Register holds the key to one fixed, linked graveyard exile alone in
// the cast's plan.
func TestRegisterRefusesMalformedOptionalGraveyardExile(t *testing.T) {
	unlinked := effects.OptionalExileFromGraveyardLinked(1, "a creature card", nil)
	unlinked.ExileCards.LinkToSource = false
	withMana := effects.OptionalExileFromGraveyardLinked(1, "a creature card", nil)
	withMana.ManaCost = "{1}"
	repeated := effects.OptionalExileFromGraveyardLinked(1, "a creature card", nil)
	repeated.Repeat = 3
	xCount := effects.OptionalExileFromGraveyardLinked(1, "a creature card", nil)
	xCount.ExileCards = &game.ExileCost{Label: "X cards", From: game.ZoneGraveyard, CountFromX: true, LinkToSource: true}
	empty := effects.OptionalExileFromGraveyardLinked(1, "a creature card", nil)
	empty.ExileCards = nil
	for name, spec := range map[string]effects.Spec{
		"unlinked":   {OptionalCosts: []game.AdditionalCost{unlinked}},
		"with mana":  {OptionalCosts: []game.AdditionalCost{withMana}},
		"repeated":   {OptionalCosts: []game.AdditionalCost{repeated}},
		"an X count": {OptionalCosts: []game.AdditionalCost{xCount}},
		"no exile":   {OptionalCosts: []game.AdditionalCost{empty}},
		"beside a mandatory exile": {
			AdditionalCost: effects.ExileFromGraveyardCost(2, "two cards", nil),
			OptionalCosts:  []game.AdditionalCost{effects.OptionalExileFromGraveyardLinked(1, "a creature card", nil)},
		},
	} {
		spec.OracleID = uuid.NewString()
		spec.Name = "Malformed Fallen Warrior (" + name + ")"
		if msg := effectstest.RegisterPanics(spec); msg == "" {
			t.Errorf("%s: Register accepted it", name)
		}
	}
}
