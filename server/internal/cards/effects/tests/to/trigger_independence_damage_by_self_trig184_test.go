package teststo

import (
	"testing"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects/effectstest"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// trigger_independence_damage_by_self_trig184_test.go — trig184, #10013's
// tail: "whenever this creature deals damage" rows written as closures the
// registry can't read (The Foretold Soldier, Stigma Lasher, Kiyomaro…)
// declared no DamageWatch.BySelf, so beside two pings they asked "<card>
// watches damage." They now declare it, and a probe of every catalog row
// keeps a new closure of that shape from leaving it out.

const (
	kiyomaroOracleTrig184     = "340ec369-1761-4134-a96d-5537b4e08703"
	stigmaLasherOracleTrig184 = "7e4a1286-cac6-491f-a32d-64fb98d35de2"
	fleshReaverOracleTrig184  = "a143fdfe-f1aa-4eab-8c81-8c72a4dc1695"
	earlOfSquirrelTrig184     = "edc4d1fb-f482-4f2b-985e-1e4d5941e574"
	luXunOracleTrig184        = "ea658352-abef-4201-b20c-f5c5809d1d3e"
	kjeldoranGargoyleTrig184  = "b82d1104-8a54-4745-ba8b-eeddcb657338"
	syrCarahOracleTrig184     = "c3da0550-b816-4aed-8174-ddde199b6589"
)

// ownDamageUndeclaredTrig184 are rows that match only their own object's
// damage under the probe below but must not declare BySelf: Syr Carah also
// triggers on damage an instant or sorcery spell her controller controls
// deals, which the probe's permanents don't stand for.
var ownDamageUndeclaredTrig184 = map[string]bool{syrCarahOracleTrig184: true}

// Every catalog row that watches only damage being dealt, isn't already
// CombatOnly, and matches its own object's damage but no other object's,
// declares DamageWatch.BySelf.
func TestEveryOwnDamageRowDeclaresBySelf(t *testing.T) {
	parallelUnlessRace(t)
	if len(effectstest.ProductionDefKeys) == 0 {
		t.Fatal("TestMain did not capture the production catalog keys")
	}
	g := effectstest.NewCatalogGame(t)
	me, opp := g.Seats[0], g.Seats[1]
	probed := 0
	for _, key := range effectstest.ProductionDefKeys {
		d := effects.Defs[key]
		if d == nil {
			continue
		}
		for i, r := range d.Triggered {
			if r.AppliesTo == nil || len(r.Watches) != 1 || r.Watches[0] != game.EventDealDamage || r.DamageWatch.CombatOnly {
				continue
			}
			if r.DamageWatch.BySelf && !ownDamageUndeclaredTrig184[key] {
				continue
			}
			probed++
			src := effectstest.PushCatalogPermanent(g, me.ID, key, "Creature — Ninja Rogue Human Vampire", key, false)
			mine := effectstest.PushCatalogPermanent(g, me.ID, "Other", "Creature — Ninja Rogue Human Vampire", "", false)
			theirs := effectstest.PushCatalogPermanent(g, opp.ID, "Their Other", "Creature — Ninja Rogue Human Vampire", "", false)
			card, _ := g.LookupCardForEffect(src)
			applies := func(from uuid.UUID, combat bool, target uuid.UUID) (out bool) {
				g.WithWriteLock(func() {
					out = r.AppliesTo(game.Event{Kind: game.EventDealDamage, Source: from, Target: target,
						Actor: me.ID, Amount: 3, Combat: combat, CombatStep: map[bool]string{true: game.CombatStepRegular}[combat]},
						&card, game.Characteristic{}, g)
				})
				return out
			}
			own, other := false, false
			for _, combat := range []bool{false, true} {
				for _, target := range []uuid.UUID{opp.ID, me.ID, mine, theirs} {
					own = own || applies(src, combat, target)
					for _, from := range []uuid.UUID{mine, theirs} {
						other = other || applies(from, combat, target)
					}
				}
			}
			switch {
			case ownDamageUndeclaredTrig184[key] && r.DamageWatch.BySelf:
				t.Errorf("%s row %d (%s) declares a by-self damage watch, but it also sees its spells' damage", key, i, r.Key)
			case own && !other && !ownDamageUndeclaredTrig184[key]:
				t.Errorf("%s row %d (%s) sees only its own object's damage: declare DamageWatch{BySelf: true} (effects.WithDamageBySelf)", key, i, r.Key)
			}
		}
	}
	if probed < 100 {
		t.Fatalf("probed %d damage rows, want the catalog's", probed)
	}
}

// Two pings off one entry beside six of the tail's watchers under the
// pinging seat: none of them dealt the damage. On develop it asked
// "Kiyomaro, First to Stand watches damage." The pings still land.
func TestTailOwnDamageWatchersBesidePingersDoNotAsk(t *testing.T) {
	for _, o := range []string{kiyomaroOracleTrig184, stigmaLasherOracleTrig184, fleshReaverOracleTrig184,
		earlOfSquirrelTrig184, luXunOracleTrig184, kjeldoranGargoyleTrig184} {
		t.Run(o, func(t *testing.T) {
			g, me := pingersBeside8177(t)
			effectstest.PushCatalogPermanent(g, me.ID, o, "Creature — Human", o, false)
			before := make([]int, len(g.Seats))
			for i, p := range g.Seats {
				before[i] = p.Life
			}
			effectstest.B20CastCreature(t, g, me, "Walking Corpse", "Creature — Zombie", "", 2, 2)
			if ch := effectstest.SettleUntilOrderPrompt(t, g); ch != nil {
				t.Fatalf("asked for an order: %q", ch.TriggerOrderWhy)
			}
			for i, p := range g.Seats {
				want := before[i]
				if p.ID != me.ID {
					want -= 2
				}
				if p.Life != want {
					t.Errorf("seat %d life %d → %d, want %d", i, before[i], p.Life, want)
				}
			}
		})
	}
}
