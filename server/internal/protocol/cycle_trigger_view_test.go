package protocol

import (
	"encoding/json"
	"strings"
	"testing"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// cycle_trigger_view_test.go is #8753's wire half: a cycling row names the
// card's own cycle trigger and what it could target, to the hand's owner
// alone.

const cycleTriggerFixture = "cycle-trigger-fixture"

func cycleTriggerHandCard(t *testing.T, g *game.Game, owner uuid.UUID, hand *game.Zone, triggers ...game.TriggeredAbility) uuid.UUID {
	t.Helper()
	id := seatCyclingHandCard(g, owner, hand)
	for i := range hand.Cards {
		if hand.Cards[i].InstanceID == id {
			hand.Cards[i].OracleID = cycleTriggerFixture
		}
	}
	prev := game.CatalogLookup
	game.CatalogLookup = func(key string) *game.CardDef {
		if key == cycleTriggerFixture {
			return &game.CardDef{Triggered: triggers}
		}
		if prev == nil {
			return nil
		}
		return prev(key)
	}
	t.Cleanup(func() { game.CatalogLookup = prev })
	return id
}

func cycleTrigger(label string, own bool, spec *game.TargetSpec) game.TriggeredAbility {
	return game.TriggeredAbility{
		Key: label, Watches: []game.EventKind{game.EventCycle}, Zones: []game.ZoneKind{game.ZoneGraveyard}, Targets: spec,
		AppliesTo: func(ev game.Event, src *game.Card, _ game.Characteristic, _ *game.Game) bool {
			return (ev.CardID == src.InstanceID) == own
		},
	}
}

func TestACyclingRowNamesItsCycleTrigger(t *testing.T) {
	g := buildActiveGame(t)
	me, opp := g.Seats[0], g.Seats[1]
	put := func(name, cost string) string {
		id := uuid.New()
		g.Battlefield.PushTop(game.Card{InstanceID: id, Name: name, TypeLine: "Artifact", ManaCost: cost, Owner: opp.ID, Controller: opp.ID})
		return id.String()
	}
	two, three := put("Two", "{2}"), put("Three", "{3}")
	spec := &game.TargetSpec{Label: "up to one target artifact with mana value X", Max: 1, Zones: []game.ZoneKind{game.ZoneBattlefield},
		ManaValueEqualsEventAmount: true, CardOK: func(_ *game.Game, _ uuid.UUID, c game.Card, _ game.ZoneKind) bool { return c.IsArtifact() }}
	const label = "Test Cycler — cycled: destroy up to one target artifact with mana value X"
	// The second watches other cards being cycled: not this card's.
	id := cycleTriggerHandCard(t, g, me.ID, me.Hand, cycleTrigger(label, true, spec), cycleTrigger("another", false, nil))

	full := ViewOfGame(g)
	c := handCardView(t, FilterViewFor(full, me.ID.String()), 0, id)
	ct := c.ZoneAbilities[0].CycleTrigger
	if ct == nil || ct.Targets == nil {
		t.Fatalf("cycle_trigger = %+v, want the card's own trigger with its targets", ct)
	}
	if ct.Label != label || ct.May {
		t.Errorf("cycle_trigger = %+v, want its label and no may", ct)
	}
	if v := ct.Targets; !v.ManaValueEqualsX || v.ManaValues[two] != 2 || v.ManaValues[three] != 3 || v.Max != 1 || v.Min != 0 {
		t.Errorf("targets = %+v, want both artifacts with their mana values under mana_value_equals_x", v)
	}
	if spec.ManaValueEqualsX || !spec.ManaValueEqualsEventAmount {
		t.Error("the catalog's clause was changed")
	}
	other, err := json.Marshal(FilterViewFor(full, opp.ID.String()))
	if err != nil {
		t.Fatal(err)
	}
	if strings.Contains(string(other), "cycle_trigger") {
		t.Error("an opponent's view carries the hand card's cycle trigger")
	}
}

func TestACyclingRowWithNoTriggerThatSaysAnythingNamesNone(t *testing.T) {
	g := buildActiveGame(t)
	me := g.Seats[0]
	for name, rows := range map[string][]game.TriggeredAbility{
		"no trigger":           nil,
		"another card's":       {cycleTrigger("another", false, nil)},
		"no purpose or target": {cycleTrigger("silent", true, nil)},
	} {
		t.Run(name, func(t *testing.T) {
			id := cycleTriggerHandCard(t, g, me.ID, me.Hand, rows...)
			c := handCardView(t, FilterViewFor(ViewOfGame(g), me.ID.String()), 0, id)
			if ct := c.ZoneAbilities[0].CycleTrigger; ct != nil {
				t.Errorf("cycle_trigger = %+v, want none", ct)
			}
		})
	}
}
