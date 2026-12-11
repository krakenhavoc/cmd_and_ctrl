package testsp

import (
	"bufio"
	"os"
	"reflect"
	"strings"
	"testing"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects/effectstest"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// polis_every_plane_test.go — S82 GAP12 (#6479): Polis the Planeshifter
// with each catalog plane. Every slot of the plane's definition is on
// Polis's merged definition (its rows and its rule statics, a command-zone
// row functioning on the battlefield), and its chaos ensues effect, done
// in place, runs with every question answered and no effect error.

// polisCatalogPlanes is every plane of coverage/planar_cards.txt the
// catalog implements.
func polisCatalogPlanes(t *testing.T) []effectstest.PlaneFixture {
	t.Helper()
	f, err := os.Open("../../../coverage/planar_cards.txt")
	if err != nil {
		t.Fatalf("open planar_cards.txt: %v", err)
	}
	defer f.Close()
	var out []effectstest.PlaneFixture
	sc := bufio.NewScanner(f)
	for sc.Scan() {
		row := strings.Split(sc.Text(), "\t")
		if len(row) < 3 || strings.HasPrefix(row[0], "#") || !game.IsPlaneTypeLine(row[2]) {
			continue
		}
		if game.CatalogLookup(row[0]) == nil {
			continue
		}
		out = append(out, effectstest.PlaneFixture{Oracle: row[0], Name: row[1], TypeLine: row[2]})
	}
	if len(out) < 200 {
		t.Fatalf("only %d catalog planes", len(out))
	}
	return out
}

// polisSlotsCarried are the definition slots a lent plane carries to
// Polis's merged definition (game.TextBoxPartDef and mergeCatalogParts):
// every slot any catalog plane fills, but its identity and paperwork.
var polisSlotsSkipped = map[string]bool{
	"Purpose": true, "GrantText": true, "MergedComponent": true,
}

func TestPolisCarriesEverySlotOfEveryCatalogPlane(t *testing.T) {
	for _, p := range polisCatalogPlanes(t) {
		plane := game.CatalogLookup(p.Oracle)
		polis := game.CatalogLookup(polisOracle)
		merged := game.CatalogLookupComposite(polisOracle + "|" + game.TextBoxPartKey(p.Oracle))
		if merged == nil {
			t.Fatalf("%s: no merged definition", p.Name)
		}
		pv, mv, ov := reflect.ValueOf(*plane), reflect.ValueOf(*merged), reflect.ValueOf(*polis)
		for i := 0; i < pv.NumField(); i++ {
			name := pv.Type().Field(i).Name
			if polisSlotsSkipped[name] || pv.Field(i).IsZero() {
				continue
			}
			f := pv.Field(i)
			switch f.Kind() {
			case reflect.Slice:
				if got, want := mv.Field(i).Len(), ov.Field(i).Len()+f.Len(); got < want {
					t.Errorf("%s: slot %s has %d rows on Polis, want %d", p.Name, name, got, want)
				}
			default:
				if mv.Field(i).IsZero() {
					t.Errorf("%s: slot %s is not on Polis", p.Name, name)
				}
			}
		}
		for _, a := range merged.Activated {
			if len(a.Zones) == 1 && a.Zones[0] == game.ZoneCommand {
				t.Errorf("%s: activated row %q still functions only from the command zone", p.Name, a.Label)
			}
		}
		for _, a := range merged.ManaAbilities {
			if len(a.Zones) == 1 && a.Zones[0] == game.ZoneCommand {
				t.Errorf("%s: mana row %q still functions only from the command zone", p.Name, a.Label)
			}
		}
	}
}

// polisAnswerAll answers the open prompts of the in-place chaos effect the
// simplest way: the first legal target, "yes", the first modes, heads. It
// stops at a prompt kind it does not answer.
func polisAnswerAll(t *testing.T, g *game.Game) {
	t.Helper()
	for range 32 {
		if len(g.PendingChoices) == 0 {
			return
		}
		c := g.PendingChoices[0]
		var err error
		switch c.Kind {
		case game.PendingChoicePickTarget:
			ref := game.TargetRef{}
			switch {
			case len(c.PickTargetCards) > 0:
				ref = game.TargetRef{Kind: game.TargetCard, ID: c.PickTargetCards[0]}
			case len(c.PickTargetPlayers) > 0:
				ref = game.TargetRef{Kind: game.TargetPlayer, ID: c.PickTargetPlayers[0]}
			}
			err = g.ResolvePickTarget(c.ID, c.Chooser, ref)
		case game.PendingChoiceTriggerPrompt:
			err = g.ResolveTriggerPrompt(c.ID, c.Chooser, true)
		case game.PendingChoiceModePick:
			n := max(c.ModeMin, 1)
			err = g.ResolveModePick(c.ID, c.Chooser, c.ModeOptionIndex[:min(n, len(c.ModeOptionIndex))])
		case game.PendingChoiceCoinCall:
			err = g.ResolveCoinCall(c.ID, c.Chooser, "heads")
		default:
			return
		}
		if err != nil {
			t.Fatalf("answering %s: %v", c.Kind, err)
		}
	}
}

func TestPolisDoesEveryCatalogPlanesChaosEffectInPlace(t *testing.T) {
	for _, p := range polisCatalogPlanes(t) {
		t.Run(p.Name, func(t *testing.T) {
			g, me, polis := polisTable(t, 1, p)
			if got := polisChosen(t, g, polis); got != p.Name {
				t.Fatalf("chosen plane %q, want %q", got, p.Name)
			}
			before := len(g.Events)
			g.WithWriteLock(func() { g.DoChaosEnsuesEffectForEffect(me.ID, polis) })
			polisAnswerAll(t, g)
			for _, ev := range g.Events[before:] {
				if ev.Kind == game.EventEffectError {
					t.Fatalf("effect error: %s", ev.ErrorMsg)
				}
			}
			// Nothing of the chaos ability itself waits to resolve.
			for _, it := range g.PendingTriggers {
				if it.SourceCardID == polis && strings.HasPrefix(it.Label, p.Name) && it.Trigger != nil && it.Trigger.InPlace {
					t.Fatalf("the chaos effect was queued as a trigger: %s", it.Label)
				}
			}
			_ = uuid.Nil
		})
	}
}
