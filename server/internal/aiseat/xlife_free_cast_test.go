package aiseat_test

import (
	"maps"
	"testing"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat/heuristic"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/legal"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// xlife_free_cast_test.go is #7548: a Toxic Deluge cast without paying its
// mana cost is offered at the X values a hand cast of it is, wherever the
// free cast takes it from. The bot's XOffer looked the card up in its own
// hand and command zone only, so Extract Brain's Deluge, in an opponent's
// hand, was offered at X=20 alone.

const (
	botExtractBrainOracle       = "bb0eb9c2-c26d-452d-9e02-fc0bec2655c4"
	botDiluvianPrimordialOracle = "f21ce158-2925-4658-ab7b-b73718d31965"
	botDiscoverThreeOracle      = "test-7548-discover-three"
	botCascadeFourOracle        = "test-7548-cascade-four"
)

func init() {
	freeCastRock := func(oracle, name string, effect func(*game.Game, *game.StackItem) error) {
		effects.Register(effects.Spec{OracleID: oracle, Name: name, Activated: []effects.ActivatedAbility{{
			Label: "{T}: " + name, Cost: effects.TapCost(), Effect: effect,
		}}})
	}
	freeCastRock(botDiscoverThreeOracle, "Test Discover Three", func(g *game.Game, item *game.StackItem) error {
		_, err := g.DiscoverForEffect(item.Controller, item.SourceCardID, 3)
		return err
	})
	freeCastRock(botCascadeFourOracle, "Test Cascade Four", func(g *game.Game, item *game.StackItem) error {
		return g.CascadeForEffect(item.Controller, item.SourceCardID, 4)
	})
}

func TestAFreeDelugeIsOfferedAtTheXValuesOfAHandCast(t *testing.T) {
	delugeCard := func(owner *game.Player) game.Card {
		return game.Card{InstanceID: uuid.New(), Name: "Toxic Deluge", TypeLine: "Sorcery", ManaCost: "{2}{B}",
			OracleID: oracleToxicDelugeBot, Layout: "normal", Owner: owner.ID, Controller: owner.ID}
	}
	activateRock := func(t *testing.T, g *game.Game, me *game.Player, oracle string) {
		t.Helper()
		rock := seedBattlefield(g, me, game.Card{Name: "Test Rock", TypeLine: "Artifact", OracleID: oracle})
		if err := g.ActivateCatalogAbility(me.ID, rock, 0, game.ActivateAbilityParams{}); err != nil {
			t.Fatalf("activate: %v", err)
		}
	}
	cast := func(t *testing.T, g *game.Game, me *game.Player, c game.Card, p game.CastSpellParams) {
		t.Helper()
		c.InstanceID, c.Owner, c.Controller = uuid.New(), me.ID, me.ID
		c.AddKnower(me.ID)
		me.Hand.PushTop(c)
		if err := g.CastSpell(me.ID, c.InstanceID, p); err != nil {
			t.Fatalf("cast %s: %v", c.Name, err)
		}
	}

	for _, tc := range []struct {
		name  string
		setup func(t *testing.T, g *game.Game, me, opp *game.Player) uuid.UUID
	}{
		{"Extract Brain, their hand", func(t *testing.T, g *game.Game, me, opp *game.Player) uuid.UUID {
			d := delugeCard(opp)
			d.AddKnower(opp.ID)
			opp.Hand.PushTop(d)
			cast(t, g, me, game.Card{Name: "Extract Brain", TypeLine: "Sorcery", ManaCost: "{X}{U}{B}", OracleID: botExtractBrainOracle},
				game.CastSpellParams{XValue: 1, Targets: []game.TargetRef{{Kind: game.TargetPlayer, ID: opp.ID}}})
			return d.InstanceID
		}},
		{"discover, exile", func(t *testing.T, g *game.Game, me, _ *game.Player) uuid.UUID {
			d := delugeCard(me)
			me.Library.PushTop(d)
			activateRock(t, g, me, botDiscoverThreeOracle)
			return d.InstanceID
		}},
		{"cascade, exile", func(t *testing.T, g *game.Game, me, _ *game.Player) uuid.UUID {
			d := delugeCard(me)
			me.Library.PushTop(d)
			activateRock(t, g, me, botCascadeFourOracle)
			return d.InstanceID
		}},
		{"Diluvian Primordial, their graveyard", func(t *testing.T, g *game.Game, me, opp *game.Player) uuid.UUID {
			d := delugeCard(opp)
			d.AddKnowersAll(seatIDs(g))
			opp.Graveyard.PushTop(d)
			cast(t, g, me, game.Card{Name: "Diluvian Primordial", TypeLine: "Creature — Avatar", ManaCost: "{5}{U}{U}",
				Power: 5, Toughness: 5, OracleID: botDiluvianPrimordialOracle}, game.CastSpellParams{})
			botPassUntilOwed(t, g, me.ID)
			driveChoices(t, g, heuristic.New(), me.ID, 4) // a target, or none, per opponent
			return d.InstanceID
		}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			g := newSettledTable(t, 7548)
			me := g.Seats[g.Turn.ActiveSeat]
			opp := g.Seats[(g.Turn.ActiveSeat+1)%len(g.Seats)]
			advanceToStep(t, g, game.StepPrecombatMain)
			for _, p := range g.Seats {
				p.Hand.Cards, p.Command.Cards = nil, nil
			}
			me.Life = 36
			for i := 0; i < 3; i++ {
				seedBattlefield(g, me, game.Card{Name: "Swamp", TypeLine: "Basic Land — Swamp"})
			}
			for _, tough := range []int{3, 6} {
				seedBattlefield(g, opp, game.Card{Name: "Demon", TypeLine: "Creature — Demon", Power: 5, Toughness: tough, ManaCost: "{4}{B}"})
			}

			offered := func(card uuid.UUID) map[int]bool {
				in := aiseat.Input{View: protocol.ViewOfGameFor(g, me.ID.String()), Seat: me.ID}
				return delugeXs(legal.EnumerateForWithOptions(g, me.ID, legal.Options{OfferX: heuristic.New().XOffer(in)}), card)
			}

			held := delugeCard(me)
			held.AddKnower(me.ID)
			me.Hand.PushTop(held)
			hand := offered(held.InstanceID)
			if !maps.Equal(hand, map[int]bool{3: true, 6: true, 20: true}) {
				t.Fatalf("a hand cast is offered at X %v, want 3, 6 and 20", hand)
			}
			me.Hand.Cards = nil

			deluge := tc.setup(t, g, me, opp)
			botPassUntilOwed(t, g, me.ID)
			free := offered(deluge)
			for x := range hand {
				if !free[x] {
					t.Errorf("the free cast is offered at X %v, want the hand cast's %v", free, hand)
					break
				}
			}
			if len(g.PendingChoices) == 0 || g.PendingChoices[0].Kind != game.PendingChoiceResolutionCast {
				t.Fatalf("the open prompt is %+v, want the free cast's", g.PendingChoices)
			}
		})
	}
}
