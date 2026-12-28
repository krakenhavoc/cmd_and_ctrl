package testsi

import (
	"errors"
	"testing"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects/effectstest"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// #9403: an announcement that asks for life twice (a cost's own life and
// 2 for a {B} under K'rrik) is judged by the sum. CR 119.4: a player may
// pay life only if "their life total is greater than or equal to the
// amount of the payment"; CR 601.2h: "Partial payments are not allowed."
// Each cost here fits the life total alone. The refusal changes nothing,
// and one more life pays both.

const (
	lifeSumTriumphOracle    = "776341cb-d2ec-423f-9250-92dc8bd8d503"
	lifeSumCitadelOracle    = "2bd111bb-ce02-414c-b5b7-e0e037d8d96b"
	lifeSumGatekeeperOracle = "6781f8ae-2a86-4e3d-bc43-48809c9d6c26"
	lifeSumErebosOracle     = "1cfc7b12-a595-492d-81ee-bd100ba7de6a"
	lifeSumDelugeOracle     = "afaef788-34d1-460b-b884-9d7ae6ddeb18"
)

// lifeSumState is what a refused announcement must leave alone.
type lifeSumState struct {
	life, hand, library, stack, items, tapped, events int
}

func lifeSumOf(g *game.Game, me *game.Player) lifeSumState {
	s := lifeSumState{life: me.Life, hand: me.Hand.Size(), library: me.Library.Size(), stack: g.Stack.Size(), items: len(g.StackMeta), events: len(g.Events)}
	for i := range g.Battlefield.Cards {
		if g.Battlefield.Cards[i].Tapped {
			s.tapped++
		}
	}
	return s
}

func TestLifeCostsAreCheckedAsOneSum(t *testing.T) {
	one := 1
	for _, tc := range []struct {
		name  string
		owed  int
		setup func(t *testing.T, g *game.Game, me *game.Player, victim uuid.UUID) func() error
	}{
		{"Toxic Deluge for X=3 and {B}", 5, func(t *testing.T, g *game.Game, me *game.Player, _ uuid.UUID) func() error {
			effectstest.PushLands(g, me.ID, 2)
			spell := krrikHandSpell(me, "Toxic Deluge", "Sorcery", lifeSumDelugeOracle, "{2}{B}", "B")
			return func() error {
				return g.CastSpell(me.ID, spell, game.CastSpellParams{Strict: true, AutoTap: true, XValue: 3, PhyrexianLife: 1})
			}
		}},
		{"Bitter Triumph's pay 3 life and {B}", 5, func(t *testing.T, g *game.Game, me *game.Player, victim uuid.UUID) func() error {
			effectstest.PushLands(g, me.ID, 1)
			spell := krrikHandSpell(me, "Bitter Triumph", "Instant", lifeSumTriumphOracle, "{1}{B}", "B")
			return func() error {
				return g.CastSpell(me.ID, spell, game.CastSpellParams{Strict: true, AutoTap: true, CostBranch: &one, PhyrexianLife: 1, Targets: effectstest.TwTarget(victim)})
			}
		}},
		{"a Bolas's Citadel cast and the kicker's {B}", 4, func(t *testing.T, g *game.Game, me *game.Player, _ uuid.UUID) func() error {
			effectstest.PushCatalogPermanent(g, me.ID, "Bolas's Citadel", "Legendary Artifact", lifeSumCitadelOracle, false)
			spell := uuid.New()
			me.Library.PushTop(game.Card{InstanceID: spell, Name: "Gatekeeper of Malakir", TypeLine: "Creature — Vampire Warrior",
				OracleID: lifeSumGatekeeperOracle, ManaCost: "{B}{B}", Colors: []string{"B"}, Power: 2, Toughness: 2, Owner: me.ID, Controller: me.ID})
			return func() error {
				return g.CastSpell(me.ID, spell, game.CastSpellParams{Strict: true, FromZone: "library", AlternativeCost: "bolas_citadel", OptionalCosts: []int{0}, PhyrexianLife: 1})
			}
		}},
		{"Erebos's pay 2 life and {B}", 4, func(t *testing.T, g *game.Game, me *game.Player, _ uuid.UUID) func() error {
			effectstest.PushLands(g, me.ID, 1)
			erebos := effectstest.PushCatalogPermanent(g, me.ID, "Erebos, God of the Dead", "Legendary Enchantment Creature — God", lifeSumErebosOracle, false)
			return func() error {
				return g.ActivateCatalogAbility(me.ID, erebos, 0, game.ActivateAbilityParams{Strict: true, AutoTap: true, PhyrexianLife: 1})
			}
		}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			g, me, _, victim := effectstest.KrrikTable(t)
			announce := tc.setup(t, g, me, victim)
			me.Life = tc.owed - 1
			before := lifeSumOf(g, me)
			if err := announce(); !errors.Is(err, game.ErrInvalidParam) {
				t.Errorf("%d life for a cost of %d: err = %v, want ErrInvalidParam", me.Life, tc.owed, err)
			}
			if after := lifeSumOf(g, me); after != before {
				t.Fatalf("the refused announcement changed the game: %+v, was %+v", after, before)
			}
			me.Life = tc.owed
			if err := announce(); err != nil {
				t.Fatalf("%d life for a cost of %d: %v", tc.owed, tc.owed, err)
			}
		})
	}
}
