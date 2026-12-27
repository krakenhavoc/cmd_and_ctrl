package teststo

import (
	"testing"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects/effectstest"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// trigger_independence_token_cda_8617_test.go — #8617, part 1 (the trig90
// audit): Disa the Restless' Tarmogoyf token was read as rules-bearing for
// its own characteristic-defining ability, so every batch beside Disa's
// second trigger asked "The game can't yet compare Disa the Restless'
// trigger with the others".

const (
	goyfMaker8617    = "test-8617-goyf-maker"
	combatMill8617   = "test-8617-combat-mill"
	combatBoard8617  = "test-8617-combat-board-reader"
	shrinkBoard8617  = "test-8617-everything-shrinks"
	tarmogoyfKey8617 = "token:tarmogoyf"
)

// Every static that declares GraveyardCDA is a layer-7a one that applies
// to no object but its source, changes nothing but power and toughness,
// and gives a toughness of at least 1 whatever the graveyards hold.
func TestGraveyardCDAStaticsSizeOnlyTheirSource(t *testing.T) {
	if len(effectstest.ProductionDefKeys) == 0 {
		t.Fatal("TestMain did not capture the production catalog keys")
	}
	declared := 0
	for _, key := range effectstest.ProductionDefKeys {
		d := effects.Defs[key]
		if d == nil {
			continue
		}
		for i, st := range d.Static {
			if !st.GraveyardCDA {
				continue
			}
			declared++
			if st.Layer != game.Layer7PT || st.SubLayer != game.SubLayer7A_CDA || st.RemovesAbilities ||
				st.DependsOnLifeTotal || st.DependsOnHandSize || st.DependsOnLibraryTop || st.DependsOnLibrarySize {
				t.Errorf("%s static %d declares GraveyardCDA but isn't a layer-7a one that reads graveyards alone", key, i)
			}
			if st.AppliesTo == nil || st.Apply == nil {
				t.Errorf("%s static %d declares GraveyardCDA with no AppliesTo or Apply", key, i)
				continue
			}
			g := effectstest.NewCatalogGame(t)
			me, opp := g.Seats[0], g.Seats[1]
			src := effectstest.PushToken(g, me.ID, game.Card{Name: "Probe", TypeLine: "Token Creature — Lhurgoyf", TokenKey: key})
			effectstest.PushToken(g, me.ID, game.Card{Name: "Probe", TypeLine: "Token Creature — Lhurgoyf", TokenKey: key})
			effectstest.B12Creature(g, opp.ID, "Probe Bear", "Creature — Bear", 2, 2)
			check := func(state string) (pt [2]int) {
				g.WithWriteLock(func() {
					var source *game.Card
					for j := range g.Battlefield.Cards {
						if g.Battlefield.Cards[j].InstanceID == src {
							source = &g.Battlefield.Cards[j]
						}
					}
					for j := range g.Battlefield.Cards {
						c := &g.Battlefield.Cards[j]
						if got, want := st.AppliesTo(c, g, source), c.InstanceID == src; got != want {
							t.Errorf("%s static %d applies to %s = %v, want %v (%s)", key, i, c.Name, got, want, state)
						}
					}
					var after game.Characteristic
					st.Apply(&after, source, g, source)
					if after.Toughness < 1 {
						t.Errorf("%s static %d sets toughness %d with %s", key, i, after.Toughness, state)
					}
					pt = [2]int{after.Power, after.Toughness}
				})
				return pt
			}
			empty := check("empty graveyards")
			// Nothing on the battlefield, in a hand or in a library counts.
			effectstest.B12Permanent(g, me.ID, "Probe Rock", "Artifact")
			effectstest.B02TopOfLibrary(me, "Probe Library Card", "Instant")
			me.Life, opp.Life = 7, 3
			if got := check("a changed board"); got != empty {
				t.Errorf("%s static %d changed with the board: %v → %v", key, i, empty, got)
			}
			for _, p := range []*game.Player{me, opp} {
				effectstest.B17GraveyardCard(p, "Dead Bear", "Creature — Bear", "{1}{G}")
				effectstest.B17GraveyardCard(p, "Dead Land", "Land", "")
			}
			if got := check("cards in graveyards"); got == empty {
				t.Errorf("%s static %d reads nothing from the graveyards", key, i)
			}
		}
	}
	if declared == 0 {
		t.Fatal("no GraveyardCDA static in the catalog: the probe reads the wrong registry")
	}
}

// t8617Combat is one attacker of mine that connects and one that dies to
// its blocker, beside the given permanents, taken to the batch combat
// damage makes.
func t8617Combat(t *testing.T, cards ...[3]string) (*game.Game, *game.Player, *game.PendingChoice) {
	t.Helper()
	g := effectstest.NewCatalogGame(t)
	me, opp := g.Seats[g.Turn.ActiveSeat], g.Seats[(g.Turn.ActiveSeat+1)%len(g.Seats)]
	for _, p := range g.Seats {
		p.TriggerOrder = game.TriggerOrderWhenItMatters
	}
	for _, c := range cards {
		effectstest.PushCatalogPermanent(g, me.ID, c[0], c[1], c[2], false)
	}
	for i := 0; i < 3; i++ {
		effectstest.B02TopOfLibrary(me, "Library Card", "Instant")
	}
	connects := effectstest.B12Creature(g, me.ID, "Connects", "Creature — Bear", 3, 3)
	trades := effectstest.B12Creature(g, me.ID, "Dies", "Creature — Bear", 2, 2)
	blocker := effectstest.B12Creature(g, opp.ID, "Blocker", "Creature — Wall", 5, 5)
	effectstest.DeclareAttack(t, g, opp.ID, connects, trades)
	effectstest.AdvanceTo(t, g, game.StepDeclareBlockers)
	if err := g.DeclareBlocker(blocker, trades); err != nil {
		t.Fatal(err)
	}
	effectstest.LockInBlocks(t, g)
	effectstest.AdvanceTo(t, g, game.StepCombatDamage)
	return g, me, effectstest.SettleUntilOrderPrompt(t, g)
}

func goyfs8617(g *game.Game, controller uuid.UUID) int {
	n := 0
	for _, c := range g.Battlefield.Cards {
		if c.Controller == controller && c.TokenKey == tarmogoyfKey8617 {
			n++
		}
	}
	return n
}

var (
	disa8617  = [3]string{"Disa the Restless", "Legendary Creature — Human Scout", disaOracle8156}
	cutthroat = [3]string{"Zulaport Cutthroat", "Creature — Human Rogue Ally", effectstest.ZulaportCutthroatOracle}
)

// The 9090403 shape. Failed on develop.
func TestDisaBesideZulaportCutthroatDoesNotAsk(t *testing.T) {
	g, me, ch := t8617Combat(t, disa8617, cutthroat)
	if ch != nil {
		t.Fatalf("asked for an order: %q", ch.TriggerOrderWhy)
	}
	effectstest.SettleWithoutPrompts(t, g)
	if got := goyfs8617(g, me.ID); got != 1 {
		t.Errorf("%d Tarmogoyf tokens, want 1", got)
	}
	// The opponent took the 3/3's damage and the drain; I gained the drain.
	if want := g.Seats[(g.Turn.ActiveSeat+2)%len(g.Seats)].Life + 2; me.Life != want {
		t.Errorf("life %d, want %d: the drain's 1", me.Life, want)
	}
}

// Garruk's Uprising watches the power a creature enters with, which the
// token's CDA sets from the graveyards.
func TestDisaBesideAnEntryPowerWatcherStillAsks(t *testing.T) {
	if _, _, ch := t8617Combat(t, disa8617, cutthroat, t75GarruksUprising); ch == nil {
		t.Fatal("Disa's token beside Garruk's Uprising did not ask")
	}
}

func register8617(t *testing.T, oracle, name string, row game.TriggeredAbility) {
	effectstest.RegisterForTest(t, effects.Spec{OracleID: oracle, Name: name, Triggered: []game.TriggeredAbility{row}})
}

func combatRow8617(label string, steps ...effects.Applier) game.TriggeredAbility {
	return effects.WheneverOneOrMoreCreaturesYouControlDealCombatDamageToAPlayer(effects.Creature(), label, effects.Do(steps...))
}

// An item that reads the token's power as it resolves ("if you control a
// Lhurgoyf with power 1 or greater") still asks.
func TestDisaBesideAnItemThatReadsTheTokensPowerStillAsks(t *testing.T) {
	register8617(t, combatBoard8617, "Board Reader Probe", combatRow8617("Board Reader Probe — gain 2 life",
		effects.If{Cond: effects.CondBoard{Name: "a Lhurgoyf with power 1 or greater", Test: func(ctx *effects.Context) bool {
			for _, c := range ctx.Game.Battlefield.Cards {
				if c.HasSubtype("Lhurgoyf") && c.CurrentPower() >= 1 {
					return true
				}
			}
			return false
		}}, Then: []effects.Applier{effects.GainLife{Amount: 2}}}))
	if _, _, ch := t8617Combat(t, disa8617, [3]string{"Board Reader Probe", "Enchantment", combatBoard8617}); ch == nil {
		t.Fatal("Disa's token beside a reader of its power did not ask")
	}
}

// A mill beside the token changes its size and nothing else, so the order
// shows only when something on the board could make the token die as it
// enters (CR 704.5f): with -1/-1 on everything a Tarmogoyf survives only
// once a card is in a graveyard. The maker is a probe, since Disa's own
// first ability watches a mill.
func TestAGraveyardSizedTokenBesideAMill(t *testing.T) {
	register8617(t, goyfMaker8617, "Goyf Maker Probe", combatRow8617("Goyf Maker Probe — create a Tarmogoyf",
		effects.CreateToken{Template: effects.TarmogoyfToken(), N: 1}))
	register8617(t, combatMill8617, "Combat Mill Probe", combatRow8617("Combat Mill Probe — mill a card",
		effects.MillCards{N: 1}))
	effectstest.RegisterForTest(t, effects.Spec{OracleID: shrinkBoard8617, Name: "Shrink Probe", Static: []game.StaticAbility{{
		Layer: game.Layer7PT, SubLayer: game.SubLayer7C_Modify,
		AppliesTo: func(c *game.Card, _ *game.Game, _ *game.Card) bool { return c.IsCreature() },
		Apply: func(c *game.Characteristic, _ *game.Card, _ *game.Game, _ *game.Card) {
			c.Power--
			c.Toughness--
		},
	}}})
	maker := [3]string{"Goyf Maker Probe", "Enchantment", goyfMaker8617}
	mill := [3]string{"Combat Mill Probe", "Enchantment", combatMill8617}
	g, me, ch := t8617Combat(t, maker, mill)
	if ch != nil {
		t.Fatalf("asked for an order with nothing to shrink the token: %q", ch.TriggerOrderWhy)
	}
	effectstest.SettleWithoutPrompts(t, g)
	if got := goyfs8617(g, me.ID); got != 1 {
		t.Errorf("%d Tarmogoyf tokens, want 1", got)
	}
	_, _, ch = t8617Combat(t, maker, mill, [3]string{"Shrink Probe", "Enchantment", shrinkBoard8617})
	if ch == nil {
		t.Fatal("did not ask, though the order decides whether the token survives")
	}
	if want := "One of these triggers can change the size of a token another creates, and Shrink Probe can decide whether it survives."; ch.TriggerOrderWhy != want {
		t.Errorf("why %q, want %q", ch.TriggerOrderWhy, want)
	}
}
