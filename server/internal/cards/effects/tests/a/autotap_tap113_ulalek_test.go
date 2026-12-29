package testsa

import (
	"encoding/json"
	"testing"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects/effectstest"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/legal"
)

// autotap_tap113_ulalek_test.go — #10097 (tap113, round 11). Ulalek,
// Fused Atrocity ({C/W}{C/U}{C/B}{C/R}{C/G}) was offered from the command
// zone on Plains, Sol Ring, Talisman of Impulse and Clifftop Retreat in an
// Emperor game on b5ca92bf4, and every offer was refused for insufficient
// mana. A {C/X} pip is paid with one colourless mana or one mana of colour
// X, so Sol Ring's {C} pays {C/B}. These boards, with the
// catalog's rows, pay on develop and on b5ca92bf4: they guard the offer
// and the payment against disagreeing here.

const (
	tap113UlalekOracle   = "9f6828e3-39d9-45d9-9bf1-0e3737a0321e"
	tap113ImpulseOracle  = "f2ccc9e8-8e92-4f8c-8728-8c748630e0dd"
	tap113ClifftopOracle = "d7faa3c8-46cf-46b2-bfa4-89000307cf18"
	tap113FortressOracle = "027dd013-baa7-4111-b3c9-f4d1414e9c45"
)

func tap113UlalekBoard(t *testing.T, extra ...string) (*game.Game, *game.Player, uuid.UUID) {
	t.Helper()
	g := effectstest.NewCatalogGame(t)
	me := g.Seats[0]
	effectstest.AdvanceToMain(t, g)
	g.WithWriteLock(func() { me.Hand.Cards = nil })
	push := func(name string) {
		switch name {
		case "Plains", "Swamp":
			effectstest.PushCatalogPermanent(g, me.ID, name, "Basic Land — "+name, "", false)
		case "Sol Ring":
			effectstest.PushCatalogPermanent(g, me.ID, name, "Artifact", effectstest.SolRingOracle, false)
		case "Talisman of Impulse":
			effectstest.PushCatalogPermanent(g, me.ID, name, "Artifact", tap113ImpulseOracle, false)
		case "Clifftop Retreat":
			effectstest.PushCatalogPermanent(g, me.ID, name, "Land", tap113ClifftopOracle, false)
		case "Glacial Fortress":
			effectstest.PushCatalogPermanent(g, me.ID, name, "Land", tap113FortressOracle, false)
		default:
			t.Fatalf("no source %q", name)
		}
	}
	for _, n := range append([]string{"Plains", "Sol Ring", "Talisman of Impulse", "Clifftop Retreat"}, extra...) {
		push(n)
	}
	id := uuid.New()
	g.WithWriteLock(func() {
		me.Command.PushTop(game.Card{
			InstanceID: id, Name: "Ulalek, Fused Atrocity", TypeLine: "Legendary Creature — Eldrazi",
			ManaCost: "{C/W}{C/U}{C/B}{C/R}{C/G}", OracleID: tap113UlalekOracle, Power: 2, Toughness: 5,
			Owner: me.ID, Controller: me.ID, IsCommander: true, KnownBy: map[uuid.UUID]bool{me.ID: true},
		})
	})
	return g, me, id
}

func TestAutoTapPaysUlalekWithSolRingsColorless(t *testing.T) {
	for _, extra := range [][]string{nil, {"Glacial Fortress"}, {"Glacial Fortress", "Plains"}} {
		g, me, id := tap113UlalekBoard(t, extra...)
		offered := false
		for _, m := range legal.EnumerateFor(g, me.ID) {
			offered = offered || m.Type == "cast_spell" && m.Source == id
		}
		if !offered {
			t.Errorf("extra %v: Ulalek isn't offered", extra)
			continue
		}
		if err := g.CastSpell(me.ID, id, game.CastSpellParams{FromZone: "command", Strict: true, AutoTap: true}); err != nil {
			t.Errorf("extra %v: cast Ulalek from the command zone: %v", extra, err)
		}
	}
}

// The offer agrees with the payment under a reserve: with each source in
// turn priced for a held card, every lock the offer carries leaves the
// cast payable.
func TestAutoTapPaysUlalekUnderEachOffersLocks(t *testing.T) {
	for _, extra := range [][]string{nil, {"Glacial Fortress"}, {"Glacial Fortress", "Plains"}} {
		for k := range 4 + len(extra) {
			g, me, id := tap113UlalekBoard(t, extra...)
			var mine []game.Card
			for _, c := range g.Battlefield.Cards {
				if c.Controller == me.ID {
					mine = append(mine, c)
				}
			}
			target := mine[k]
			opts := legal.Options{KeepManaSources: func(_ legal.ManaKeepCast, c legal.TargetCandidate) float64 {
				if c.ID == target.InstanceID {
					return 1
				}
				return 0
			}}
			offered := false
			for _, m := range legal.EnumerateForWithOptions(g, me.ID, opts) {
				if m.Type != "cast_spell" || m.Source != id {
					continue
				}
				offered = true
				var p struct {
					Locked []string `json:"locked_sources"`
				}
				_ = json.Unmarshal(m.Params, &p)
				var locked []uuid.UUID
				for _, s := range p.Locked {
					locked = append(locked, uuid.MustParse(s))
				}
				err := g.CastSpell(me.ID, id, game.CastSpellParams{FromZone: "command", Strict: true, AutoTap: true, LockedSources: locked})
				if err != nil {
					t.Errorf("extra %v, price %s: offered with %d locks, refused: %v", extra, target.Name, len(locked), err)
				}
				break
			}
			if !offered {
				t.Errorf("extra %v, price %s: Ulalek isn't offered", extra, target.Name)
			}
		}
	}
}
