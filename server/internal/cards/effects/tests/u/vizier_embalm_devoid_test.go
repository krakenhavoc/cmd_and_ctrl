package testsu

import (
	"testing"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects/effectstest"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// CR 707.9d: the embalmed Vizier's copy is given a colour (white), so the copied
// creature's characteristic-defining devoid is not copied.

const copyA8Vizier = "55bceb83-bbba-477f-98ce-6e0a80b91080"

func copyA8Embalm(t *testing.T, devoid bool) (*game.Game, uuid.UUID) {
	t.Helper()
	g := effectstest.NewCatalogGame(t)
	me := g.Seats[g.Turn.ActiveSeat]
	effectstest.AdvanceToMain(t, g)
	card := game.Card{
		InstanceID: uuid.New(), Name: "Copied Drone", TypeLine: "Creature — Eldrazi Drone", OracleID: "oracle-copy-a8-drone",
		ManaCost: "{1}{G}", Colors: []string{"G"}, Power: 2, Toughness: 2, Owner: me.ID, Controller: me.ID,
	}
	if devoid {
		card.Keywords = []string{game.KeywordDevoid}
	}
	drone := effectstest.PushBattlefieldCardWithTimestamp(g, card)
	gy := effectstest.PushCatalogGraveyardCard(me, "Vizier of Many Faces", "Creature — Shapeshifter Cleric", copyA8Vizier, 0, 0)
	if err := g.AddManaForEffect(me.ID, uuid.Nil, "{C}{C}{C}{U}{U}"); err != nil {
		t.Fatal(err)
	}
	if err := g.ActivateCatalogAbility(me.ID, gy, 0, game.ActivateAbilityParams{Strict: true}); err != nil {
		t.Fatalf("embalm: %v", err)
	}
	effectstest.ResolveWithCopyChoice(t, g, drone)
	toks := effectstest.S47Tokens(g, "Copied Drone")
	if len(toks) != 1 {
		t.Fatalf("%d Drone tokens, want 1", len(toks))
	}
	return g, toks[0].InstanceID
}

func TestCopyA8AnEmbalmedVizierIsWhite(t *testing.T) {
	for _, tc := range []struct {
		name   string
		devoid bool
	}{{"control: a green creature", false}, {"a devoid creature", true}} {
		t.Run(tc.name, func(t *testing.T) {
			g, id := copyA8Embalm(t, tc.devoid)
			if got := effectstest.EffectiveColors(t, g, id); len(got) != 1 || got[0] != "W" {
				t.Errorf("the token's colours are %v, want white", got)
			}
		})
	}
}
