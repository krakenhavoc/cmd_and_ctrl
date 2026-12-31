package teststo

import (
	"fmt"
	"sort"
	"strings"
	"testing"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects/effectstest"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// trigger_independence_combat_damage_8627_test.go — #8627: #8529 gave
// every row built with effects.OnCombatDamage its combat-only damage
// filter, but rows written as a game.TriggeredAbility literal (the
// Swords, Old Gnawbone, Edward Kenway and ninety more) declared nothing,
// so the trigger-order check read them as watching a batch's noncombat
// damage and two pings asked "<card> watches damage" for nothing. Combat
// damage is dealt only in a combat damage step (CR 510.2).

// combatOnlyProbe8627 is the result of driving one catalog row's
// AppliesTo with damage events that differ only in being combat damage.
type combatOnlyProbe8627 struct {
	combat, noncombat bool
}

// probeDamageRow8627 drives row r of the catalog card key with damage
// from the row's own object, from a creature the object is attached to
// (an Equipment's or Aura's "equipped creature"), from another creature
// of its controller's and from an opponent's creature, to each player and
// to an opponent's creature, once as combat damage and once not.
func probeDamageRow8627(t *testing.T, g *game.Game, key string, r game.TriggeredAbility) (out combatOnlyProbe8627) {
	t.Helper()
	me, opp := g.Seats[0], g.Seats[1]
	const types = "Creature — Ninja Rogue Human Vampire Dragon Elemental"
	host := effectstest.PushCatalogPermanent(g, me.ID, "Host", types, "", false)
	mate := effectstest.PushCatalogPermanent(g, me.ID, "Mate", types, "", false)
	foe := effectstest.PushCatalogPermanent(g, opp.ID, "Foe", types, "", false)
	relic := effectstest.PushCatalogPermanent(g, me.ID, "Relic", "Artifact", "", false)
	// An artifact creature of its controller's: "whenever an artifact
	// creature you control deals combat damage" (Sharding Sphinx, trig154).
	golem := effectstest.PushCatalogPermanent(g, me.ID, "Golem", "Artifact Creature — Golem Ninja Rogue Human Vampire Dragon Elemental", "", false)
	spell := uuid.New()
	g.Stack.PushTop(game.Card{InstanceID: spell, Name: "Bolt", TypeLine: "Instant", Owner: me.ID, Controller: me.ID})
	src := effectstest.PushCatalogPermanent(g, me.ID, key, types, key, false)
	g.WithWriteLock(func() {
		for i := range g.Battlefield.Cards {
			if g.Battlefield.Cards[i].InstanceID == src {
				g.Battlefield.Cards[i].AttachedTo = game.TargetRef{Kind: game.TargetCard, ID: host}
			}
		}
	})
	card, _ := g.LookupCardForEffect(src)
	card.AttachedTo = game.TargetRef{Kind: game.TargetCard, ID: host}
	for _, from := range []uuid.UUID{src, host, mate, foe, relic, golem, spell} {
		actor := me.ID
		if from == foe {
			actor = opp.ID
		}
		for _, to := range []uuid.UUID{opp.ID, me.ID, foe, mate} {
			for _, combat := range []bool{false, true} {
				ev := game.Event{Kind: game.EventDealDamage, Source: from, Target: to,
					Actor: actor, Amount: 3, Combat: combat}
				if combat {
					ev.CombatStep = game.CombatStepRegular
				}
				matched := func() (m bool) {
					defer func() {
						if recover() != nil {
							m = false
						}
					}()
					g.WithWriteLock(func() {
						m = r.AppliesTo(ev, &card, game.Characteristic{}, g)
					})
					return m
				}()
				if matched && combat {
					out.combat = true
				}
				if matched && !combat {
					out.noncombat = true
				}
			}
		}
	}
	return out
}

// Every catalog row that watches only damage being dealt, and whose
// AppliesTo matches some combat damage event but none of the same events
// as noncombat damage, declares the combat-only filter. A row the probe
// can't make match at all (it reads state the probe doesn't build) isn't
// judged; TestCombatDamageRowsOf8627DeclareTheirFilter names the ones
// #8627 found by reading.
func TestCombatOnlyDamageRowsDeclareTheirFilter(t *testing.T) {
	parallelUnlessRace(t)
	if len(effectstest.ProductionDefKeys) == 0 {
		t.Fatal("TestMain did not capture the production catalog keys")
	}
	var missing, wrong []string
	judged := 0
	for _, key := range effectstest.ProductionDefKeys {
		d := effects.Defs[key]
		if d == nil {
			continue
		}
		for i, r := range d.Triggered {
			if r.AppliesTo != nil && r.DamageWatch.CombatOnly {
				if p := probeDamageRow8627(t, effectstest.NewCatalogGame(t), key, r); p.noncombat {
					wrong = append(wrong, fmt.Sprintf("%s row %d %q", key, i, r.Key))
				}
				continue
			}
			if r.AppliesTo == nil || r.DamageWatch != (game.DamageWatch{}) ||
				len(r.Watches) != 1 || r.Watches[0] != game.EventDealDamage {
				continue
			}
			p := probeDamageRow8627(t, effectstest.NewCatalogGame(t), key, r)
			if !p.combat {
				continue
			}
			judged++
			if !p.noncombat {
				missing = append(missing, fmt.Sprintf("%s row %d %q", key, i, r.Key))
			}
		}
	}
	sort.Strings(missing)
	if len(missing) > 0 {
		t.Errorf("%d rows see only combat damage but declare no DamageWatch{CombatOnly: true} "+
			"(use effects.OnCombatDamage or effects.CombatDamageOnly):\n  %s", len(missing), strings.Join(missing, "\n  "))
	}
	sort.Strings(wrong)
	if len(wrong) > 0 {
		t.Errorf("%d rows declare DamageWatch{CombatOnly: true} but match noncombat damage:\n  %s", len(wrong), strings.Join(wrong, "\n  "))
	}
	if judged < 10 {
		t.Fatalf("judged %d damage rows: the probe's events are wrong", judged)
	}
}

// The rows #8627 found by reading whose AppliesTo also asks for state the
// probe doesn't build (a monstrous creature, a token, a commander, a
// Vehicle, a Faerie, an Equipment on a creature, an opponent who attacked
// last turn), so TestCombatOnlyDamageRowsDeclareTheirFilter can't judge
// them: each declares its combat-only filter.
func TestCombatDamageRowsOf8627DeclareTheirFilter(t *testing.T) {
	for name, oracle := range map[string]string{
		"Polis Crusher":              "ffd6f55f-2592-46a5-94da-cb9424783004",
		"Soundwave, Sonic Spy":       "cc18e782-a965-404f-96f1-348f3ed799fd",
		"Kediss, Emberclaw Familiar": "d9c87cc2-943e-49b6-becc-748857549617",
		"O-Kagachi, Vengeful Kami":   "300715a0-4f95-4212-9e13-558434c9d1a4",
		"Critter Behind the Camera":  "65a5c950-5e53-4560-882a-e574155223f7",
		"Edward Kenway":              "b2fe6d17-d045-45c6-9ca2-21e73d2e38d2",
		"Alela, Cunning Conqueror":   "1cae5752-b4af-4a8f-8c8c-2493e163083b",
		"Old Gnawbone":               oldGnawboneOracle8627,
		"Sword of War and Peace":     swordOfWarAndPeaceOracle8627,
		"Phage the Untouchable":      phageOracle8627,
		"Stinkweed Imp":              stinkweedImpOracle8627,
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

const (
	oldGnawboneOracle8627        = "dff3f4c7-f792-4ca3-9b0a-0738e70664d9"
	swordOfWarAndPeaceOracle8627 = "b10ad415-0aae-4d70-82e6-a4055a40cbe4"
	phageOracle8627              = "09d01406-b529-4c3b-900e-d8c889a4c400"
	stinkweedImpOracle8627       = "e005bc76-4985-4ec6-b9f6-cf6d0d9f5df4"
	edwardKenwayOracle8627       = "b2fe6d17-d045-45c6-9ca2-21e73d2e38d2"
)

// Two pings off one entry (Impact Tremors beside Molten Gatekeeper)
// beside an opponent's Old Gnawbone, Sword of War and Peace, Phage,
// Stinkweed Imp and Edward Kenway: none of them sees noncombat damage, so
// the batch doesn't ask. On the base it asked "<card> watches damage."
func TestCombatDamageLiteralsBesidePingersDoNotAsk(t *testing.T) {
	g, me := pingersBeside8177(t, oldGnawboneOracle8627, swordOfWarAndPeaceOracle8627, phageOracle8627,
		stinkweedImpOracle8627, edwardKenwayOracle8627)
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
