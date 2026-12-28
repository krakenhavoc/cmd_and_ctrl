package legal_test

import (
	"encoding/json"
	"strings"
	"testing"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/legal"
)

// #9708: a bot with two charged shields on one damage instance spends the
// second on what the first left, so its first answers save the player and
// then the creature, and the engine accepts every answer offered.
func TestABotSpendsASecondShieldOnWhatTheFirstLeft(t *testing.T) {
	g := newTable(t)
	me, opp := g.Seats[0], g.Seats[1]
	src := game.Card{InstanceID: uuid.New(), Name: "Pyromancer", TypeLine: "Creature — Test", Power: 2, Toughness: 2,
		Owner: opp.ID, Controller: opp.ID}
	bear := game.Card{InstanceID: uuid.New(), Name: "Bear", TypeLine: "Creature — Bear", Power: 2, Toughness: 2,
		Owner: me.ID, Controller: me.ID}
	g.Battlefield.PushTop(src)
	g.Battlefield.PushTop(bear)
	life := me.Life
	g.WithWriteLock(func() {
		ref, zone, _ := g.DamageSourceRefLocked(src.InstanceID)
		for range 2 {
			g.PreventDamageFromSourceThisTurnForEffect(game.DamageShield{
				Controller: me.ID, Source: ref, SourceZone: zone, ProtectPlayer: me.ID,
				ProtectTypes: []string{"creature"}, Amount: 2, Label: "Refraction Trap",
			})
		}
		_ = g.DamageInstanceForEffect(func() error {
			if err := g.DealDamageToCreatureForEffect(src.InstanceID, bear.InstanceID, 2); err != nil {
				return err
			}
			return g.DealDamageToPlayerForEffect(src.InstanceID, me.ID, 3)
		})
	})
	asked := 0
	for len(g.PendingChoices) > 0 {
		c := g.PendingChoices[0]
		if c.Kind == game.PendingChoiceReplacementOrder {
			if err := g.ResolveReplacementOrder(c.ID, c.Chooser, c.ReplacementEffectIDs); err != nil {
				t.Fatal(err)
			}
			continue
		}
		asked++
		moves := legal.EnumerateFor(g, me.ID)
		dispatchAll(t, g, me.ID, moves)
		var p struct {
			Distribution map[uuid.UUID]int `json:"distribution"`
		}
		if err := json.Unmarshal(moves[0].Params, &p); err != nil {
			t.Fatal(err)
		}
		if err := g.ResolveDivideShield(c.ID, me.ID, p.Distribution); err != nil {
			t.Fatal(err)
		}
	}
	if asked != 2 {
		t.Errorf("asked %d times, want twice", asked)
	}
	marked := -1 // the Bear is gone
	for _, c := range g.Battlefield.Cards {
		if c.InstanceID == bear.InstanceID {
			marked = c.DamageMarked
		}
	}
	if me.Life != life || marked != 1 {
		t.Errorf("life %d (want %d), Bear damage %d (want 1): 5 dealt, 4 prevented", me.Life, life, marked)
	}
}

// #9707: a source in no zone the card index reads is named with its
// controller in the label a bot reads.
func TestChooseSourceLabelsNameAnEmblem(t *testing.T) {
	g := newTable(t)
	me, opp := g.Seats[0], g.Seats[1]
	emblem := game.Card{InstanceID: uuid.New(), Name: "Chandra emblem", Owner: opp.ID, Controller: opp.ID}
	opp.Emblems.PushTop(emblem)
	g.WithWriteLock(func() {
		g.PendingChoices = append(g.PendingChoices, &game.PendingChoice{
			ID: uuid.New(), Kind: game.PendingChoiceChooseSource, Chooser: me.ID, FromPlayer: me.ID,
			ChooseCards: []uuid.UUID{emblem.InstanceID}, ChooseMin: 1, ChooseMax: 1,
		})
	})
	moves := legal.EnumerateFor(g, me.ID)
	if len(moves) != 1 || !strings.HasSuffix(moves[0].Label, "Chandra emblem (Seat1's)") {
		t.Errorf("labels %q, want the emblem named with its controller", labels(moves))
	}
}
