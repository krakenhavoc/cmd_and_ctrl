package heuristic_test

import (
	"strings"
	"testing"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat/heuristic"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/legal"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// attack_home_jobs_test.go pins #7644 (Config.AttackKeepsHomeJobs): an
// attacker is charged for the planeswalker it guards, the poison it stops
// and the {T} ability the bot would use before it untaps.

func homeJobsOff(c *heuristic.Config) { c.AttackKeepsHomeJobs = false }

// wantHomeJobs decides with the switch on and off and checks both picks by
// a word of the chosen move's label.
func wantHomeJobs(t *testing.T, in aiseat.Input, on, off string) {
	t.Helper()
	d := decideWith(t, in, nil)
	if got := chose(t, in, d); !strings.Contains(got, on) {
		t.Errorf("switch on: decided %q (%s); want %q", got, d.Reason, on)
	}
	d = decideWith(t, in, homeJobsOff)
	if got := chose(t, in, d); !strings.Contains(got, off) {
		t.Errorf("switch off: decided %q (%s); want %q", got, d.Reason, off)
	}
}

func jobWalker(id string, loyalty int) protocol.CardView {
	w := creature(id, 0, "Walker", 0, 0)
	w.TypeLine = "Legendary Planeswalker — Jace"
	w.ManaCost = "{2}{U}{U}"
	w.Counters = map[string]int{"loyalty": loyalty}
	return w
}

// guardBoard is the bot at 37 life with a 1/3 flier and a planeswalker,
// seat 1 open, and a tapped 2/1 flier at seat 2.
func guardBoard(t *testing.T, loyalty int, opts ...cardOpt) aiseat.Input {
	t.Helper()
	bird := creature(cardID(1), 0, "Bird", 1, 3, append([]cardOpt{keywords("flying")}, opts...)...)
	v := newView([]protocol.PlayerView{newSeat(0, withLife(37)), newSeat(1), newSeat(2)},
		withBattlefield(bird, jobWalker(cardID(2), loyalty),
			creature(cardID(900), 2, "Sprite", 2, 1, keywords("flying"), tapped())),
		withTurn(9, 0, "declare_attackers"))
	return input(0, v, passMove(0), attackMove(t, 0, cardID(1), 1))
}

func TestTheOnlyGuardOfALowWalkerStaysHome(t *testing.T) {
	wantHomeJobs(t, guardBoard(t, 2), "Pass", "Attack")
}

// The Sprite's 2 damage doesn't kill a planeswalker on 5: nothing to guard.
func TestAGuardOfASafeWalkerStillAttacks(t *testing.T) {
	wantHomeJobs(t, guardBoard(t, 5), "Attack", "Attack")
}

// A vigilant attacker is home to block anyway (CR 702.20b).
func TestAVigilantGuardStillAttacks(t *testing.T) {
	wantHomeJobs(t, guardBoard(t, 2, keywords("vigilance")), "Attack", "Attack")
}

// A ground creature can't block the flier, so it guards nothing.
func TestACreatureThatCannotGuardStillAttacks(t *testing.T) {
	in := guardBoard(t, 2)
	in.View.Battlefield.Cards[0].Abilities = nil
	wantHomeJobs(t, in, "Attack", "Attack")
}

// infectBoard is the bot at 29 life with one 2/2, and a tapped 2/2 infect
// creature at seat 2.
func infectBoard(t *testing.T, poison int) aiseat.Input {
	t.Helper()
	me := newSeat(0, withLife(29))
	me.Poison = poison
	v := newView([]protocol.PlayerView{me, newSeat(1), newSeat(2), newSeat(3)},
		withBattlefield(creature(cardID(1), 0, "Bear", 2, 2),
			creature(cardID(900), 2, "Phyrexian Hydra", 2, 2, keywords("infect"), tapped())),
		withTurn(10, 0, "declare_attackers"))
	return input(0, v, passMove(0), attackMove(t, 0, cardID(1), 1))
}

func TestTheOnlyBlockerStaysHomeAgainstInfectAtFivePoison(t *testing.T) {
	wantHomeJobs(t, infectBoard(t, 5), "Pass", "Attack")
}

// With no poison yet, two counters are far from ten and the 2/2 attacks.
func TestABlockerAttacksPastInfectWithNoPoison(t *testing.T) {
	wantHomeJobs(t, infectBoard(t, 0), "Attack", "Attack")
}

// An ability for an attacking creature that this window passes on (the flat
// price is under InstantThreshold) has no target after combat, so it is
// never used and doesn't hold its source back.
func TestAnAbilityOnlyForCombatThatIsPassedOnDoesNotHoldItsSource(t *testing.T) {
	src := creature(cardID(1), 0, "Kaust", 2, 2)
	src.ActivatedAbilities = []protocol.ActivatedAbilityView{{
		Label: "{T}: Turn target face-down attacking creature you control face up.", TapCost: true, TargetMode: "creature",
		LegalTargets: &protocol.LegalTargetsView{Min: 1, Max: 1, Cards: []string{cardID(2)}},
	}}
	other := creature(cardID(2), 0, "Bear", 2, 2, tapped(), attacking(1))
	v := newView([]protocol.PlayerView{newSeat(0), newSeat(1), newSeat(2)},
		withBattlefield(src, other), withTurn(4, 0, "declare_attackers"))
	use := legal.Move{
		Type: legal.TypeActivateAbility, Player: seatID(0), Kind: legal.KindActivate,
		Label: "Turn it up", Source: uuid.MustParse(cardID(1)),
		Params: mustJSON(t, map[string]any{"source_card_id": cardID(1), "ability_index": 0, "targets": []any{cardTarget(cardID(2))}}),
	}
	in := input(0, v, passMove(0), attackMove(t, 0, cardID(1), 1), use)
	on, off := decideWith(t, in, nil), decideWith(t, in, homeJobsOff)
	if on.Reason != off.Reason || !strings.Contains(chose(t, in, on), "Attack") {
		t.Errorf("switch on: %q (%s), off: %q (%s); want the same attack at the same price",
			chose(t, in, on), on.Reason, chose(t, in, off), off.Reason)
	}
}

// A "{T}: Draw a card" offered in the window is worth more than 1 damage:
// the creature stays home, and draws in the end step before its turn.
func TestAnOfferedTapAbilityIsWorthMoreThanOneDamage(t *testing.T) {
	src := creature(cardID(1), 0, "Scholar", 1, 1)
	src.ActivatedAbilities = []protocol.ActivatedAbilityView{{
		Label: "{T}: Draw a card.", TapCost: true, Purpose: &protocol.PurposeView{Draws: 1},
	}}
	v := newView([]protocol.PlayerView{newSeat(0), newSeat(1), newSeat(2)},
		withBattlefield(src), withTurn(4, 0, "declare_attackers"))
	draw := legal.Move{
		Type: legal.TypeActivateAbility, Player: seatID(0), Kind: legal.KindActivate,
		Label: "Draw a card", Source: uuid.MustParse(cardID(1)),
		Params: mustJSON(t, map[string]any{"source_card_id": cardID(1), "ability_index": 0}),
	}
	wantHomeJobs(t, input(0, v, passMove(0), attackMove(t, 0, cardID(1), 1), draw), "Pass", "Attack")

	v.Turn.ActiveSeat, v.Turn.Step = 2, "end"
	in := input(0, v, passMove(0), draw)
	if d := decideWith(t, in, nil); chose(t, in, d) != "Draw a card" {
		t.Errorf("before its untap: decided %q (%s); want the draw it stayed home for", chose(t, in, d), d.Reason)
	}
}

func TestAttackKeepsHomeJobsIsOnOnlyInDefaultConfig(t *testing.T) {
	if !heuristic.DefaultConfig().AttackKeepsHomeJobs {
		t.Error("DefaultConfig: AttackKeepsHomeJobs off")
	}
	if heuristic.BaselineConfig().AttackKeepsHomeJobs {
		t.Error("BaselineConfig: AttackKeepsHomeJobs on")
	}
}
