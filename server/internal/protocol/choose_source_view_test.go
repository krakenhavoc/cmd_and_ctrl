package protocol

import (
	"testing"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// #9707: a choose_source option that is in no zone of the view, an emblem
// or a token that has ceased to exist, reaches every seat with its name,
// and so does the banner of the shield made from it. A face-down hidden
// agenda is not shown.
func TestChooseSourceShowsSourcesInNoZone(t *testing.T) {
	g := newTwoSeatGame(t)
	me, opp := g.Seats[0], g.Seats[1]
	emblem := game.Card{InstanceID: uuid.New(), Name: "Chandra emblem", Owner: opp.ID, Controller: opp.ID}
	opp.Emblems.PushTop(emblem)
	agenda := game.Card{InstanceID: uuid.New(), Name: "Double Stroke", TypeLine: "Conspiracy", FaceDown: true, Owner: opp.ID, Controller: opp.ID}
	opp.Emblems.PushTop(agenda)
	devil := game.NewCard("Devil", opp.ID)
	devil.TypeLine = "Token Creature — Devil"
	devil.Power, devil.Toughness = 1, 1
	g.Battlefield.PushTop(devil)
	g.WithWriteLock(func() {
		if err := g.DestroyPermanentForEffect(devil.InstanceID); err != nil {
			t.Fatal(err)
		}
	})
	g.RunStateChecksForTest()
	g.WithWriteLock(func() {
		g.PendingChoices = append(g.PendingChoices, &game.PendingChoice{
			ID: uuid.New(), Kind: game.PendingChoiceChooseSource, Chooser: me.ID, FromPlayer: me.ID,
			ChooseCards: []uuid.UUID{emblem.InstanceID, devil.InstanceID, agenda.InstanceID}, ChooseMin: 1, ChooseMax: 1,
		})
		ref, zone, _ := g.DamageSourceRefLocked(emblem.InstanceID)
		g.PreventDamageFromSourceThisTurnForEffect(game.DamageShield{
			Controller: me.ID, Source: ref, SourceZone: zone, ProtectPlayer: me.ID, Amount: 2, Label: "Refraction Trap",
		})
	})
	v := ViewOfGame(g)
	for _, p := range g.Seats {
		seen := FilterViewFor(v, p.ID.String())
		if len(seen.PendingChoices) != 1 {
			t.Fatalf("%s sees %d choices", p.Name, len(seen.PendingChoices))
		}
		var names []string
		for _, o := range seen.PendingChoices[0].Options {
			names = append(names, o.Name)
			if o.Controller != opp.ID.String() {
				t.Errorf("%s: %s has controller %q", p.Name, o.Name, o.Controller)
			}
		}
		if len(names) != 2 || names[0] != "Chandra emblem" || names[1] != "Devil" {
			t.Errorf("%s is shown %q, want the emblem and the Devil", p.Name, names)
		}
	}
	if len(v.DamageShields) != 1 || v.DamageShields[0] != "Refraction Trap (Chandra emblem) — 2 left" {
		t.Errorf("damage_shields = %v", v.DamageShields)
	}
}
