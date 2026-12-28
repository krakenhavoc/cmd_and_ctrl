package lobby

import (
	"context"
	"encoding/json"
	"net/http"
	"testing"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/tablesetups"
)

// A plan's "use my last setup" is read when the doors open, so the host
// may have played another format since they scheduled it. The table stays
// the Commander table people reserved, with a seat for each of them; a
// Commander setup's settings still come along.
func TestAScheduledTableSkipsASetupOfAnotherFormat(t *testing.T) {
	for _, tc := range []struct {
		name, settings string
		life, undos    int
	}{
		{"standard", `{"format":"standard","starting_life":20,"best_of":3,"undo_limit":5}`, 40, 1},
		{"oathbreaker", `{"format":"oathbreaker","starting_life":20,"undo_limit":5}`, 40, 1},
		{"commander", `{"format":"commander","starting_life":30,"undo_limit":5}`, 30, 5},
		{"saved before formats", `{"starting_life":30,"undo_limit":5}`, 30, 5},
	} {
		t.Run(tc.name, func(t *testing.T) {
			s := newSchedStack(t, nil)
			setups := tablesetups.NewSQLStore(s.userStack.db)
			s.cfg.TableSetups = setups
			if err := setups.Put(context.Background(), s.ann.id, uuid.New(), tablesetups.Setup{Settings: json.RawMessage(tc.settings)}); err != nil {
				t.Fatal(err)
			}
			plan, gid := s.doorsOpen(t, map[string]any{"setup": "last"})
			g, err := s.lobby.LookupGame(gid)
			if err != nil {
				t.Fatal(err)
			}
			ts := g.TableSettingsSnapshot()
			if ts.EffectiveFormat() != game.FormatCommander || ts.StartingLife != tc.life || ts.UndoLimit != tc.undos {
				t.Errorf("settings at doors-open = %+v, want Commander, %d life, %d undos", ts, tc.life, tc.undos)
			}
			for _, who := range []podPerson{s.ann, s.bea, s.cal} {
				if code, _, raw := s.claim(t, plan.ID, who); code != http.StatusOK {
					t.Errorf("claiming a held seat: %d %s", code, raw)
				}
			}
		})
	}
}
