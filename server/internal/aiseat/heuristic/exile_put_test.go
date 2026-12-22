package heuristic_test

import (
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat/heuristic"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/legal"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// exile_put_test.go covers Config.PriceExilePuts (#3615 judged21): a
// pick that puts one of the bot's own exiled cards onto the battlefield.
// judged21 saw Winter, Cynical Opportunist put Walking Ballista, a 0/0
// that enters with X = 0, over Demolisher Spawn
// (judged-74c8f391-1827-s2).

const exilePutID = "choice-exile-put"

const winterPutReason = "Winter, Cynical Opportunist — put a permanent card from among the exiled cards onto the battlefield with a finality counter on it"

func exilePutPick(t *testing.T, cfg heuristic.Config, dest string, opts ...protocol.CardView) string {
	t.Helper()
	ch := libraryChoice(exilePutID, winterPutReason, 1, 1, opts...)
	ch.ChooseDestination = dest
	v := newView([]protocol.PlayerView{newSeat(0), newSeat(1), newSeat(2), newSeat(3)},
		withBattlefield(lands(5)...),
		withExile(opts...),
		withTurn(9, 0, "end"),
		withChoice(ch))
	var moves []legal.Move
	for _, c := range opts {
		moves = append(moves, choiceMove(t, 0, exilePutID, "choose "+c.Name, ids(c.InstanceID)))
	}
	in := input(0, v, moves...)
	return chose(t, in, decide(t, heuristic.NewWithConfig(cfg), in))
}

func winterPool() []protocol.CardView {
	ballista := creature(cardID(1), 0, "Walking Ballista", 0, 0)
	ballista.ManaCost, ballista.TypeLine = "{X}{X}", "Artifact Creature — Construct"
	dryad := creature(cardID(2), 0, "Gnarlwood Dryad", 1, 1, keywords("deathtouch"))
	dryad.ManaCost = "{G}"
	spawn := creature(cardID(3), 0, "Demolisher Spawn", 7, 7, keywords("trample", "haste"))
	spawn.ManaCost = "{5}{G}{G}"
	return []protocol.CardView{ballista, dryad, spawn}
}

func TestExilePutSwitch(t *testing.T) {
	if heuristic.BaselineConfig().PriceExilePuts || !heuristic.DefaultConfig().PriceExilePuts {
		t.Error("want PriceExilePuts on in DefaultConfig and off in BaselineConfig")
	}
}

// Winter's put takes the 7/7, not the Ballista the enumerator offers
// first. With the switch off the flat price keeps the first offer.
func TestExilePutTakesTheBestPermanent(t *testing.T) {
	if got := exilePutPick(t, heuristic.DefaultConfig(), "battlefield", winterPool()...); got != "choose Demolisher Spawn" {
		t.Errorf("chose %q, want Demolisher Spawn", got)
	}
	off := heuristic.DefaultConfig()
	off.PriceExilePuts = false
	if got := exilePutPick(t, off, "battlefield", winterPool()...); got != "choose Walking Ballista" {
		t.Errorf("switch off chose %q, want the enumerator's first offer kept", got)
	}
}

// A 0/0 with an {X} cost enters dead when it is put, so even a 1/1 is
// taken over it.
func TestExilePutSkipsTheZeroToughnessX(t *testing.T) {
	pool := winterPool()[:2]
	if got := exilePutPick(t, heuristic.DefaultConfig(), "battlefield", pool...); got != "choose Gnarlwood Dryad" {
		t.Errorf("chose %q, want the Dryad over a Ballista that enters as a 0/0", got)
	}
}

// A prompt that declares no battlefield destination is not this rule's.
func TestExilePutNeedsTheDestination(t *testing.T) {
	if got := exilePutPick(t, heuristic.DefaultConfig(), "", winterPool()...); got != "choose Walking Ballista" {
		t.Errorf("chose %q, want the flat price kept without a declared destination", got)
	}
}

const winterExileReason = "Winter, Cynical Opportunist — you may exile any number of cards " + heuristic.WinterExileQuestionSuffix

func exileSetPick(t *testing.T, cfg heuristic.Config, yard []protocol.CardView, sets ...[]protocol.CardView) string {
	t.Helper()
	ch := libraryChoice(exilePutID, winterExileReason, 0, len(yard), yard...)
	v := newView([]protocol.PlayerView{newSeat(0, withGraveyard(yard...)), newSeat(1), newSeat(2), newSeat(3)},
		withBattlefield(lands(5)...),
		withTurn(9, 0, "end"),
		withChoice(ch))
	moves := []legal.Move{choiceMove(t, 0, exilePutID, "choose nothing", ids())}
	for _, set := range sets {
		label, picked := "choose", []string{}
		for _, c := range set {
			label += " " + c.Name
			picked = append(picked, c.InstanceID)
		}
		moves = append(moves, choiceMove(t, 0, exilePutID, label, ids(picked...)))
	}
	in := input(0, v, moves...)
	return chose(t, in, decide(t, heuristic.NewWithConfig(cfg), in))
}

// Winter's exile takes the smallest set holding the best permanent, not
// the whole graveyard (judged-b68c3f9c-1039-s1), and the switch off keeps
// the graveyard take that sums every card.
func TestExileForPutTakesTheSmallestSet(t *testing.T) {
	forest := land(cardID(10), 0)
	forest.Name = "Forest"
	whisper := protocol.CardView{InstanceID: cardID(11), Name: "Night's Whisper", Owner: seatID(0).String(),
		TypeLine: "Sorcery", ManaCost: "{1}{B}", KnownByYou: true}
	ritual := protocol.CardView{InstanceID: cardID(12), Name: "Grim Ritual", Owner: seatID(0).String(),
		TypeLine: "Instant", ManaCost: "{B}", KnownByYou: true}
	shepherd := creature(cardID(13), 0, "Nightmare Shepherd", 4, 4, keywords("flying"))
	shepherd.ManaCost = "{2}{B}{B}"
	mouse := creature(cardID(14), 0, "Field Mouse", 1, 1)
	yard := []protocol.CardView{forest, whisper, ritual, shepherd, mouse}
	small := []protocol.CardView{forest, whisper, shepherd}
	if got := exileSetPick(t, heuristic.DefaultConfig(), yard, yard, small); got != "choose Forest Night's Whisper Nightmare Shepherd" {
		t.Errorf("chose %q, want the three-card set that holds Nightmare Shepherd", got)
	}
	off := heuristic.DefaultConfig()
	off.PriceExilePuts = false
	if got := exileSetPick(t, off, yard, yard, small); got == "choose Forest Night's Whisper Nightmare Shepherd" {
		t.Errorf("switch off chose %q: want the graveyard take's whole-yard answer kept", got)
	}
}
