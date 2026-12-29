package teststo

import (
	"testing"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects/effectstest"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// trigger_independence_combat_damage_8177_test.go — #8177: a "deals
// combat damage to a player" row watches EventDealDamage, so the reactor
// rule read it as reacting to the noncombat damage a batch deals (Yuriko,
// Ninja of the Deep Hours, Ongoing Investigation, Evercoat Ursine and
// Disa beside pingers; 6 prompts in trig51's audit). Combat damage is
// dealt only in a combat damage step (CR 510.2).

const (
	yurikoOracle8177              = "a7043fbd-1dfd-42cf-be4b-cc343d0949e5"
	ninjaOfTheDeepHoursOracle8177 = "1f3c2b00-0000-4ae1-9650-9553accac52e"
	ongoingInvestigationOracle    = "68227832-2916-49b9-92bb-c09b8a0c13f5"
	evercoatUrsineOracle8177      = "65c32889-3d70-449f-af76-05385c78c5a9"
	disaOracle8177                = "283bfc53-afd3-4d21-b7d5-5baba4232422"

	// anyDamageWatcher8177 is a probe: "whenever a source you control
	// deals damage, draw a card", which noncombat damage triggers.
	anyDamageWatcher8177 = "test-8177-any-damage-watcher"
)

// Every catalog row that declares a combat-only damage filter matches no
// noncombat damage: a creature of its controller's dealing damage to an
// opponent, with Combat unset. The same event with Combat set must match
// for at least one row, or the probe proves nothing.
func TestDamageWatchRowsMatchOnlyCombatDamage(t *testing.T) {
	if len(effectstest.ProductionDefKeys) == 0 {
		t.Fatal("TestMain did not capture the production catalog keys")
	}
	g := effectstest.NewCatalogGame(t)
	me, opp := g.Seats[0], g.Seats[1]
	seen, matchedCombat := 0, 0
	for _, key := range effectstest.ProductionDefKeys {
		d := effects.Defs[key]
		if d == nil {
			continue
		}
		for i, r := range d.Triggered {
			// A BySelf-only row is trig151's probe's.
			if !r.DamageWatch.CombatOnly {
				continue
			}
			seen++
			if r.AppliesTo == nil {
				t.Errorf("%s row %d: a damage watch with no AppliesTo matches everything", key, i)
				continue
			}
			// The row's own object is the damage source, a creature its
			// controller controls with every creature type, so "this
			// deals", "a creature you control" and "a Ninja you control"
			// all pass but for combat.
			src := effectstest.PushCatalogPermanent(g, me.ID, key, "Creature — Ninja Rogue Human Vampire", key, false)
			card, _ := g.LookupCardForEffect(src)
			applies := func(combat bool, target uuid.UUID) (out bool) {
				g.WithWriteLock(func() {
					out = r.AppliesTo(game.Event{Kind: game.EventDealDamage, Source: src, Target: target,
						Actor: me.ID, Amount: 3, Combat: combat, CombatStep: map[bool]string{true: game.CombatStepRegular}[combat]},
						&card, game.Characteristic{}, g)
				})
				return out
			}
			for _, target := range []uuid.UUID{opp.ID, me.ID} {
				if applies(false, target) {
					t.Errorf("%s row %d declares a combat-only damage watch but matches noncombat damage", key, i)
				}
			}
			if applies(true, opp.ID) {
				matchedCombat++
			}
		}
	}
	if seen < 4 {
		t.Fatalf("%d damage watches in the catalog, want the helpers' and Yuriko's and Evercoat Ursine's", seen)
	}
	if matchedCombat == 0 {
		t.Fatal("no damage-watch row matched combat damage to an opponent: the probe's events are wrong")
	}
}

func TestTheCombatDamageRowsDeclareTheirFilter(t *testing.T) {
	for name, oracle := range map[string]string{
		"Yuriko, the Tiger's Shadow": yurikoOracle8177,
		"Ninja of the Deep Hours":    ninjaOfTheDeepHoursOracle8177,
		"Ongoing Investigation":      ongoingInvestigationOracle,
		"Evercoat Ursine":            evercoatUrsineOracle8177,
		"Disa the Restless":          disaOracle8177,
	} {
		found := false
		for _, r := range game.CatalogTriggers(oracle) {
			found = found || r.DamageWatch.CombatOnly
		}
		if !found {
			t.Errorf("%s: no row declares a combat-only damage watch", name)
		}
	}
}

// pingersBeside8177 is Impact Tremors and Molten Gatekeeper under the
// active seat, with each oracle's permanent under an opponent.
func pingersBeside8177(t *testing.T, oracles ...string) (*game.Game, *game.Player) {
	g := effectstest.NewCatalogGame(t)
	me, opp := g.Seats[0], g.Seats[1]
	for _, p := range g.Seats {
		p.TriggerOrder = game.TriggerOrderWhenItMatters
	}
	effectstest.PushCatalogPermanent(g, me.ID, "Impact Tremors", "Enchantment", effectstest.ImpactTremorsOracle, false)
	effectstest.PushCatalogPermanent(g, me.ID, "Molten Gatekeeper", "Creature — Elemental", effectstest.MoltenGatekeeperOracle, false)
	for _, o := range oracles {
		effectstest.PushCatalogPermanent(g, opp.ID, o, "Creature — Ninja", o, false)
	}
	return g, me
}

// Two pings off one entry beside an opponent's Yuriko, Ninja of the Deep
// Hours and Ongoing Investigation: none of them sees noncombat damage.
// On the base it asked "<card> watches damage."
func TestCombatDamageWatchersBesidePingersDoNotAsk(t *testing.T) {
	g, me := pingersBeside8177(t, yurikoOracle8177, ninjaOfTheDeepHoursOracle8177, ongoingInvestigationOracle)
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
}

// A watcher of any damage a source deals still sees the pings: the
// prompt stays, counted under reactor.
func TestAnyDamageWatcherBesidePingersStillAsks(t *testing.T) {
	effectstest.RegisterForTest(t, effects.Spec{
		OracleID: anyDamageWatcher8177, Name: "Any Damage Probe",
		Triggered: []game.TriggeredAbility{
			effects.On(game.EventDealDamage, func(ev game.Event, source *game.Card, _ game.Characteristic, g *game.Game) bool {
				c, ok := g.LookupCardForEffect(ev.Source)
				return ok && c.Controller == source.Controller
			}, "Any Damage Probe — draw a card", effects.Do(effects.DrawCards{N: 1})),
		},
	})
	g, me := pingersBeside8177(t, yurikoOracle8177)
	effectstest.PushCatalogPermanent(g, me.ID, "Any Damage Probe", "Enchantment", anyDamageWatcher8177, false)
	before := promptsByReason(t, game.TriggerOrderReasonReactor)
	effectstest.B20CastCreature(t, g, me, "Walking Corpse", "Creature — Zombie", "", 2, 2)
	if ch := effectstest.SettleUntilOrderPrompt(t, g); ch == nil {
		t.Fatal("no prompt, want one")
	}
	if got := promptsByReason(t, game.TriggerOrderReasonReactor) - before; got != 1 {
		t.Errorf("counted %v under reactor, want 1", got)
	}
}
