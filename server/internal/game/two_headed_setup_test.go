package game

// two_headed_setup_test.go: #9355, setting up a Two-Headed Giant table.

import (
	"encoding/json"
	"errors"
	"math/rand/v2"
	"slices"
	"strings"
	"testing"

	"github.com/google/uuid"
)

func patchOK(t *testing.T, g *Game, p SettingsPatch) {
	t.Helper()
	if err := g.UpdateSettings(uuid.Nil, p); err != nil {
		t.Fatal(err)
	}
}

func startedLives(t *testing.T, g *Game) []int {
	t.Helper()
	if err := g.Start(rand.New(rand.NewPCG(1, 2))); err != nil {
		t.Fatal(err)
	}
	return lives(g)
}

// A two-seat format can't seat two teams of two (CR 810.1), whichever of
// the two is chosen last.
func TestTwoHeadedGiantNeedsAMultiplayerFormat(t *testing.T) {
	on, std := true, FormatStandard
	for name, patches := range map[string][]SettingsPatch{
		"together":     {{Format: &std, TwoHeadedGiant: &on}},
		"format first": {{Format: &std}, {TwoHeadedGiant: &on}},
		"option first": {{TwoHeadedGiant: &on}, {Format: &std}},
	} {
		g := NewGame()
		last := len(patches) - 1
		for _, p := range patches[:last] {
			patchOK(t, g, p)
		}
		before := g.TableSettingsSnapshot()
		if err := g.UpdateSettings(uuid.Nil, patches[last]); !errors.Is(err, ErrTwoHeadedGiantFormat) {
			t.Errorf("%s: %v, want ErrTwoHeadedGiantFormat", name, err)
		}
		if g.TableSettingsSnapshot() != before {
			t.Errorf("%s: a refused patch changed the settings", name)
		}
	}
}

// One team option at a time (CR 800.2), in either order.
func TestTwoHeadedGiantIsRefusedBesideAnotherTeamOption(t *testing.T) {
	on, off := true, false
	two := SettingsPatch{TwoHeadedGiant: &on}
	for name, tc := range map[string]struct {
		patch, clear SettingsPatch
		want         error
	}{
		"emperor": {SettingsPatch{Emperor: &on}, SettingsPatch{Emperor: &off}, ErrEmperorVariant},
		"star":    {SettingsPatch{Star: &on}, SettingsPatch{Star: &off}, ErrStarVariant},
	} {
		for _, order := range [][2]SettingsPatch{{two, tc.patch}, {tc.patch, two}} {
			g := NewGame()
			patchOK(t, g, order[0])
			if err := g.UpdateSettings(uuid.Nil, order[1]); !errors.Is(err, tc.want) {
				t.Errorf("%s: %v, want %v", name, err, tc.want)
			}
		}
		// Changing from one to the other in one patch is not both.
		g := NewGame()
		patchOK(t, g, tc.patch)
		swap := tc.clear
		swap.TwoHeadedGiant = &on
		patchOK(t, g, swap)
	}
}

// A lobby table saved with a pair this build refuses still takes other
// changes, and can be put right one option at a time.
func TestASavedTableWithARefusedPairCanBePutRight(t *testing.T) {
	on, off, undos := true, false, 3
	g := NewGame()
	g.Settings.Format, g.Settings.StartingLife = FormatStandard, 20
	g.Settings.TwoHeadedGiant, g.Settings.Emperor = true, false
	patchOK(t, g, SettingsPatch{UndoLimit: &undos})
	if err := g.UpdateSettings(uuid.Nil, SettingsPatch{Star: &on}); err == nil {
		t.Error("a second team option was turned on")
	}
	patchOK(t, g, SettingsPatch{TwoHeadedGiant: &off})

	h := NewGame()
	h.Settings.TwoHeadedGiant, h.Settings.Emperor = true, true
	patchOK(t, h, SettingsPatch{UndoLimit: &undos})
	patchOK(t, h, SettingsPatch{Emperor: &off})
}

