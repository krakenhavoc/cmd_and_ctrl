package protocol

import (
	"encoding/json"
	"strings"
	"testing"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// face_up_view_test.go — #8172 (owner decision of 2026-12-25): the
// controller's own view of its face-down permanent carries the card
// underneath (CR 708.5); an opponent's, a spectator's, the admin's and a
// replay read by anyone else never do.

// manifestLoud manifests a 7/7 flying, lifelink Griselbrand for seat 0
// and returns its instance ID.
func manifestLoud(t *testing.T, g *game.Game) uuid.UUID {
	t.Helper()
	me := g.Seats[0]
	loud := game.NewCard("Griselbrand", me.ID)
	loud.TypeLine = "Legendary Creature — Demon"
	loud.OracleID = "oracle-grissy"
	loud.ScryfallID = "scryfall-grissy"
	loud.ManaCost = "{4}{B}{B}"
	loud.Colors = []string{"B"}
	loud.Power, loud.Toughness = 7, 7
	loud.Keywords = []string{"flying", "lifelink"}
	id := loud.InstanceID
	g.WithWriteLock(func() {
		me.Library.PushTop(loud)
		if _, err := g.ManifestForEffect(me.ID); err != nil {
			t.Fatalf("manifest: %v", err)
		}
	})
	return id
}

func faceUpViewCard(t *testing.T, v GameView, id uuid.UUID) CardView {
	t.Helper()
	for _, c := range v.Battlefield.Cards {
		if c.InstanceID == id.String() {
			return c
		}
	}
	t.Fatalf("card %s missing from the battlefield view", id)
	return CardView{}
}

// assertNoFaceUp fails if v names the card underneath anywhere on the
// wire, not just in face_up.
func assertNoFaceUp(t *testing.T, label string, v GameView, id uuid.UUID) {
	t.Helper()
	if c := faceUpViewCard(t, v, id); c.FaceUp != nil {
		t.Errorf("%s: face_up = %+v, want none", label, *c.FaceUp)
	}
	raw, err := json.Marshal(v)
	if err != nil {
		t.Fatalf("%s: marshal: %v", label, err)
	}
	for _, leak := range []string{`"face_up"`, "Griselbrand", "Demon"} {
		if strings.Contains(string(raw), leak) {
			t.Errorf("%s: the wire carries %s", label, leak)
		}
	}
}

func TestFaceUpShipsToTheControllerAlone(t *testing.T) {
	g := buildActiveGame(t)
	me, opp := g.Seats[0], g.Seats[1]
	id := manifestLoud(t, g)

	mine := faceUpViewCard(t, ViewOfGameFor(g, me.ID.String()), id)
	if mine.FaceUp == nil {
		t.Fatal("controller: no face_up on its own face-down permanent (CR 708.5)")
	}
	up := *mine.FaceUp
	if up.Name != "Griselbrand" || up.TypeLine != "Legendary Creature — Demon" || up.Power != 7 || up.Toughness != 7 {
		t.Errorf("controller: face_up = %+v, want Griselbrand, Legendary Creature — Demon, 7/7", up)
	}
	if strings.Join(up.Colors, ",") != "B" || !strings.Contains(strings.Join(up.Abilities, ","), "flying") || !strings.Contains(strings.Join(up.Abilities, ","), "lifelink") {
		t.Errorf("controller: face_up colors %v abilities %v, want B and flying, lifelink", up.Colors, up.Abilities)
	}
	// The object is still the public 2/2, for the controller too.
	if mine.Name != "" || mine.TypeLine != "Creature" || mine.Power != 2 || mine.Toughness != 2 || len(mine.Abilities) != 0 {
		t.Errorf("controller: the object became the card: %q %q %d/%d %v", mine.Name, mine.TypeLine, mine.Power, mine.Toughness, mine.Abilities)
	}

	assertNoFaceUp(t, "opponent", ViewOfGameFor(g, opp.ID.String()), id)
	assertNoFaceUp(t, "spectator", ViewOfGameFor(g, SpectatorViewerID), id)
	if c := faceUpViewCard(t, ViewOfGameFor(g, ""), id); c.FaceUp != nil {
		t.Error("admin: face_up on the omniscient view, which is no seat's own")
	}
	// The unfiltered view is what a replay file stores: the unexported
	// field never reaches its JSON.
	raw, err := json.Marshal(ViewOfGame(g))
	if err != nil {
		t.Fatal(err)
	}
	if strings.Contains(string(raw), `"face_up"`) {
		t.Error("the unfiltered view (a replay file) carries face_up")
	}
}

func TestFaceUpNeverReachesAReplayReadByOthers(t *testing.T) {
	g := buildActiveGame(t)
	opp := g.Seats[1]
	id := manifestLoud(t, g)
	full := ViewOfGame(g)
	for _, tc := range []struct{ label, viewer string }{
		{"replay read by the opponent", opp.ID.String()},
		{"replay read by a spectator", SpectatorViewerID},
		{"replay read with no seat", ""},
	} {
		assertNoFaceUp(t, tc.label, replayFrameFor(t, full, tc.viewer), id)
	}
}

func TestFaceUpGoesWithTheTurnFaceUp(t *testing.T) {
	g := buildActiveGame(t)
	me := g.Seats[0]
	id := manifestLoud(t, g)
	g.WithWriteLock(func() {
		for i := range g.Battlefield.Cards {
			if g.Battlefield.Cards[i].InstanceID == id {
				g.Battlefield.Cards[i].ClearFaceDown()
			}
		}
	})
	if c := faceUpViewCard(t, ViewOfGameFor(g, me.ID.String()), id); c.FaceUp != nil {
		t.Errorf("a face-up permanent carries face_up %+v", *c.FaceUp)
	}
}

// TestFaceUpFollowsControlNotLooks is the filter's table for the
// viewers the engine test above does not build: a look grant (#5251)
// lets a seat look at the face without making the permanent its own,
// and a player controlling the controller (CR 723.4, ADR 0166) sees
// what that player sees.
func TestFaceUpFollowsControlNotLooks(t *testing.T) {
	ownerID, lookerID, mindID := uuid.NewString(), uuid.NewString(), uuid.NewString()
	up := &FaceUpView{Name: "Hellkite Tyrant", TypeLine: "Creature — Dragon", Power: 6, Toughness: 5}
	card := CardView{
		InstanceID:   uuid.NewString(),
		Owner:        ownerID,
		Controller:   ownerID,
		FaceDown:     true,
		FaceDownKind: "cloaked",
		TypeLine:     "Creature",
		Power:        2,
		Toughness:    2,
		knowers:      map[string]bool{ownerID: true},
		lookers:      map[string]bool{lookerID: true},
		faceUp:       up,
	}
	base := GameView{
		Seats:       []PlayerView{{ID: ownerID}, {ID: lookerID}, {ID: mindID}},
		Battlefield: ZoneView{Kind: "battlefield", Cards: []CardView{card}, Count: 1},
	}
	for _, tc := range []struct {
		name     string
		viewer   string
		controls bool
		want     bool
	}{
		{"controller", ownerID, false, true},
		{"look-grant holder", lookerID, false, false},
		{"player controlling the controller", mindID, true, true},
		{"seat with no claim", mindID, false, false},
		{"spectator", SpectatorViewerID, false, false},
		{"admin", "", false, false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			v := base
			if tc.controls {
				v.PlayerControls = []PlayerControlView{{Controller: mindID, Controlled: ownerID, Until: string(game.ControlUntilTurn)}}
			}
			got := FilterViewFor(v, tc.viewer).Battlefield.Cards[0]
			if (got.FaceUp != nil) != tc.want {
				t.Errorf("face_up = %v, want present=%v", got.FaceUp, tc.want)
			}
			if got.faceUp != nil {
				t.Error("the unexported faceUp left the filter")
			}
		})
	}
	// The input is never trusted: an exported face_up without the
	// filter's own copy is dropped, even for the controller.
	forged := base
	forged.Battlefield.Cards = []CardView{card}
	forged.Battlefield.Cards[0].faceUp = nil
	forged.Battlefield.Cards[0].FaceUp = up
	if got := FilterViewFor(forged, ownerID).Battlefield.Cards[0]; got.FaceUp != nil {
		t.Error("face_up carried in from the input survived the filter")
	}
}

// #8989: face_up says when its toughness is the importer's stand-in for
// a `*`, so a reader can tell a Tarmogoyf from a real 0/0, which dies as
// it turns up (CR 704.5f).
func TestFaceUpCarriesAVariableToughness(t *testing.T) {
	for _, tc := range []struct {
		name     string
		variable bool
	}{{"Tarmogoyf", true}, {"Walking Ballista", false}} {
		g := buildActiveGame(t)
		me := g.Seats[0]
		c := game.NewCard(tc.name, me.ID)
		c.TypeLine = "Creature"
		c.ScryfallID = "scryfall-" + tc.name
		c.VariableToughness = tc.variable
		id := c.InstanceID
		g.WithWriteLock(func() {
			me.Library.PushTop(c)
			if _, err := g.ManifestForEffect(me.ID); err != nil {
				t.Fatalf("manifest: %v", err)
			}
		})
		up := faceUpViewCard(t, ViewOfGameFor(g, me.ID.String()), id).FaceUp
		if up == nil || up.Toughness != 0 || up.VariableToughness != tc.variable {
			t.Errorf("%s: face_up = %+v, want toughness 0 with variable_toughness %v", tc.name, up, tc.variable)
		}
	}
}
