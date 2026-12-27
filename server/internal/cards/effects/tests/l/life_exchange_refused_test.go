package testsl

import (
	"testing"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects/effectstest"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// life_exchange_refused_test.go: CR 701.12a and 701.12g. If a player
// can't gain or can't lose the life an exchange needs, no part of the
// exchange happens: the creature keeps its power or toughness too.

const (
	xrLeylineOfPunishment = "2608df54-dfbe-417d-aef5-49afbdfb03da"
	xrTreeOfRedemption    = "1372dd15-cdb9-470c-b3e8-3423697e46e8"
	xrEvra                = "cf4b538d-7115-406d-94bf-bfa25197b6ef"
	xrSoulConduit         = "b48befc5-a9f2-4a64-a16d-c883b034ea9c"
)

func xrCantGain(_ *testing.T, g *game.Game, owner uuid.UUID) {
	effectstest.PushPermanentForTest(g, owner, "Leyline of Punishment", xrLeylineOfPunishment, "Enchantment")
}

func xrLifeLocked(_ *testing.T, g *game.Game, owner uuid.UUID) {
	effectstest.PushPermanentForTest(g, owner, "Platinum Emperion", effectstest.PlatinumEmperionOracle, "Artifact Creature — Golem")
}

func xrCantLose(t *testing.T, g *game.Game, _ uuid.UUID) {
	t.Helper()
	g.WithWriteLock(func() {
		g.PlayersCantLoseLifeForEffect(uuid.New(), g.UntilEndOfTurnDuration(), "Players can't lose life this turn")
	})
}

type xrLock func(*testing.T, *game.Game, uuid.UUID)

func TestLifeForCreatureStatExchangeIsRefusedWhole(t *testing.T) {
	for _, tc := range []struct {
		name, card, oracle string
		power, tough       int
		whose              int // the seat whose life is exchanged
		life               int
		lock               xrLock
	}{
		{"Tree of Perdition, can't gain", "Tree of Perdition", effectstest.TreeOfPerditionOracle, 0, 13, 1, 5, xrCantGain},
		{"Tree of Perdition, can't change", "Tree of Perdition", effectstest.TreeOfPerditionOracle, 0, 13, 1, 37, xrLifeLocked},
		{"Tree of Perdition, can't lose", "Tree of Perdition", effectstest.TreeOfPerditionOracle, 0, 13, 1, 37, xrCantLose},
		{"Tree of Redemption, can't gain", "Tree of Redemption", xrTreeOfRedemption, 0, 13, 0, 5, xrCantGain},
		{"Tree of Redemption, can't change", "Tree of Redemption", xrTreeOfRedemption, 0, 13, 0, 5, xrLifeLocked},
		{"Evra, can't gain", "Evra, Halcyon Witness", xrEvra, 4, 4, 0, 2, xrCantGain},
		{"Evra, can't lose", "Evra, Halcyon Witness", xrEvra, 4, 4, 0, 30, xrCantLose},
	} {
		t.Run(tc.name, func(t *testing.T) {
			g := effectstest.NewCatalogGame(t)
			me, who := g.Seats[0], g.Seats[tc.whose]
			effectstest.AdvanceToMain(t, g)
			who.Life = tc.life
			tc.lock(t, g, who.ID)
			id := effectstest.B12Push(g, me.ID, tc.card, "Creature — Test", tc.oracle, tc.power, tc.tough)
			params := game.ActivateAbilityParams{}
			if tc.whose != 0 {
				params.Targets = effectstest.AcPlayerRef(who.ID)
			}
			effectstest.B06AddMana(me, "C", "C", "C", "C")
			if err := g.ActivateCatalogAbility(me.ID, id, 0, params); err != nil {
				t.Fatal(err)
			}
			effectstest.PassPriorityAroundTable(t, g)
			if who.Life != tc.life {
				t.Errorf("life = %d, want %d: it can't move that way", who.Life, tc.life)
			}
			p, tough := effectstest.EffectivePower(t, g, id), effectstest.EffectiveToughness(t, g, id)
			if p != tc.power || tough != tc.tough {
				t.Errorf("the creature is %d/%d, want %d/%d: no part of the exchange happens", p, tough, tc.power, tc.tough)
			}
		})
	}
}

// Two players' life totals: a player who can't lose life can't be given
// the lower one (CR 701.12c), and the other keeps theirs too.
func TestLifeTotalExchangeIsRefusedWholeWhenAPlayerCantLoseLife(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me, opp := g.Seats[0], g.Seats[1]
	effectstest.AdvanceToMain(t, g)
	me.Life, opp.Life = 5, 30
	xrCantLose(t, g, me.ID)
	id := effectstest.PushCatalogPermanent(g, me.ID, "Soul Conduit", "Artifact", xrSoulConduit, false)
	effectstest.B06AddMana(me, "C", "C", "C", "C", "C", "C")
	if err := g.ActivateCatalogAbility(me.ID, id, 0, game.ActivateAbilityParams{Targets: []game.TargetRef{
		{Kind: game.TargetPlayer, ID: me.ID}, {Kind: game.TargetPlayer, ID: opp.ID}}}); err != nil {
		t.Fatal(err)
	}
	effectstest.PassPriorityAroundTable(t, g)
	if me.Life != 5 || opp.Life != 30 {
		t.Errorf("life totals %d and %d, want 5 and 30: no part of the exchange happens", me.Life, opp.Life)
	}
}
