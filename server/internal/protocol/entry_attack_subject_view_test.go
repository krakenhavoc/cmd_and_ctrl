package protocol

import (
	"encoding/json"
	"strings"
	"testing"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// entry_attack_subject_view_test.go is #7552: "what does it attack?" carries
// the attacker as `subject`. It is often still in a library or a hand, so
// only its chooser, who has seen it, is sent it.
func TestAHiddenAttackerIsShownToItsChooserAlone(t *testing.T) {
	for _, kind := range []game.PendingChoiceKind{game.PendingChoiceOptionPick, game.PendingChoiceEntryAttackTarget} {
		for _, tc := range []struct {
			name   string
			known  bool
			public bool
		}{{"looked at in the library", true, false}, {"unseen in the library", false, false}, {"in the graveyard", true, true}} {
			t.Run(string(kind)+", "+tc.name, func(t *testing.T) {
				g := buildActiveGame(t)
				me, opp := g.Seats[0], g.Seats[1]
				c := game.Card{InstanceID: uuid.New(), Name: "Craterhoof Behemoth", TypeLine: "Creature — Beast",
					Power: 5, Toughness: 5, Owner: me.ID, Controller: me.ID}
				g.WithWriteLock(func() {
					if tc.public {
						me.Graveyard.PushTop(c)
					} else {
						if tc.known {
							c.AddKnower(me.ID)
						}
						me.Library.PushTop(c)
					}
					g.PendingChoices = append(g.PendingChoices, &game.PendingChoice{
						ID: uuid.New(), Kind: kind, Chooser: me.ID, FromPlayer: me.ID, Count: 1,
						Reason: "Test — what does it attack?", ControlPurpose: game.ControlForAttack, OptionSubject: c.InstanceID,
						PickOptions: []game.ChoiceOption{{Label: "Attack " + opp.Name, Player: opp.ID}},
					})
				})
				full := ViewOfGame(g)
				for _, viewer := range []string{me.ID.String(), opp.ID.String(), SpectatorViewerID, ""} {
					p := onlyPrompt(t, FilterViewFor(full, viewer))
					want := tc.public || (tc.known && viewer == me.ID.String())
					if got := p.Subject != nil; got != want {
						t.Errorf("viewer %q: subject shown = %t, want %t", viewer, got, want)
					}
					if want && (p.Subject.Name != c.Name || !p.Subject.KnownByYou && viewer == me.ID.String() && !tc.public) {
						t.Errorf("viewer %q: subject = %+v", viewer, p.Subject)
					}
					raw, err := json.Marshal(p)
					if err != nil {
						t.Fatal(err)
					}
					if !want && strings.Contains(string(raw), c.InstanceID.String()) {
						t.Errorf("viewer %q: the prompt carries the hidden card's id: %s", viewer, raw)
					}
				}
			})
		}
	}
}
