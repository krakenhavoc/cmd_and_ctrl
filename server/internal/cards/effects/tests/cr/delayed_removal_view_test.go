package testscr

import (
	"slices"
	"testing"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects/effectstest"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// delayed_removal_view_test.go — #7865: delayed_triggers[].removes.

// removesOf is the view's removals, how by card.
func removesOf(g *game.Game) map[string]string {
	out := map[string]string{}
	for _, dt := range protocol.ViewOfGame(g).DelayedTriggers {
		if dt.Removes == nil {
			continue
		}
		for _, id := range dt.Removes.Cards {
			out[id] = dt.Removes.How
		}
	}
	return out
}

// Kiki-Jiki's token end to end: the view says the token is sacrificed, says
// so again after a restore (the fact is the body's key, so the file needs
// no field for it), and says nothing once the token is gone.
func TestKikiJikisTokenIsMarkedAsSacrificed(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me := g.Seats[0]
	effectstest.AdvanceToMain(t, g)
	kiki := effectstest.PushCatalogPermanent(g, me.ID, "Kiki-Jiki, Mirror Breaker", "Legendary Creature — Goblin Shaman", "a34b7416-cfe3-4a1e-a8c1-a3056b747519", true)
	visionary := effectstest.B12Push(g, me.ID, "Elvish Visionary", "Creature — Elf Shaman", "c6a3a882-a127-4590-93d7-679ef4313efe", 1, 1)
	effectstest.PassPriorityAroundTable(t, g)
	if err := effectstest.HobB4Activate(t, g, me.ID, kiki, 0, "", effectstest.CardRefs(visionary)); err != nil {
		t.Fatal(err)
	}
	effectstest.PassPriorityAroundTable(t, g)
	ids := slices.DeleteFunc(effectstest.BattlefieldIDsNamed(g, "Elvish Visionary"), func(id uuid.UUID) bool { return id == visionary })
	if len(ids) != 1 {
		t.Fatalf("%d tokens", len(ids))
	}
	token := ids[0].String()
	if got := removesOf(g); len(got) != 1 || got[token] != "sacrifice" {
		t.Errorf("removes %v, want the token sacrificed", got)
	}
	if got := removesOf(effectstest.RestoreThroughJSON(t, g)); len(got) != 1 || got[token] != "sacrifice" {
		t.Errorf("after a restore removes %v, want the token sacrificed", got)
	}
	effectstest.AdvanceTo(t, g, game.StepEnd)
	effectstest.PassPriorityAroundTable(t, g)
	if got := removesOf(g); len(got) != 0 {
		t.Errorf("removes %v after the end step", got)
	}
}

func TestWhichDelayedTriggersRemove(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me, opp := g.Seats[0], g.Seats[1]
	effectstest.AdvanceToMain(t, g)
	bear := effectstest.B12Push(g, me.ID, "Grizzly Bears", "Creature — Bear", "", 2, 2)
	theirs := effectstest.B12Push(g, opp.ID, "Watchwolf", "Creature — Wolf", "", 3, 3)
	c, _ := effectstest.BattlefieldCard(g, bear)
	now := game.ObjectRef{ID: bear, Epoch: c.ObjectEpoch}
	before := game.ObjectRef{ID: bear, Epoch: c.ObjectEpoch - 1}
	cards := []uuid.UUID{bear}
	for name, tc := range map[string]struct {
		dt   game.DelayedTrigger
		want string
	}{
		"exile it":             {game.DelayedTrigger{At: game.StepEnd, Cards: cards, Body: effects.ExileListedCardsBody}, "exile"},
		"sacrifice it":         {game.DelayedTrigger{At: game.StepEnd, Cards: cards, Body: effects.SacrificeListedCardsBody}, "sacrifice"},
		"return it to hand":    {game.DelayedTrigger{At: game.StepEnd, Cards: cards, Params: game.EffectParams{Object: now}, Body: effects.ZaraReturnToHandBody}, "hand"},
		"Sneak Attack":         {game.DelayedTrigger{At: game.StepEnd, Params: game.EffectParams{Object: now}, Body: effects.StdB66MeekAttackSacrifice}, "sacrifice"},
		"a new object":         {game.DelayedTrigger{At: game.StepEnd, Params: game.EffectParams{Object: before}, Body: effects.StdB66MeekAttackSacrifice}, ""},
		"a blink's return":     {game.DelayedTrigger{At: game.StepEnd, Cards: cards, Body: effects.ReturnExiledToOwnersBody}, ""},
		"on the next turn":     {game.DelayedTrigger{At: game.StepEnd, Cards: cards, AfterThisTurn: true, Body: effects.ExileListedCardsBody}, ""},
		"on an event":          {game.DelayedTrigger{On: []game.EventKind{game.EventLTB}, Cards: cards, Body: effects.ExileListedCardsBody}, ""},
		"not its controller's": {game.DelayedTrigger{At: game.StepEnd, Cards: []uuid.UUID{theirs}, Body: effects.SacrificeListedCardsBody}, ""},
	} {
		g.DelayedTriggers = nil
		tc.dt.Controller, tc.dt.SourceCardID, tc.dt.Label = me.ID, bear, name
		if g.ScheduleDelayedTriggerForEffect(tc.dt) == uuid.Nil {
			t.Fatalf("%s: not scheduled", name)
		}
		got := removesOf(g)
		if tc.want == "" && len(got) != 0 || tc.want != "" && got[bear.String()] != tc.want {
			t.Errorf("%s: removes %v, want %q", name, got, tc.want)
		}
	}
}
