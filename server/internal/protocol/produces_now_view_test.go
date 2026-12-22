package protocol

import (
	"encoding/json"
	"strings"
	"testing"

	"github.com/google/uuid"

	_ "github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects/cards" // the Tron lands, Gaea's Cradle
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// produces_now_view_test.go is #7249: a mana row whose output is
// computed (the Tron lands) publishes what it would add now, on the
// battlefield and, for a row that reads only the board, on a library
// search's option.

const (
	urzasTowerOracle      = "32fbb638-ab14-4e8b-a07a-d4c44e3496f2"
	urzasMineOracle       = "33e85a8a-86df-4cdc-a9cc-8cbabe92c3c0"
	urzasPowerPlantOracle = "e11966cd-2ee3-4df4-b099-abf42dcdf0db"
	gaeasCradleOracle     = "7c427c3d-ecd8-45ef-bebd-8f10f4a311db"
)

func TestProducesNowSaysWhatATronPieceAdds(t *testing.T) {
	g := buildActiveGame(t)
	me := g.Seats[0]
	newCard := func(name, typeLine, oracle string) game.Card {
		c := game.NewCard(name, me.ID)
		c.TypeLine, c.OracleID, c.Controller = typeLine, oracle, me.ID
		return c
	}
	var mine, plant, towerInLibrary, cradleInLibrary game.Card
	g.WithWriteLock(func() {
		mine = newCard("Urza's Mine", "Land — Urza's Mine", urzasMineOracle)
		g.Battlefield.PushTop(mine)
		towerInLibrary = newCard("Urza's Tower", "Land — Urza's Tower", urzasTowerOracle)
		towerInLibrary.AddKnower(me.ID)
		me.Library.PushTop(towerInLibrary)
		cradleInLibrary = newCard("Gaea's Cradle", "Legendary Land", gaeasCradleOracle)
		cradleInLibrary.AddKnower(me.ID)
		me.Library.PushTop(cradleInLibrary)
	})
	row := func(t *testing.T, id uuid.UUID) ManaAbilityView {
		t.Helper()
		c := conditionCardView(t, g, id)
		if len(c.ManaAbilities) != 1 {
			t.Fatalf("mana abilities = %+v, want one", c.ManaAbilities)
		}
		return c.ManaAbilities[0]
	}
	if got := row(t, mine.InstanceID); got.Produced != "" || got.ProducesNow != "{C}" {
		t.Errorf("a lone Mine: produced %q, produces_now %q; want none and {C}", got.Produced, got.ProducesNow)
	}

	// The search for the third piece: the Tower would add {C}{C}{C}.
	g.WithWriteLock(func() {
		plant = newCard("Urza's Power Plant", "Land — Urza's Power-Plant", urzasPowerPlantOracle)
		g.Battlefield.PushTop(plant)
	})
	if got := row(t, mine.InstanceID); got.ProducesNow != "{C}" {
		t.Errorf("Mine beside a Power-Plant, no Tower: produces_now %q, want {C}", got.ProducesNow)
	}
	g.QueueChoiceForEffect(game.PendingChoice{
		Kind:        game.PendingChoiceSearchLibrary,
		Chooser:     me.ID,
		Count:       1,
		Reason:      "search for a land",
		SearchCards: []uuid.UUID{towerInLibrary.InstanceID, cradleInLibrary.InstanceID},
		SearchMax:   1,
	})
	options := choiceFor(t, ViewOfGameFor(g, me.ID.String()), string(game.PendingChoiceSearchLibrary)).Options
	var tower, cradle *CardView
	for i := range options {
		switch options[i].InstanceID {
		case towerInLibrary.InstanceID.String():
			tower = &options[i]
		case cradleInLibrary.InstanceID.String():
			cradle = &options[i]
		}
	}
	if tower == nil || cradle == nil || len(tower.ManaAbilities) != 1 || len(cradle.ManaAbilities) != 1 {
		t.Fatalf("search options = %+v", options)
	}
	if got := tower.ManaAbilities[0].ProducesNow; got != "{C}{C}{C}" {
		t.Errorf("the searched Tower beside a Mine and a Power-Plant: produces_now %q, want {C}{C}{C}", got)
	}
	// Gaea's Cradle reads the board too, but its catalog row does not
	// declare it, so nothing is guessed off the battlefield.
	if got := cradle.ManaAbilities[0].ProducesNow; got != "" {
		t.Errorf("the searched Cradle: produces_now %q, want none", got)
	}
	raw, err := json.Marshal(tower.ManaAbilities[0])
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(string(raw), `"produces_now":"{C}{C}{C}"`) {
		t.Errorf("wire row %s does not carry produces_now", raw)
	}

	// A fixed output says it in produced and carries no produces_now.
	var forest game.Card
	g.WithWriteLock(func() {
		forest = newCard("Forest", "Basic Land — Forest", "")
		g.Battlefield.PushTop(forest)
	})
	if got := row(t, forest.InstanceID); got.Produced != "{G}" || got.ProducesNow != "" {
		t.Errorf("Forest: produced %q, produces_now %q; want {G} and none", got.Produced, got.ProducesNow)
	}
}
