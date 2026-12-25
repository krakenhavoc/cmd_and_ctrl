package aiseat_test

import (
	"context"
	"strings"
	"testing"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat/heuristic"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/legal"
)

// gift_of_the_viper_bot_test.go — #8250, whole-engine: the real catalog
// Gift of the Viper, the real enumerator, the real heuristic, on the
// issue's two fights. The attack and the block are given; every other
// window of the bot's is the policy's.

const botGiftOfTheViperOracle = "7b1a59db-0ffc-490b-a881-c8192f3747db"

// oneFight declares the given attack and block, has the other seat pass,
// and asks pol for the bot's priority windows.
type oneFight struct {
	me                uuid.UUID
	attacker, blocker uuid.UUID
	pol               aiseat.Policy
	cast              []string
}

func (*oneFight) Name() string { return "one-fight" }

func (p *oneFight) Decide(ctx context.Context, in aiseat.Input) (aiseat.Decision, error) {
	for i, m := range in.Moves {
		params := string(m.Params)
		attack := m.Kind == legal.KindAttack && strings.Contains(params, p.attacker.String())
		block := m.Kind == legal.KindBlock && strings.Contains(params, p.blocker.String())
		if attack || block {
			return aiseat.Decision{Index: i}, nil
		}
	}
	safe := aiseat.PassIndex(in.Moves)
	if safe < 0 {
		return aiseat.Decision{Index: aiseat.SafeIndex(in.Moves)}, nil
	}
	if in.Seat != p.me {
		return aiseat.Decision{Index: safe}, nil
	}
	d, err := p.pol.Decide(ctx, in)
	if err != nil || d.Index < 0 {
		return aiseat.Decision{Index: safe}, err
	}
	if m := in.Moves[d.Index]; m.Kind == legal.KindCast {
		p.cast = append(p.cast, in.View.Turn.Step+": "+m.Label)
	}
	return d, nil
}

type fighter struct {
	name         string
	power, tough int
	color        string
	keywords     []string
}

// playFight plays one combat with Gift of the Viper in the bot's hand and
// one Forest, and returns what the bot cast and which creatures lived.
func playFight(t *testing.T, seed uint64, pol aiseat.Policy, attacker, blocker fighter, botAttacks bool) (cast []string, attackerLives, blockerLives bool) {
	t.Helper()
	g := newSettledTable(t, seed)
	advanceToStep(t, g, game.StepPrecombatMain)
	active, other := g.Seats[g.Turn.ActiveSeat], g.Seats[(g.Turn.ActiveSeat+1)%len(g.Seats)]
	me := other
	if botAttacks {
		me = active
	}
	push := func(f fighter, owner *game.Player) uuid.UUID {
		c := game.Card{InstanceID: uuid.New(), Name: f.name, TypeLine: "Creature — Beast", ManaCost: "{4}{" + f.color + "}",
			Colors: []string{f.color}, Keywords: f.keywords, Power: f.power, Toughness: f.tough, Owner: owner.ID, Controller: owner.ID}
		c.AddKnowersAll(seatIDs(g))
		g.Battlefield.PushTop(c)
		return c.InstanceID
	}
	p := &oneFight{me: me.ID, pol: pol}
	g.WithWriteLock(func() {
		me.Hand.Cards, active.Hand.Cards, other.Hand.Cards = nil, nil, nil
		p.attacker, p.blocker = push(attacker, active), push(blocker, other)
		forest := game.Card{InstanceID: uuid.New(), Name: "Forest", TypeLine: "Basic Land — Forest", Owner: me.ID, Controller: me.ID}
		forest.AddKnowersAll(seatIDs(g))
		g.Battlefield.PushTop(forest)
		me.Hand.PushTop(game.Card{InstanceID: uuid.New(), Name: "Gift of the Viper", OracleID: botGiftOfTheViperOracle,
			TypeLine: "Instant", ManaCost: "{G}", Colors: []string{"G"}, Owner: me.ID, Controller: me.ID,
			KnownBy: map[uuid.UUID]bool{me.ID: true}})
	})
	g.BumpLayerVersionForTest()
	driveOneCombat(t, g, p)
	return p.cast, ogreOnBattlefield(g, p.attacker), ogreOnBattlefield(g, p.blocker)
}

func noLastingPumpPrice() aiseat.Policy {
	cfg := heuristic.DefaultConfig()
	cfg.PriceLastingPumps = false
	return heuristic.NewWithConfig(cfg)
}

// Seed 11900203: Goreclaw 7/6 is blocked by Aurelia 6/6 with protection
// from red and from blue. With Gift of the Viper it lives and she dies.
func TestHeuristicSavesGoreclawWithGiftOfTheViper(t *testing.T) {
	goreclaw := fighter{"Goreclaw", 7, 6, "G", nil}
	aurelia := fighter{"Aurelia", 6, 6, "W", []string{"protection from red", "protection from blue"}}
	cast, mine, theirs := playFight(t, 8250, heuristic.New(), goreclaw, aurelia, true)
	if len(cast) != 1 || !strings.HasPrefix(cast[0], "declare_blockers: ") || !mine || theirs {
		t.Errorf("cast %q, Goreclaw lives %v, Aurelia lives %v; want one cast after blocks that saves Goreclaw and kills Aurelia", cast, mine, theirs)
	}
	if cast, mine, _ := playFight(t, 8250, noLastingPumpPrice(), goreclaw, aurelia, true); len(cast) != 0 || mine {
		t.Errorf("with PriceLastingPumps off: cast %q, Goreclaw lives %v; want the old loss", cast, mine)
	}
}

// Seed 11900403: the bot's Lurking Green Dragon 4/4 blocks a 5/5 lifelink
// Vampire. Deathtouch makes it a trade.
func TestHeuristicTradesItsBlockerWithGiftOfTheViper(t *testing.T) {
	vampire := fighter{"Vampire", 5, 5, "B", []string{"lifelink"}}
	dragon := fighter{"Lurking Green Dragon", 4, 4, "G", nil}
	cast, theirs, _ := playFight(t, 8251, heuristic.New(), vampire, dragon, false)
	if len(cast) != 1 || !strings.HasPrefix(cast[0], "declare_blockers: ") || theirs {
		t.Errorf("cast %q, the Vampire lives %v; want one cast after blocks that kills it", cast, theirs)
	}
	if cast, theirs, _ := playFight(t, 8251, noLastingPumpPrice(), vampire, dragon, false); len(cast) != 0 || !theirs {
		t.Errorf("with PriceLastingPumps off: cast %q, the Vampire lives %v; want the old loss", cast, theirs)
	}
}

// Protection from green stops the damage, and the deathtouch with it
// (CR 702.16e): the card stays in hand.
func TestHeuristicHoldsGiftOfTheViperAgainstProtection(t *testing.T) {
	angel := fighter{"Angel", 6, 6, "W", []string{"protection from green"}}
	if cast, _, _ := playFight(t, 8252, heuristic.New(), angel, fighter{"Beast", 4, 4, "G", nil}, false); len(cast) != 0 {
		t.Errorf("the bot cast %q in a fight it cannot win", cast)
	}
}
