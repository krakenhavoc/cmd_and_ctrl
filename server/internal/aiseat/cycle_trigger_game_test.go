package aiseat_test

import (
	"context"
	"testing"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat/heuristic"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// cycle_trigger_game_test.go is #8753 through the production runner: the
// server names the hand card's cycle trigger on its cycling row, the
// policy cycles for it, and the prompts that follow are answered as the
// cycling was priced.

const (
	oracleWebstrikeBot       = "48a1d55e-0b71-4724-ab2a-6d2c87e86b5b"
	oracleWarMammothBot      = "05e910aa-cf84-468c-8a48-256588cbbf08"
	oracleDecreeOfJusticeBot = "67a98359-6f02-4556-ad47-c01b643686d6"
	oracleDeemWorthyBot      = "008c92bc-3022-4d34-aa04-584576ff8f8e"
	oracleSavageryBot        = "96a6a8d4-6077-470f-984e-b576a24557a2"
	oracleThunderBot         = "b0e1d26e-2fa1-4826-bfe9-01b0bd2c138b"
)

type cycleTurnResult struct {
	bot, opp *game.Player
	board    map[string]*game.Card // by name; the last of a name
	tokens   int                   // the bot's tokens
	cycled   bool
	untapped int // the bot's untapped lands
}

// cycleTurn plays the bot's precombat main phase with card its whole hand,
// `lands` lands of type land, and the two boards given.
func cycleTurn(t *testing.T, on bool, card game.Card, land string, lands int, mine, theirs []game.Card) cycleTurnResult {
	t.Helper()
	room := newRoom(t, 2, 8753)
	g := room.Game
	for _, p := range g.Seats {
		if err := g.KeepHand(p.ID); err != nil {
			t.Fatalf("KeepHand: %v", err)
		}
	}
	advanceToStep(t, g, game.StepPrecombatMain)
	bot := g.Seats[g.Turn.ActiveSeat]
	opp := g.Seats[(g.Turn.ActiveSeat+1)%len(g.Seats)]
	var id uuid.UUID
	g.WithWriteLock(func() {
		for _, p := range g.Seats {
			p.Hand.Cards, p.Command.Cards = nil, nil
		}
		for i := 0; i < lands; i++ {
			seedBattlefield(g, bot, game.Card{Name: land, TypeLine: "Basic Land — " + land})
		}
		for _, c := range mine {
			seedBattlefield(g, bot, c)
		}
		for _, c := range theirs {
			seedBattlefield(g, opp, c)
		}
		id = seedHand(g, bot, card)
	})
	g.BumpLayerVersionForTest()

	cfg := heuristic.DefaultConfig()
	cfg.PriceCycledPayoffs = on
	ctx := context.Background()
	me := aiseat.NewStepped(room, bot.ID, heuristic.NewWithConfig(cfg), aiseat.Config{MaxActionsPerWake: 1}, testLogger())
	them := aiseat.NewStepped(room, opp.ID, passPolicy{}, aiseat.Config{MaxActionsPerWake: 1}, testLogger())
	for i := 0; i < 80 && g.Turn.Step == game.StepPrecombatMain; i++ {
		me.Step(ctx)
		if g.Turn.Step == game.StepPrecombatMain {
			them.Step(ctx)
		}
	}
	if n := me.Stats().Rejected; n != 0 {
		t.Errorf("the engine refused %d of the bot's moves", n)
	}
	r := cycleTurnResult{bot: bot, opp: opp, board: map[string]*game.Card{}, cycled: bot.Graveyard.Contains(id)}
	for i := range g.Battlefield.Cards {
		c := &g.Battlefield.Cards[i]
		r.board[c.Name] = c
		if c.Controller == bot.ID && c.IsToken() {
			r.tokens++
		}
		if c.Name == land && c.Controller == bot.ID && !c.Tapped {
			r.untapped++
		}
	}
	return r
}

func golem(name string) game.Card {
	return game.Card{Name: name, TypeLine: "Artifact Creature — Golem", ManaCost: "{3}", Power: 5, Toughness: 5}
}

func webstrikeElite() game.Card {
	return game.Card{Name: "Webstrike Elite", TypeLine: "Creature — Insect Archer", ManaCost: "{G}{G}", OracleID: oracleWebstrikeBot, Power: 3, Toughness: 3}
}

// Seven Forests: the enumerator's own X is 5, the artifact is worth 3.
func TestTheBotCyclesWebstrikeEliteForTheArtifactsManaValue(t *testing.T) {
	theirs := []game.Card{golem("Great Engine")}
	r := cycleTurn(t, true, webstrikeElite(), "Forest", 7, nil, theirs)
	if !r.cycled || r.board["Great Engine"] != nil {
		t.Errorf("cycled %v, engine still there %v: want it cycled for the engine", r.cycled, r.board["Great Engine"] != nil)
	}
	if r.untapped != 2 {
		t.Errorf("%d Forests untapped, want 2: X is 3", r.untapped)
	}
	if off := cycleTurn(t, false, webstrikeElite(), "Forest", 7, nil, theirs); off.board["Great Engine"] == nil {
		t.Error("with the switch off the engine is destroyed too: the test shows no difference")
	}
	if none := cycleTurn(t, true, webstrikeElite(), "Forest", 7, nil, nil); none.cycled {
		t.Error("with nothing to destroy it cycled the 3/3 rather than cast it")
	}
}

// "Up to X target artifacts": one for each of theirs, none of its own.
func TestTheBotCyclesRampagingWarMammothForTheirArtifactsAlone(t *testing.T) {
	mammoth := game.Card{Name: "Rampaging War Mammoth", TypeLine: "Creature — Elephant", ManaCost: "{5}{R}{R}", OracleID: oracleWarMammothBot, Power: 9, Toughness: 7}
	r := cycleTurn(t, true, mammoth, "Mountain", 6, []game.Card{stealArtifact("Own Rock", "{4}")},
		[]game.Card{golem("First Engine"), golem("Second Engine")})
	if !r.cycled || r.board["First Engine"] != nil || r.board["Second Engine"] != nil {
		t.Errorf("cycled %v, left %v and %v: want both engines destroyed", r.cycled, r.board["First Engine"] != nil, r.board["Second Engine"] != nil)
	}
	if r.board["Own Rock"] == nil {
		t.Error("it destroyed its own artifact")
	}
	if r.untapped != 1 {
		t.Errorf("%d Mountains untapped, want 1: X is 2", r.untapped)
	}
}

// The trigger's {X} is asked as it resolves, and the bot pays what the
// cycling was priced at: all the mana left.
func TestTheBotPaysDecreeOfJusticesTriggerInFull(t *testing.T) {
	decree := game.Card{Name: "Decree of Justice", TypeLine: "Sorcery", ManaCost: "{X}{X}{2}{W}{W}", OracleID: oracleDecreeOfJusticeBot}
	r := cycleTurn(t, true, decree, "Plains", 5, nil, nil)
	if !r.cycled || r.tokens != 2 || r.untapped != 0 {
		t.Errorf("cycled %v with %d Soldiers and %d Plains untapped, want 2 Soldiers and none", r.cycled, r.tokens, r.untapped)
	}
}

func deemWorthyCard() game.Card {
	return game.Card{Name: "Deem Worthy", TypeLine: "Instant", ManaCost: "{4}{R}", OracleID: oracleDeemWorthyBot}
}

func TestTheBotCyclesDeemWorthyAtTheCreatureItKills(t *testing.T) {
	// Four lands: the cycling, and not the spell.
	r := cycleTurn(t, true, deemWorthyCard(), "Mountain", 4, []game.Card{stealBear("Own Bear", "{1}{G}", 2)},
		[]game.Card{stealBear("Wall Bear", "{4}{G}", 5), stealBear("Small Bear", "{1}{G}", 2)})
	if !r.cycled || r.board["Small Bear"] != nil || r.board["Own Bear"] == nil {
		t.Errorf("cycled %v, their small bear alive %v, its own alive %v", r.cycled, r.board["Small Bear"] != nil, r.board["Own Bear"] != nil)
	}
}

// The target is chosen as the trigger goes on the stack and the "you may"
// is asked as it resolves (CR 603.3d, CR 603.5): with only its own creature
// to target, the bot says no.
func TestTheBotDeclinesACycleTriggerAimedAtItsOwnCreature(t *testing.T) {
	r := cycleTurn(t, true, deemWorthyCard(), "Mountain", 4, []game.Card{stealBear("Own Bear", "{1}{G}", 2)}, nil)
	if r.board["Own Bear"] == nil {
		t.Errorf("cycled %v and killed its own creature", r.cycled)
	}
	t.Logf("cycled: %v", r.cycled)
}

func TestTheBotPutsDecreeOfSavagerysCountersOnItsOwnCreature(t *testing.T) {
	decree := game.Card{Name: "Decree of Savagery", TypeLine: "Instant", ManaCost: "{7}{G}{G}", OracleID: oracleSavageryBot}
	r := cycleTurn(t, true, decree, "Forest", 6, []game.Card{stealBear("Own Bear", "{1}{G}", 2)}, []game.Card{stealBear("Big Bear", "{4}{G}", 5)})
	if own := r.board["Own Bear"]; !r.cycled || own == nil || own.Counters[game.CounterPlusOne] != 4 {
		t.Errorf("cycled %v, its own bear %+v: want four +1/+1 counters on it", r.cycled, own)
	}
	r = cycleTurn(t, true, decree, "Forest", 6, nil, []game.Card{stealBear("Big Bear", "{4}{G}", 5)})
	if theirs := r.board["Big Bear"]; theirs == nil || theirs.Counters[game.CounterPlusOne] != 0 {
		t.Errorf("cycled %v and grew their creature", r.cycled)
	}
}

func TestTheBotAimsResoundingThunderAtTheCreatureItKills(t *testing.T) {
	thunder := game.Card{Name: "Resounding Thunder", TypeLine: "Instant", ManaCost: "{2}{R}", OracleID: oracleThunderBot}
	lands := []game.Card{{Name: "Badlands Test", TypeLine: "Basic Land — Swamp"}, {Name: "Taiga Test", TypeLine: "Basic Land — Forest"}}
	r := cycleTurn(t, true, thunder, "Mountain", 6, lands, []game.Card{stealBear("Big Bear", "{4}{G}{G}", 6)})
	if !r.cycled || r.board["Big Bear"] != nil {
		t.Errorf("cycled %v, their 6/6 alive %v: want it cycled at the 6/6", r.cycled, r.board["Big Bear"] != nil)
	}
}