// CR 103.4a, 810.4: thirty unless the host sets a number, and any number
// the host sets, the format's own included.
func TestTwoHeadedGiantStartingLifeIsWhatTheSettingsSay(t *testing.T) {
	on, oath := true, FormatOathbreaker
	two := SettingsPatch{TwoHeadedGiant: &on}
	life := func(n int) SettingsPatch { return SettingsPatch{StartingLife: &n} }
	for name, tc := range map[string]struct {
		patches []SettingsPatch
		want    int
	}{
		"never set":               {[]SettingsPatch{two}, 30},
		"40 chosen":               {[]SettingsPatch{two, life(40)}, 40},
		"40 in the same patch":    {[]SettingsPatch{{TwoHeadedGiant: &on, StartingLife: new(40)}}, 40},
		"41 chosen":               {[]SettingsPatch{two, life(41)}, 41},
		"60 before the option":    {[]SettingsPatch{life(60), two}, 60},
		"40 chosen, then 30":      {[]SettingsPatch{two, life(40), life(30)}, 30},
		"30 named":                {[]SettingsPatch{two, life(30)}, 30},
		"oathbreaker":             {[]SettingsPatch{{Format: &oath}, two}, 30},
		"oathbreaker, 20 chosen":  {[]SettingsPatch{{Format: &oath}, two, life(20)}, 20},
		"40, then a format's own": {[]SettingsPatch{two, life(40), {Format: &oath}}, 30},
	} {
		g := newTwoHeadedGiantLobby(t, 4)
		g.Settings = DefaultTableSettings()
		for _, p := range g.Seats {
			p.Life = g.Settings.StartingLife
		}
		for _, p := range tc.patches {
			patchOK(t, g, p)
		}
		s := g.TableSettingsSnapshot()
		if got := s.EffectiveStartingLife(); got != tc.want {
			t.Errorf("%s: the settings say %d, want %d", name, got, tc.want)
		}
		all := []int{tc.want, tc.want, tc.want, tc.want}
		if got := lives(g); !slices.Equal(got, all) {
			t.Errorf("%s: lobby seats at %v, want %d", name, got, tc.want)
		}
		if got := startedLives(t, g); !slices.Equal(got, all) {
			t.Errorf("%s: the teams start at %v, want %d", name, got, tc.want)
		}
	}
}

// Turning the option off again gives the table back its own number.
func TestTurningTwoHeadedGiantOffRestoresTheFormatsLife(t *testing.T) {
	on, off := true, false
	for _, chosen := range []int{0, 30, 40} {
		g := NewGame()
		patchOK(t, g, SettingsPatch{TwoHeadedGiant: &on})
		if chosen > 0 {
			patchOK(t, g, SettingsPatch{StartingLife: &chosen})
		}
		patchOK(t, g, SettingsPatch{TwoHeadedGiant: &off})
		if got := g.TableSettingsSnapshot(); got != DefaultTableSettings() {
			t.Errorf("chosen %d: settings %+v, want a new table's", chosen, got)
		}
	}
}

// A table saved before a chosen 40 was recorded holds 40 and starts at
// 30, as it always did; so does one already under way.
func TestASavedTwoHeadedGiantTableStillStartsAtThirty(t *testing.T) {
	var s TableSettings
	if err := json.Unmarshal([]byte(`{"startingLife":40,"twoHeadedGiant":true}`), &s); err != nil {
		t.Fatal(err)
	}
	if got := s.EffectiveStartingLife(); got != 30 {
		t.Errorf("a saved table starts at %d, want 30", got)
	}
	s.StartingLife = 60
	if got := s.EffectiveStartingLife(); got != 60 {
		t.Errorf("a saved 60-life table starts at %d, want 60", got)
	}
}

// A chosen 40 survives a restore point, and a free-for-all table's
// settings never carry the new field.
func TestChosenTeamLifeIsSaved(t *testing.T) {
	on, forty := true, 40
	g := NewGame()
	patchOK(t, g, SettingsPatch{StartingLife: &forty})
	raw, err := json.Marshal(g.Settings)
	if err != nil {
		t.Fatal(err)
	}
	if strings.Contains(string(raw), "startingLifeChosen") {
		t.Errorf("a free-for-all table wrote %s", raw)
	}
	patchOK(t, g, SettingsPatch{TwoHeadedGiant: &on})
	patchOK(t, g, SettingsPatch{StartingLife: &forty})
	if raw, err = json.Marshal(g.Settings); err != nil {
		t.Fatal(err)
	}
	var back TableSettings
	if err := json.Unmarshal(raw, &back); err != nil {
		t.Fatal(err)
	}
	if got := back.EffectiveStartingLife(); got != 40 {
		t.Errorf("restored to %d, want the chosen 40", got)
	}
}

// Starting life is fixed at Start against the number the teams were
// dealt: naming that number changes nothing, any other is refused.
func TestTwoHeadedGiantStartingLifeLocksAtTheRealNumber(t *testing.T) {
	g := newTwoHeadedGiantGame(t)
	thirty, forty := 30, 40
	before := g.TableSettingsSnapshot()
	patchOK(t, g, SettingsPatch{StartingLife: &thirty})
	if g.TableSettingsSnapshot() != before {
		t.Error("naming the current number changed the settings")
	}
	if err := g.UpdateSettings(uuid.Nil, SettingsPatch{StartingLife: &forty}); !errors.Is(err, ErrStartingLifeLocked) {
		t.Errorf("40 after Start = %v, want ErrStartingLifeLocked", err)
	}
}

// The log says the number changes with the option, as it does with a
// format.
func TestTurningOnTwoHeadedGiantReportsTheStartingLife(t *testing.T) {
	on := true
	g := NewGame()
	patchOK(t, g, SettingsPatch{TwoHeadedGiant: &on})
	var got []string
	for _, e := range g.Events {
		if e.Kind == EventSettingsChanged {
			got = append(got, e.Label+" "+e.SettingOld+" "+e.SettingNew)
		}
	}
	if want := []string{"two_headed_giant false true", "starting_life 40 30"}; !slices.Equal(got, want) {
		t.Errorf("events %q, want %q", got, want)
	}
}
