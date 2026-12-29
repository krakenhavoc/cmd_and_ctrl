package teststo

import (
	"testing"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects/effectstest"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// trigger_independence_damage_by_self_trig151_test.go — trig151: a
// "whenever this creature deals damage" row watches EventDealDamage, so
// the reactor rule read it as reacting to the damage any batch item deals.
// In trig151's 30 logged precon games Exalted Angel asked "Exalted Angel
// watches damage" beside Whispering Snitch's ping and Mirko's counter
// (seed 151203, turns 13–15). The row sees only damage its own object
// deals, so a batch whose items name every object they have deal damage,
// none of them the watcher, gives the same game in every order.

const (
	exaltedAngelOracleTrig151    = "2f6e9ab8-6951-4c5f-bcde-0e96e0fe87f2"
	hypnoticSpecterOracleTrig151 = "759af941-f6a3-4726-91f2-9b1e4e55ea71"
	vedalkenHereticOracleTrig151 = "001c6369-df13-427d-89df-718d5c09f382"
	warriorAngelOracleTrig151    = "97140551-341a-40a1-93fe-0fcaa0c3be33"

	// selfPingerTrig151 is a probe: Molten Gatekeeper's ping beside
	// "whenever this deals damage, draw a card", so the watcher is one of
	// the batch's dealers.
	selfPingerTrig151 = "test-trig151-self-pinger"
)

// Every catalog row that declares a by-self damage filter matches no
// damage another object deals, combat or not, to a player or a creature.
// The same events from the row's own object must match for some row, or
// the probe proves nothing.
func TestDamageBySelfRowsMatchOnlyTheirOwnDamage(t *testing.T) {
	if len(effectstest.ProductionDefKeys) == 0 {
		t.Fatal("TestMain did not capture the production catalog keys")
	}
	g := effectstest.NewCatalogGame(t)
	me, opp := g.Seats[0], g.Seats[1]
	seen, matchedOwn := 0, 0
	for _, key := range effectstest.ProductionDefKeys {
		d := effects.Defs[key]
		if d == nil {
			continue
		}
		for i, r := range d.Triggered {
			if !r.DamageWatch.BySelf {
				continue
			}
			seen++
			if r.AppliesTo == nil {
				t.Errorf("%s row %d: a damage watch with no AppliesTo matches everything", key, i)
				continue
			}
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
			own := false
			for _, combat := range []bool{false, true} {
				for _, target := range []uuid.UUID{opp.ID, me.ID, mine, theirs} {
					own = own || applies(src, combat, target)
					for _, from := range []uuid.UUID{mine, theirs} {
						if applies(from, combat, target) {
							t.Errorf("%s row %d declares a by-self damage watch but matches damage another object deals", key, i)
						}
					}
				}
			}
			if own {
				matchedOwn++
			}
		}
	}
	t.Logf("%d rows declare a by-self damage watch, %d of them matched their own object's damage", seen, matchedOwn)
	if seen < 60 {
		t.Fatalf("%d by-self damage watches in the catalog, want the registry's and the card files'", seen)
	}
	if matchedOwn == 0 {
		t.Fatal("no by-self row matched its own object's damage: the probe's events are wrong")
	}
}

func TestTheOwnDamageRowsDeclareTheirFilter(t *testing.T) {
	for name, oracle := range map[string]string{
		"Exalted Angel":    exaltedAngelOracleTrig151,
		"Warrior Angel":    warriorAngelOracleTrig151,
		"Hypnotic Specter": hypnoticSpecterOracleTrig151,
		"Vedalken Heretic": vedalkenHereticOracleTrig151,
	} {
		found := false
		for _, r := range game.CatalogTriggers(oracle) {
			found = found || r.DamageWatch.BySelf
		}
		if !found {
			t.Errorf("%s: no row declares a by-self damage watch", name)
		}
	}
}

// Two pings off one entry beside Exalted Angel, Hypnotic Specter and
// Vedalken Heretic under the pinging seat: none of them dealt the damage.
// On develop it asked "Exalted Angel watches damage." The pings still land.
func TestOwnDamageWatchersBesidePingersDoNotAsk(t *testing.T) {
	g, me := pingersBeside8177(t)
	for _, o := range []string{exaltedAngelOracleTrig151, hypnoticSpecterOracleTrig151, vedalkenHereticOracleTrig151} {
		effectstest.PushCatalogPermanent(g, me.ID, o, "Creature — Angel", o, false)
	}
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

// When the watcher is itself one of the batch's dealers, the order shows:
// its draw goes on the stack between the pings. The prompt stays.
func TestOwnDamageWatcherThatPingsStillAsks(t *testing.T) {
	ping := game.CatalogTriggers(effectstest.MoltenGatekeeperOracle)
	if len(ping) == 0 {
		t.Fatal("Molten Gatekeeper has no rows")
	}
	effectstest.RegisterForTest(t, effects.Spec{
		OracleID: selfPingerTrig151, Name: "Self Pinger Probe",
		Triggered: []game.TriggeredAbility{
			ping[0],
			effects.On(game.EventDealDamage, effects.ThisDealtDamage, "Self Pinger Probe — draw a card", effects.Do(effects.DrawCards{N: 1})),
		},
	})
	if !game.CatalogTriggers(selfPingerTrig151)[1].DamageWatch.BySelf {
		t.Fatal("the registry did not declare the probe's ThisDealtDamage row BySelf")
	}
	g, me := pingersBeside8177(t)
	effectstest.PushCatalogPermanent(g, me.ID, "Self Pinger Probe", "Creature — Elemental", selfPingerTrig151, false)
	before := promptsByReason(t, game.TriggerOrderReasonReactor)
	effectstest.B20CastCreature(t, g, me, "Walking Corpse", "Creature — Zombie", "", 2, 2)
	if ch := effectstest.SettleUntilOrderPrompt(t, g); ch == nil {
		t.Fatal("no prompt, want one")
	}
	if got := promptsByReason(t, game.TriggerOrderReasonReactor) - before; got != 1 {
		t.Errorf("counted %v under reactor, want 1", got)
	}
}
