package aiseat_test

import (
	"context"
	"strings"
	"testing"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat/heuristic"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/ws"
)

var openPlayerPick = game.RegisterOptionPickThen("test-7553/open-player-pick", func(*game.Game, game.OptionPicked) error { return nil })

// #7553: a bot's move is narrated to every client with its label, and the
// label of an answered option pick is the answer. Stalking Leonin's choice
// is secret, so it is not narrated; an open choice of a player still is.
func TestASecretChoiceIsNotNarrated(t *testing.T) {
	for _, secret := range []bool{true, false} {
		name := "open"
		if secret {
			name = "secret"
		}
		t.Run(name, func(t *testing.T) {
			g := newSettledTable(t, 7553)
			bot, opp := g.Seats[0].ID, g.Seats[1].ID
			leonin := seedBattlefield(g, g.Seats[0], game.Card{Name: "Stalking Leonin", TypeLine: "Creature — Cat Archer", Power: 3, Toughness: 3})
			const question = "Stalking Leonin — secretly choose an opponent"
			g.WithWriteLock(func() {
				if secret {
					g.QueueSecretPlayerChoiceForEffect(bot, leonin, question, []uuid.UUID{opp}, game.ControlForDefense)
					return
				}
				g.QueueChoosePlayerForEffect(game.ChoosePlayerPrompt{Chooser: bot, Among: []uuid.UUID{opp}, Source: leonin,
					Question: question, Purpose: game.ControlForHarm, ThenKey: openPlayerPick})
			})
			ctx, cancel := context.WithCancel(context.Background())
			defer cancel()
			bc := &chatBroadcaster{}
			r := startBot(t, ctx, ws.NewRoom(g, testLogger(), ""), bot, heuristic.New(), aiseat.Config{Narrate: true}, bc, testLogger())
			waitFor(t, "the bot to answer", func() bool { return r.Stats().Applied > 0 })
			cancel()
			<-r.Done()
			if by := func() uuid.UUID { _, by := g.SecretChosenPlayerOf(leonin); return by }(); secret && by != bot {
				t.Fatal("the bot did not make the secret choice")
			}
			told := false
			for _, l := range bc.lines(protocol.ChatKindBotReasoning) {
				told = told || strings.Contains(l.Text, question)
			}
			if told == secret {
				t.Errorf("the answer was narrated: %t, want %t", told, !secret)
			}
		})
	}
}
