package teststo

import (
	"math/rand/v2"
	"strings"
	"testing"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects/effectstest"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// trigger_order_combat_8683_test.go — #8683 (the trig97 audit of attack
// and block triggers). Battle cry beside another battle cry, exalted or
// melee, and two pumps of blocked attackers, asked for an order that
// changes nothing. Where tokens enter attacking the prompt stays.

func t8683Game(t *testing.T) (*game.Game, *game.Player, *game.Player) {
	t.Helper()
	g := effectstest.NewCatalogGame(t)
	for _, p := range g.Seats {
		p.TriggerOrder = game.TriggerOrderWhenItMatters
		effectstest.AuraSeedLibrary(p, 10)
	}
	me := g.Seats[g.Turn.ActiveSeat]
	return g, me, g.Seats[(g.Turn.ActiveSeat+1)%len(g.Seats)]
}

// t8683Push puts each named catalog card onto the battlefield under p,
// ready to attack, as a 1/1 (PushCatalogPermanent's body).
func t8683Push(g *game.Game, p *game.Player, names ...string) []uuid.UUID {
	var out []uuid.UUID
	for _, n := range names {
		oracle := effectstest.SocB7GrizzlyBearsOracle
		if n != "Grizzly Bears" {
			oracle = effectstest.OracleByName(n)
		}
		out = append(out, effectstest.PushCatalogPermanent(g, p.ID, n, "Creature", oracle, false))
	}
	return out
}

func t8683WantPower(t *testing.T, g *game.Game, id uuid.UUID, want int) {
	t.Helper()
	if got := effectstest.CurrentPower(t, g, id); got != want {
		t.Errorf("%s has power %d, want %d", effectstest.CardByID(g, id).Name, got, want)
	}
}

// Two battle cries with a third attacker: each pumps the other and the
// third, which gets both.
func TestTwoBattleCriesWithAThirdAttackerDoNotAsk(t *testing.T) {
	g, me, opp := t8683Game(t)
	ids := t8683Push(g, me, "Accorder Paladin", "Signal Pest", "Grizzly Bears")
	effectstest.DeclareAttack(t, g, opp.ID, ids...)
	if ch := t8616Settle(t, g); ch != nil {
		t.Fatalf("two battle cries asked: %q", ch.TriggerOrderWhy)
	}
	t8683WantPower(t, g, ids[0], 2)
	t8683WantPower(t, g, ids[1], 2)
	t8683WantPower(t, g, ids[2], 3)
}

// Battle cry beside melee: the melee creature gets +1/+0 and +1/+1 for
// the one opponent attacked, in either order.
func TestBattleCryBesideMeleeDoesNotAsk(t *testing.T) {
	for _, melee := range []string{"Ferocious Colonist", "Deputized Protester"} {
		t.Run(melee, func(t *testing.T) {
			g, me, opp := t8683Game(t)
			ids := t8683Push(g, me, "Accorder Paladin", melee)
			effectstest.DeclareAttack(t, g, opp.ID, ids...)
			if ch := t8616Settle(t, g); ch != nil {
				t.Fatalf("battle cry beside melee asked: %q", ch.TriggerOrderWhy)
			}
			t8683WantPower(t, g, ids[1], 3)
		})
	}
}

// Battle cry on a lone attacker beside exalted: battle cry pumps no one.
func TestBattleCryBesideExaltedDoesNotAsk(t *testing.T) {
	g, me, opp := t8683Game(t)
	ids := t8683Push(g, me, "Signal Pest", "Sigiled Behemoth")
	effectstest.DeclareAttack(t, g, opp.ID, ids[0])
	if ch := t8616Settle(t, g); ch != nil {
		t.Fatalf("battle cry beside exalted asked: %q", ch.TriggerOrderWhy)
	}
	t8683WantPower(t, g, ids[0], 2)
}

// Tokens that enter attacking are pumped only if they enter first, so
// battle cry beside them still asks.
func TestBattleCryStillAsksBesideTokensEnteringAttacking(t *testing.T) {
	for _, maker := range []string{"Hero of Bladehold", "Adeline, Resplendent Cathar"} {
		t.Run(maker, func(t *testing.T) {
			g, me, opp := t8683Game(t)
			ids := t8683Push(g, me, "Accorder Paladin", maker)
			effectstest.DeclareAttack(t, g, opp.ID, ids...)
			asked := false
			for _, c := range g.PendingChoices {
				asked = asked || c.Kind == game.PendingChoiceTriggerOrder
			}
			if !asked {
				t.Fatal("battle cry beside tokens entering attacking did not ask")
			}
		})
	}
}

// t8683Blocked attacks with mine and has seat 1's Grizzly Bears block:
// two on the first attacker, one on each other.
func t8683Blocked(t *testing.T, mine ...string) (*game.Game, []uuid.UUID) {
	t.Helper()
	g, me, opp := t8683Game(t)
	ids := t8683Push(g, me, mine...)
	bears := t8683Push(g, opp, "Grizzly Bears", "Grizzly Bears", "Grizzly Bears")
	effectstest.DeclareAttack(t, g, opp.ID, ids...)
	if ch := t8616Settle(t, g); ch != nil {
		t.Fatalf("the attack asked: %q", ch.TriggerOrderWhy)
	}
	effectstest.AdvanceTo(t, g, game.StepDeclareBlockers)
	blocks := map[uuid.UUID]uuid.UUID{bears[0]: ids[0], bears[1]: ids[0], bears[2]: ids[1]}
	for b, a := range blocks {
		if err := g.DeclareBlocker(b, a); err != nil {
			t.Fatalf("DeclareBlocker: %v", err)
		}
	}
	effectstest.FinishBlockDeclarations(t, g)
	return g, ids
}

// A blocker names the attacker it blocks, which is no record of
// anything the pump changes.
func TestBlockedAttackersPumpsDoNotAsk(t *testing.T) {
	parallelUnlessRace(t)
	for _, tc := range []struct {
		pair  [2]string
		power [2]int
	}{
		{[2]string{"Kitsune Blademaster", "Numai Outcast"}, [2]int{2, 3}},
		{[2]string{"Kitsune Blademaster", "Viashino Weaponsmith"}, [2]int{2, 3}},
		{[2]string{"Numai Outcast", "Tin Street Cadet"}, [2]int{3, 1}},
	} {
		t.Run(tc.pair[0]+"+"+tc.pair[1], func(t *testing.T) {
			g, ids := t8683Blocked(t, tc.pair[0], tc.pair[1])
			if ch := t8616Settle(t, g); ch != nil {
				t.Fatalf("the block asked: %q", ch.TriggerOrderWhy)
			}
			t8683WantPower(t, g, ids[0], tc.power[0])
			t8683WantPower(t, g, ids[1], tc.power[1])
		})
	}
}

// t8683TwoHeadedGiant is NewCatalogGame at a Two-Headed Giant table:
// seats 0 and 1 against 2 and 3.
func t8683TwoHeadedGiant(t *testing.T) *game.Game {
	t.Helper()
	g := game.NewGame()
	for i := 0; i < 4; i++ {
		deck := make([]game.Card, 20)
		for j := range deck {
			deck[j] = game.NewCard("basic-filler", uuid.Nil)
		}
		if _, err := g.AddPlayer(string(rune('A'+i)), deck); err != nil {
			t.Fatalf("AddPlayer: %v", err)
		}
	}
	on := true
	if err := g.UpdateSettings(uuid.Nil, game.SettingsPatch{TwoHeadedGiant: &on}); err != nil {
		t.Fatalf("UpdateSettings: %v", err)
	}
	if err := g.Start(rand.New(rand.NewPCG(11, 22))); err != nil {
		t.Fatalf("Start: %v", err)
	}
	for _, p := range g.Seats {
		if err := g.KeepHand(p.ID); err != nil {
			t.Fatalf("KeepHand: %v", err)
		}
		p.TriggerOrder = game.TriggerOrderWhenItMatters
		effectstest.AuraSeedLibrary(p, 10)
	}
	return g
}

// t8683TeamAttack has the active seat attack with mine and its teammate
// with mates (CR 805.10b), each at the first seat of the other team, and
// returns the game once both have passed.
func t8683TeamAttack(t *testing.T, mine, mates []string) *game.Game {
	t.Helper()
	g := t8683TwoHeadedGiant(t)
	me := g.Seats[g.Turn.ActiveSeat]
	var mate, opp *game.Player
	for _, p := range g.Seats {
		switch {
		case p.ID != me.ID && p.Team == me.Team:
			mate = p
		case p.Team != me.Team && opp == nil:
			opp = p
		}
	}
	if mate == nil || opp == nil {
		t.Fatal("no team table")
	}
	ours, theirs := t8683Push(g, me, mine...), t8683Push(g, mate, mates...)
	effectstest.AdvanceTo(t, g, game.StepDeclareAttackers)
	for _, id := range ours {
		if err := g.DeclareAttacker(id, opp.ID); err != nil {
			t.Fatalf("DeclareAttacker: %v", err)
		}
	}
	if err := g.PassPriority(); err != nil {
		t.Fatal(err)
	}
	for _, id := range theirs {
		if err := g.DeclareAttacker(id, opp.ID); err != nil {
			t.Fatalf("the teammate's DeclareAttacker: %v", err)
		}
	}
	if err := g.PassPriority(); err != nil {
		t.Fatal(err)
	}
	return g
}

func t8683PowerOfEach(t *testing.T, g *game.Game, name string, want int) {
	t.Helper()
	n := 0
	for _, c := range g.Battlefield.Cards {
		if c.Name == name {
			n++
			t8683WantPower(t, g, c.InstanceID, want)
		}
	}
	if n == 0 {
		t.Errorf("no %s on the battlefield", name)
	}
}

// At a team table the active seat's two battle cries both pump its
// teammate's attacker, and the team's batch (CR 805.7) asks nothing.
func TestTwoHeadedGiantTwoBattleCriesDoNotAsk(t *testing.T) {
	g := t8683TeamAttack(t, []string{"Accorder Paladin", "Signal Pest"}, []string{"Grizzly Bears"})
	if ch := t8616Settle(t, g); ch != nil {
		t.Fatalf("the team attack asked: %q", ch.TriggerOrderWhy)
	}
	t8683PowerOfEach(t, g, "Grizzly Bears", 3)
}

// The teammate's Adeline makes tokens that enter attacking. In the team's
// batch beside battle cry that order matters, so it asks, and the
// suggestion makes the tokens first so battle cry pumps them.
func TestTwoHeadedGiantBattleCryBesideTeammatesAdelineAsksTokensFirst(t *testing.T) {
	g := t8683TeamAttack(t, []string{"Accorder Paladin"}, []string{"Adeline, Resplendent Cathar"})
	var ch *game.PendingChoice
	for _, c := range g.PendingChoices {
		if c.Kind == game.PendingChoiceTriggerOrder {
			ch = c
		}
	}
	if ch == nil {
		t.Fatal("battle cry beside the teammate's Adeline did not ask")
	}
	order := protocol.SuggestedTriggerOrder(g, ch.ID)
	if len(order) != 2 {
		t.Fatalf("suggested %d items, want 2", len(order))
	}
	for _, it := range g.PendingTriggers {
		if it.ID == order[0] && !strings.HasPrefix(it.Label, "Adeline") {
			t.Fatalf("the suggestion resolves %q first, want Adeline's tokens", it.Label)
		}
	}
	if err := g.ResolveTriggerOrder(ch.ID, ch.Chooser, order); err != nil {
		t.Fatal(err)
	}
	if ch := t8616Settle(t, g); ch != nil {
		t.Fatalf("asked again: %q", ch.TriggerOrderWhy)
	}
	t8683PowerOfEach(t, g, "Human", 2)
}
