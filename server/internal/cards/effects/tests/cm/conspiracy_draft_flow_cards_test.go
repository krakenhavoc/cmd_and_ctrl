package testscm

import (
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects/effectstest"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// The Conspiracy cards whose draft-time text changes how their drafter
// drafts (#6102). That text is internal/draft's; in a game they are the
// bodies below.

const (
	cdCanalDredgerOracle = "bb6bda0d-ddb8-47fa-be07-bbcd73a52830"
	cdArchdemonOracle    = "6ca0078f-d6b5-4643-b801-e7a98706f21c"
)

func TestConspiracyDraftFlowCardsAreFull(t *testing.T) {
	for oracle, name := range map[string]string{
		"ec0d964e-ca2c-4252-8551-cf1916576653": "Cogwork Librarian",
		"8fedb2c2-fb13-4af1-b85e-714832562da7": "Leovold's Operative",
		"19047c4b-0106-455d-ab71-68cabfae7404": "Agent of Acquisitions",
		cdArchdemonOracle:                      "Archdemon of Paliano",
		"19a3c505-b180-47cc-bef3-9e807a8a4a3d": "Lore Seeker",
		cdCanalDredgerOracle:                   "Canal Dredger",
	} {
		spec, ok := effects.Lookup(oracle)
		if !ok {
			t.Errorf("%s is not registered", name)
			continue
		}
		if spec.Name != name || spec.Completeness != effects.CompletenessFull || len(spec.Caveats) != 0 {
			t.Errorf("%s: name %q, completeness %v, caveats %v", name, spec.Name, spec.Completeness, spec.Caveats)
		}
	}
}

func TestArchdemonOfPalianoFlies(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	demon := effectstest.B12Push(g, g.Seats[0].ID, "Archdemon of Paliano", "Creature — Demon", cdArchdemonOracle, 5, 4)
	if !effectstest.HasEffectiveKeyword(t, g, demon, "flying") {
		t.Fatal("the Archdemon has no flying")
	}
}

// Canal Dredger: "{T}: Put target card from your graveyard on the bottom
// of your library." Not a card in another player's graveyard.
func TestCanalDredgerTucksACardFromYourGraveyard(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me, foe := g.Seats[g.Turn.ActiveSeat], g.Seats[(g.Turn.ActiveSeat+1)%len(g.Seats)]
	dredger := effectstest.B12Push(g, me.ID, "Canal Dredger", "Artifact Creature — Construct", cdCanalDredgerOracle, 1, 5)
	mine := effectstest.PushGraveyardCardForTest(me, "Old Card")
	theirs := effectstest.PushGraveyardCardForTest(foe, "Their Card")
	effectstest.AdvanceToMain(t, g)
	if err := effectstest.RavB2Activate(t, g, me.ID, dredger, 0, game.ActivateAbilityParams{
		Targets: []game.TargetRef{{Kind: game.TargetCard, ID: theirs}},
	}); err == nil {
		t.Fatal("the Dredger targeted a card in another player's graveyard")
	}
	effectstest.RavB2MustActivate(t, g, me.ID, dredger, 0, game.ActivateAbilityParams{
		Targets: []game.TargetRef{{Kind: game.TargetCard, ID: mine}},
	})
	if bottom, err := me.Library.Bottom(); err != nil || bottom.InstanceID != mine {
		t.Fatalf("the library's bottom card is %v (%v), want the tucked card", bottom.Name, err)
	}
	if !effectstest.IsTapped(g, dredger) {
		t.Error("the Dredger did not tap")
	}
}
