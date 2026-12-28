package testsg

import (
	"testing"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects/effectstest"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

const governTheGuildlessOracle = "a9a0605d-295a-47e6-9f49-3c82a7ef1e7b"

func TestGovernTheGuildlessStealsAMonocoloredCreatureOnly(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me, opp := g.Seats[0], g.Seats[1]
	effectstest.AdvanceToMain(t, g)
	mono := effectstest.B31Push(g, opp.ID, "Mono", "Creature — Bear", "", "{1}{G}", 2, 2, "G")
	gold := effectstest.B31Push(g, opp.ID, "Gold", "Creature — Bear", "", "{G}{W}", 2, 2, "G", "W")
	colorless := effectstest.B31Push(g, opp.ID, "Colorless", "Artifact Creature — Golem", "", "{3}", 2, 2)
	effectstest.FloatForTest(g, me, "CCCCCU")
	id := effectstest.HandCardOf(g, me, "Govern the Guildless", "Sorcery", "{5}{U}", governTheGuildlessOracle)
	for _, bad := range []uuid.UUID{gold, colorless} {
		if err := g.CastSpell(me.ID, id, game.CastSpellParams{Strict: true, Targets: []game.TargetRef{{Kind: game.TargetCard, ID: bad}}}); err == nil {
			t.Fatalf("a creature that is not monocolored (%s) was a legal target", bad)
		}
	}
	if err := g.CastSpell(me.ID, id, game.CastSpellParams{Strict: true, Targets: []game.TargetRef{{Kind: game.TargetCard, ID: mono}}}); err != nil {
		t.Fatalf("cast: %v", err)
	}
	effectstest.PassPriorityAroundTable(t, g)
	if got := effectstest.ControllerOf(t, g, mono); got != me.ID {
		t.Errorf("controller %v, want me", got)
	}
}

func TestGovernTheGuildlessForecastRecolorsInYourUpkeepOnce(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me := g.Seats[g.Turn.ActiveSeat]
	opp := g.Seats[(g.Turn.ActiveSeat+1)%len(g.Seats)]
	card := effectstest.HandCardForTest(me, "Govern the Guildless", "Sorcery", governTheGuildlessOracle)
	bear := effectstest.B31Push(g, opp.ID, "Bear", "Creature — Bear", "", "{1}{G}", 2, 2, "G")
	effectstest.AdvanceToUpkeepOf(t, g, g.Turn.ActiveSeat)
	effectstest.FillPoolColored(me, "U", 2)
	if err := g.ActivateCatalogAbility(me.ID, card, 0, game.ActivateAbilityParams{Strict: true, Targets: []game.TargetRef{{Kind: game.TargetCard, ID: bear}}}); err != nil {
		t.Fatalf("forecast: %v", err)
	}
	effectstest.PassPriorityAroundTable(t, g)
	effectstest.AnswerColor(t, g, me.ID, "WB")
	effectstest.PassPriorityAroundTable(t, g)
	if got := effectstest.TmtB9Colors(t, g, bear); got != "WB" && got != "BW" {
		t.Errorf("colors %q, want white and black only", got)
	}
	if !me.Hand.Contains(card) {
		t.Error("the revealed card left the hand")
	}
	effectstest.FillPoolColored(me, "U", 2)
	if err := g.ActivateCatalogAbility(me.ID, card, 0, game.ActivateAbilityParams{Strict: true, Targets: []game.TargetRef{{Kind: game.TargetCard, ID: bear}}}); err == nil {
		t.Error("forecast may be activated only once each turn")
	}
	effectstest.RunCleanup(t, g)
	effectstest.DiscardIfOwed(t, g)
	if got := effectstest.TmtB9Colors(t, g, bear); got != "G" {
		t.Errorf("after the turn colors %q, want green again", got)
	}
}

func TestGovernTheGuildlessForecastIsRefusedOutsideYourUpkeep(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me := g.Seats[g.Turn.ActiveSeat]
	opp := g.Seats[(g.Turn.ActiveSeat+1)%len(g.Seats)]
	card := effectstest.HandCardForTest(me, "Govern the Guildless", "Sorcery", governTheGuildlessOracle)
	bear := effectstest.B31Push(g, opp.ID, "Bear", "Creature — Bear", "", "{1}{G}", 2, 2, "G")
	effectstest.AdvanceToMain(t, g)
	effectstest.FillPoolColored(me, "U", 2)
	if err := g.ActivateCatalogAbility(me.ID, card, 0, game.ActivateAbilityParams{Strict: true, Targets: []game.TargetRef{{Kind: game.TargetCard, ID: bear}}}); err == nil {
		t.Error("forecast is for your upkeep only")
	}
}
