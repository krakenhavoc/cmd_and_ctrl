package aiseat_test

import (
	"testing"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat/heuristic"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects/effectstest"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// angelic_aberration_bot_test.go is #9900's Config.PriceEachSacrificePayoff
// on the real card: Angelic Aberration's enters trigger, its "any number"
// prompt, the enumerator and the heuristic. In data146's round the bot
// answered it with nothing in 3 of 3 picks.

var aberrationEntrant = sacrificeEntrant{"Angelic Aberration", "Creature — Eldrazi Angel", "60d0c941-39f6-4144-abef-02b0a84d602e"}

func noEachSacrificePayoff() aiseat.Policy {
	c := heuristic.DefaultConfig()
	c.PriceEachSacrificePayoff = false
	return heuristic.NewWithConfig(c)
}

func angelsOf(g *game.Game, who uuid.UUID) int {
	n := 0
	for _, c := range g.BattlefieldCardsForEffect() {
		if c.Controller == who && c.Name == "Eldrazi Angel" {
			n++
		}
	}
	return n
}

func TestAngelicAberrationOnTheRealBoard(t *testing.T) {
	var me uuid.UUID
	set := func(g *game.Game, m, opp uuid.UUID) {
		me = m
		effectstest.B32Token(g, m, "Eldrazi Spawn", 0, 1)
		effectstest.B32Token(g, m, "Eldrazi Scion", 1, 1)
		effectstest.B12Creature(g, m, "Ogre", "Creature — Ogre", 3, 3)
		effectstest.B12Creature(g, opp, "Bear", "Creature — Bear", 2, 2)
	}
	g := answerTheEntrant(t, aberrationEntrant, heuristic.New(), set)
	if n := angelsOf(g, me); n != 2 || onBoard(g, "Eldrazi Spawn") || onBoard(g, "Eldrazi Scion") || !onBoard(g, "Ogre") {
		t.Errorf("%d Angels, Spawn %v, Scion %v, Ogre %v; want both tokens traded for 2 Angels",
			n, onBoard(g, "Eldrazi Spawn"), onBoard(g, "Eldrazi Scion"), onBoard(g, "Ogre"))
	}
	g = answerTheEntrant(t, aberrationEntrant, noEachSacrificePayoff(), set)
	if n := angelsOf(g, me); n != 0 {
		t.Errorf("with PriceEachSacrificePayoff off: %d Angels; the test no longer shows the difference", n)
	}
}
