package testsr

import (
	"slices"
	"strings"
	"testing"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects/effectstest"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// replacement_rows_test.go — #7555: every row of a CR 616 order prompt
// names its card and says what the effect does.

// replacementRows is the open order prompt's rows as `viewer` reads them.
func replacementRows(t *testing.T, g *game.Game, viewer uuid.UUID) []protocol.ReplacementOptionView {
	t.Helper()
	v := protocol.ViewOfGameFor(g, viewer.String())
	for _, c := range v.PendingChoices {
		if c.Kind == string(game.PendingChoiceReplacementOrder) {
			return c.ReplacementOptions
		}
	}
	t.Fatal("no replacement order prompt is open")
	return nil
}

func rowLabels(rows []protocol.ReplacementOptionView) []string {
	out := make([]string, 0, len(rows))
	for _, r := range rows {
		out = append(out, r.Label)
	}
	return out
}

func TestDamageMultiplierRowsNameTheirCardAndFactor(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	for _, n := range []string{"City on Fire", "Angrath's Marauders"} {
		seedReplacementCard(t, g, n, g.Seats[0].ID)
	}
	// The two multipliers alone commute and ask nothing (#7929): the
	// defender's prevention shield keeps the prompt open.
	seedReplacementCard(t, g, "Urza's Armor", g.Seats[1].ID)
	bear := effectstest.SeedCreature(g, "Bears", g.Seats[0].ID)
	if err := g.DealDamageToPlayerForEffect(bear, g.Seats[1].ID, 1); err != nil {
		t.Fatal(err)
	}
	want := []string{"City on Fire: triple that damage", "Angrath's Marauders: double that damage"}
	got := rowLabels(replacementRows(t, g, g.Seats[1].ID))
	if len(got) != 3 || !slices.Contains(got, want[0]) || !slices.Contains(got, want[1]) {
		t.Errorf("rows %q, want %q and the shield's", got, want)
	}
}

// A creature spell's own "enters with" beside an opponent's "enters
// tapped". The spell is on the stack, so every seat may read its row.
func TestTheEnteringCardsOwnRowNamesIt(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	// Beside "enters tapped" alone nothing is asked (#7931). Master
	// Biomancer's counters are no declared change, so the prompt is.
	seedReplacementCard(t, g, "Master Biomancer", g.Seats[g.Turn.ActiveSeat].ID)
	seedReplacementCard(t, g, "Authority of the Consuls", g.Seats[1].ID)
	id := effectstest.CastCatalogSpell(t, g, "Fertilid", "Creature — Elemental", catalogOracleOf(t, "Fertilid"), nil)
	effectstest.PassPriorityAroundTable(t, g)
	check := func(g *game.Game) {
		t.Helper()
		for _, seat := range g.Seats {
			rows := replacementRows(t, g, seat.ID)
			i := slices.IndexFunc(rows, func(r protocol.ReplacementOptionView) bool { return r.SourceCardID == id.String() })
			if i < 0 || !strings.HasPrefix(rows[i].Label, "Fertilid — enters with two +1/+1 counters") {
				t.Errorf("rows %+v, want one for Fertilid saying what it enters with", rows)
			}
		}
	}
	check(g)
	check(effectstest.RestoreRoundTrip(t, g, true))
}

// A land put onto the battlefield from a library is still in it while the
// prompt is open: the chooser reads its row, and nobody else does.
func TestAFetchedLandsOwnRowIsTheChoosersAlone(t *testing.T) {
	g := effectstest.NewCatalogGame(t)
	me, opp := g.Seats[0], g.Seats[1]
	seedReplacementCard(t, g, "Kismet", opp.ID)
	// Tapped by either, the Guildgate would then enter untapped, so the
	// order is a question. Without Gond Gate it is not (#7931).
	seedReplacementCard(t, g, "Gond Gate", me.ID)
	gate := effectstest.PushLibraryCardForTest(me, game.Card{
		Name: "Azorius Guildgate", TypeLine: "Land — Gate", OracleID: catalogOracleOf(t, "Azorius Guildgate"),
	})
	for range 3 {
		effectstest.PlTop(me, "Forest", "Basic Land — Forest", "")
	}
	effectstest.CastCatalogSpell(t, g, "Circuitous Route", "Sorcery", effectstest.B16CircuitousRouteOracle, nil)
	effectstest.PassPriorityAroundTable(t, g)
	effectstest.AnswerSearchByID(t, g, me.ID, gate)

	mine := replacementRows(t, g, me.ID)
	if !slices.ContainsFunc(mine, func(r protocol.ReplacementOptionView) bool {
		return r.SourceCardID == gate.String() && r.Label == "Azorius Guildgate: enters tapped"
	}) {
		t.Errorf("the chooser's rows are %+v, want the Guildgate's own entry named", mine)
	}
	for _, r := range replacementRows(t, g, opp.ID) {
		if r.SourceCardID == gate.String() || strings.Contains(r.Label, "Guildgate") {
			t.Errorf("another seat reads the card still in the library: %+v", r)
		}
	}
}

// Every catalog replacement has words for its row. One that changes damage
// has a Label naming its card, because the bot reads the label for what the
// effect does.
func TestEveryCatalogReplacementSaysWhatItDoes(t *testing.T) {
	for _, spec := range effects.All() {
		if strings.HasPrefix(spec.OracleID, "test-") {
			continue
		}
		for i, r := range spec.Replacements {
			if r.Label == "" && r.RowLabel == "" && !r.Modification.Declared() && !r.SelfEntersTapped {
				t.Errorf("%s: replacement %d has no Label and no RowLabel: its row of an order prompt is blank", spec.Name, i)
			}
			if r.Label == "" && slices.Contains(r.Watches, game.EventDealDamage) {
				t.Errorf("%s: damage replacement %d has no Label", spec.Name, i)
			}
		}
	}
}

func catalogOracleOf(t *testing.T, name string) string {
	t.Helper()
	for _, spec := range effects.All() {
		if spec.Name == name {
			return spec.OracleID
		}
	}
	t.Fatalf("%s is not in the catalog", name)
	return ""
}
