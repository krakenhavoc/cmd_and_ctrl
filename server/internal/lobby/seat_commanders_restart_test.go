package lobby

import (
	"slices"
	"testing"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/auth"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// #9751: a seat whose player has left, or whose commander is phased out,
// says the same after a restart as before it: its commanders on the
// printings seated, in the deck's order, its colours, and the name of a
// deck that has none of its own.
func TestASeatsLineIsTheSameAfterARestart(t *testing.T) {
	for name, tc := range map[string]struct {
		seats    int
		settings func(*game.TableSettings)
	}{
		"free for all": {4, func(*game.TableSettings) {}},
		"emperor":      {6, func(s *game.TableSettings) { s.Emperor = true }},
		"two-headed":   {4, func(s *game.TableSettings) { s.TwoHeadedGiant = true }},
	} {
		t.Run(name, func(t *testing.T) {
			idx, _, second := seatCommanderIndex(t)
			dir := t.TempDir()
			l, _ := newDurableLobby(t, dir)
			l.SetCardIndex(idx)
			meta, _ := l.Create("FNM")
			room := l.games[meta.ID].room
			g := room.Game
			g.WithWriteLock(func() { tc.settings(&g.Settings) })
			var ids []uuid.UUID
			for i := range tc.seats {
				_, id, err := l.Join(meta.ID, meta.InviteToken, string(rune('A'+i)))
				if err != nil {
					t.Fatal(err)
				}
				ids = append(ids, id)
				if i%2 == 0 {
					_, err = l.SetDeck(meta.ID, id, seatCmdDeckName, seatDeckOf(second, "Test Commander"))
				} else {
					_, err = l.SetUnnamedDeck(meta.ID, id, "Tymna the Weaver / Kraum, Ludevic's Opus",
						seatDeckOf(uuid.Nil, "Tymna the Weaver", "Kraum, Ludevic's Opus"))
				}
				if err != nil {
					t.Fatal(err)
				}
			}
			if _, err := l.Start(meta.ID); err != nil {
				t.Fatal(err)
			}
			// The second seat's first commander is phased out and the first
			// seat leaves, except where that would end the game.
			phased := g.PlayerByID(ids[1]).Command.Cards[0].InstanceID
			if _, _, err := room.ApplyExternal(func() error {
				if err := g.MoveCardByID(game.ZoneRef{Kind: game.ZoneCommand, Owner: ids[1]}, game.ZoneRef{Kind: game.ZoneBattlefield}, phased); err != nil {
					return err
				}
				var err error
				g.WithWriteLock(func() { err = g.PhaseOutForEffect(uuid.Nil, phased) })
				if err != nil || name == "two-headed" {
					return err
				}
				return g.Concede(ids[0])
			}); err != nil {
				t.Fatal(err)
			}
			if g.PhasedOut.Size() != 1 || g.CurrentState() != game.StateActive {
				t.Fatalf("%d phased out, state %s", g.PhasedOut.Size(), g.CurrentState())
			}
			room.FlushRestorePoint()

			viewers := map[string]auth.Principal{
				"a seat":       {GameID: meta.ID, Role: auth.RolePlayer, PlayerID: ids[2]},
				"its own seat": {GameID: meta.ID, Role: auth.RolePlayer, PlayerID: ids[0]},
				"a spectator":  {GameID: meta.ID, Role: auth.RoleSpectator},
				"an outsider":  {UserID: uuid.New()},
			}
			before := mustGet(t, l, meta.ID)
			l2, _ := newDurableLobby(t, dir)
			l2.SetCardIndex(idx)
			if n := l2.RestoreFromDisk(quietLogger()); n != 1 {
				t.Fatalf("restored %d games, want 1", n)
			}
			after := mustGet(t, l2, meta.ID)
			for who, p := range viewers {
				was, is := redactMetaFor(p, false, meta.ID, before), redactMetaFor(p, false, meta.ID, after)
				for i := range was.Players {
					a, b := was.Players[i], is.Players[i]
					if a.DeckName != b.DeckName || !slices.Equal(a.ColorIdentity, b.ColorIdentity) ||
						!slices.EqualFunc(a.CommanderCards, b.CommanderCards, func(x, y myDeckCommander) bool {
							return x.Name == y.Name && x.ScryfallID == y.ScryfallID
						}) {
						t.Errorf("%s sees seat %d as %q %v %+v, before %q %v %+v", who, i,
							b.DeckName, b.ColorIdentity, b.CommanderCards, a.DeckName, a.ColorIdentity, a.CommanderCards)
					}
					if shown := len(a.CommanderCards) > 0; shown != (who != "an outsider") {
						t.Errorf("%s sees seat %d's commanders: %v", who, i, shown)
					}
				}
			}
		})
	}
}
