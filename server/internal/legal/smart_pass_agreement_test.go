package legal_test

import (
	"encoding/json"
	"os"
	"testing"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects/effectstest"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/legal"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// smart_pass_agreement_test.go is the server half of ADR 0009's
// agreement fixture for smart auto-pass (the amendment of 2026-10-30,
// #4734), built the way agreement_test.go builds the timing one.
//
// The browser's smart auto-pass (client/src/lib/autopassDecision.ts) and
// the MCP seat's port of it at the default settings
// (internal/mcpseat/smart.go) read one server verdict per move,
// answers_now, but each keeps its own copy of the windows and the
// precedence. This fixture keeps the two from drifting. Each frame is a
// real filtered wire frame with its legal moves, the answers_now each
// cast, activation and mana move must carry, and the smart pass verdict
// at the default settings, "stop" or "pass", declared by hand. This file
// asserts the moves' answers_now; client/src/lib/smartPassAgreement.test.ts
// (slice 3) and mcpseat's smart_test.go (slice 4) assert the verdict.
// Either side drifting fails a test, and neither is the other's oracle.
// mcpseat may not import internal/game (its imports_test.go), so the
// frames are written here.
//
// The verdict is the one the readers give once they read answers_now:
// a move with a verdict is a response exactly when it is true (a cast an
// instant, an activation or a mana move an ability), a move without one
// is classed as before, and with the stack empty a matched move holds in
// any window, not only combat and an opponent's end step (rule 7's new
// clause). The default settings are Smart, the default "Stop for"
// categories (no untargeted abilities, no value instants on an
// opponent's item), the default stops grid (the seat's own main phases
// and combat declarations, nothing on an opponent's turn) with "only
// when I can do something" on, no pins, no bluffs, autoPassOwnStack on.
//
// Regenerate with:
//
//	go test ./internal/legal/ -run TestSmartPassAgreement -update

const smartPassFixturePath = "testdata/smart_pass_agreement.json"

// Oracle IDs of the #6860 frames' cards.
const (
	oracleFaerieMastermindSP = "a984db23-40ea-428d-829f-e944267280f8"
	oracleRaiseTheAlarmSP    = "5b2364d7-a811-4595-a1b4-224c70555ffa"
)

// smartPassMove is one source and kind of a frame's cast, activation and
// mana moves, and the answers_now every one of them carries: true,
// false, or null for a move that keeps today's class.
type smartPassMove struct {
	Source     string `json:"source"`
	Name       string `json:"name"`
	Kind       string `json:"kind"`
	AnswersNow *bool  `json:"answers_now"`
	Why        string `json:"why"`
}

// smartPassFrame is one window, the frame its viewer receives, and what
// both readers must make of it.
type smartPassFrame struct {
	Name    string            `json:"name"`
	Note    string            `json:"note"`
	Viewer  string            `json:"viewer"`
	View    protocol.GameView `json:"view"`
	Moves   []smartPassMove   `json:"moves"`
	Verdict string            `json:"verdict"`
	Why     string            `json:"why"`
}

// declared is a frame's hand-written answers_now for some sources, with
// why; every other cast, activation and mana move is declared null.
type declared map[uuid.UUID]struct {
	v   *bool
	why string
}

// frameOf projects a game into a fixture frame. Every cast, activation
// and mana move in the viewer's frame is listed once per source and
// kind, with its declared verdict.
func frameOf(t *testing.T, g *game.Game, viewer *game.Player, name, note string, want declared, stop bool, why string) smartPassFrame {
	t.Helper()
	view := protocol.ViewOfGameFor(g, viewer.ID.String())
	f := smartPassFrame{Name: name, Note: note, Viewer: viewer.ID.String(), View: view, Verdict: "pass", Why: why}
	if stop {
		f.Verdict = "stop"
	}
	type sk struct {
		source uuid.UUID
		kind   legal.Kind
	}
	seen := map[sk]bool{}
	for _, m := range view.LegalMoves {
		switch m.Kind {
		case legal.KindCast, legal.KindActivate, legal.KindMana, legal.KindSpecialAction:
		default:
			continue
		}
		k := sk{m.Source, m.Kind}
		if seen[k] {
			continue
		}
		seen[k] = true
		d := want[m.Source]
		why := d.why
		if why == "" {
			why = "declares nothing it answers, or only value: classed as before"
		}
		f.Moves = append(f.Moves, smartPassMove{
			Source: m.Source.String(), Name: cardNameOn(g, m.Source), Kind: string(m.Kind),
			AnswersNow: d.v, Why: why,
		})
	}
	for src := range want {
		found := false
		for _, m := range f.Moves {
			found = found || m.Source == src.String()
		}
		if !found {
			t.Fatalf("%s: %s offers no move: %v", name, cardNameOn(g, src), labels(view.LegalMoves))
		}
	}
	return f
}

// cardNameOn is the name of the card with this id on the battlefield or
// in a hand.
func cardNameOn(g *game.Game, id uuid.UUID) string {
	for i := range g.Battlefield.Cards {
		if c := &g.Battlefield.Cards[i]; c.InstanceID == id {
			return c.Name
		}
	}
	for _, p := range g.Seats {
		for i := range p.Hand.Cards {
			if c := &p.Hand.Cards[i]; c.InstanceID == id {
				return c.Name
			}
		}
	}
	return ""
}

// buildSmartPassFrames is the fixture: the #4734 regression's frames,
// then a few windows it does not cover, on small boards.
func buildSmartPassFrames(t *testing.T) []smartPassFrame {
	t.Helper()
	col := fmColumn(t)
	var out []smartPassFrame
	for _, h := range heldFrames3376(t) {
		want := declared{
			h.fm: {h.fmWant(col), h.fmWhy},
			h.rc: {verdict(h.rcMatches), h.rcWhy},
		}
		if col == 0 {
			want[h.fm] = struct {
				v   *bool
				why string
			}{nil, "Flawless Maneuver declares nothing: classed as before, an instant"}
		}
		out = append(out, frameOf(t, h.g, h.claude, h.name, h.note, want, h.stop[col], h.stopWhy[col]))
	}

	// small is the light table of held_answers_3376a15c_test.go at turn 1
	// of `active`, with nothing on it but a creature for the seat
	// (Claude) and one for an opponent who is not the active player.
	type small struct {
		g                   *game.Game
		seat, active, other *game.Player
		bear, otherBear     uuid.UUID
	}
	newSmall := func(active string) *small {
		tb := newTable3376(t, active)
		s := &small{g: tb.g, seat: tb.claude, active: tb.by[active]}
		for _, n := range seats3376 {
			if n != active && n != "Claude" {
				s.other = tb.by[n]
				break
			}
		}
		s.bear = battlefieldCard(s.g, s.seat, creature("Seat Bear", "{1}{G}", 2, 2))
		s.otherBear = battlefieldCard(s.g, s.other, creature("Other Bear", "{1}{G}", 2, 2))
		return s
	}
	// keyword is the attacker's: "double strike" deals damage in both
	// steps, "first strike" only in the first (#8347, CR 510.4).
	firstStrike := func(s *small, step game.Step, keyword string) uuid.UUID {
		row := battlefieldCard(s.g, s.seat, declaredRelic(game.AnswerSurvive))
		a := battlefieldCard(s.g, s.active, game.Card{
			Name: "First Striker", TypeLine: "Creature — Knight", ManaCost: "{W}",
			Power: 1, Toughness: 1, Keywords: []string{keyword},
		})
		advanceTo(t, s.g, game.StepDeclareAttackers)
		if err := s.g.DeclareAttacker(a, s.seat.ID); err != nil {
			t.Fatalf("DeclareAttacker: %v", err)
		}
		advanceTo(t, s.g, game.StepDeclareBlockers)
		if err := s.g.DeclareBlocker(s.bear, a); err != nil {
			t.Fatalf("DeclareBlocker: %v", err)
		}
		if err := s.g.FinishBlocks(s.seat.ID); err != nil {
			t.Fatalf("FinishBlocks: %v", err)
		}
		advanceTo(t, s.g, step)
		givePriority(s.g, s.seat)
		return row
	}
	{
		s := newSmall("krakenhavoc")
		row := firstStrike(s, game.StepFirstStrikeDamage, "double strike")
		out = append(out, frameOf(t, s.g, s.seat, "first_strike_step_your_blocker_survive",
			"an opponent's double striker is blocked by the seat's creature; the first-strike damage step, the stack empty; the seat holds a survive row",
			declared{row: {verdict(true), "a creature of the seat's is blocking where combat damage is still to come"}},
			true, "a matched answer with the stack empty holds in any window (rule 7's new clause), here a step with no key window today"))
	}
	{
		s := newSmall("krakenhavoc")
		row := firstStrike(s, game.StepCombatDamage, "first strike")
		out = append(out, frameOf(t, s.g, s.seat, "regular_damage_step_your_blocker_survive",
			"the same combat in the regular combat damage step: damage is dealt before anyone gets priority",
			declared{row: {verdict(false), "the regular combat damage step matches nothing (CR 117.5, 704.5g)"}},
			false, "nothing the seat holds matches"))
	}
	// #6860: an opponent's empty end step is where a flash creature or an
	// instant-speed token maker is cast (ADR 0009's amendment of
	// 2026-12-18). Its makes_blocker cast matches there.
	for _, c := range []struct {
		name, frame string
		card        game.Card
		land        string
	}{
		{"Faerie Mastermind", "opponent_end_step_flash_creature", game.Card{Name: "Faerie Mastermind", TypeLine: "Creature — Faerie Rogue",
			ManaCost: "{1}{U}", Power: 2, Toughness: 1, OracleID: oracleFaerieMastermindSP}, "Island"},
		{"Raise the Alarm", "opponent_end_step_instant_token_maker", game.Card{Name: "Raise the Alarm", TypeLine: "Instant",
			ManaCost: "{1}{W}", OracleID: oracleRaiseTheAlarmSP}, "Plains"},
	} {
		s := newSmall("krakenhavoc")
		lands(s.g, s.seat, c.land, c.land, 2)
		id := handCard(s.seat, c.card)
		advanceTo(t, s.g, game.StepEnd)
		givePriority(s.g, s.seat)
		out = append(out, frameOf(t, s.g, s.seat, c.frame,
			"an opponent's end step, the stack empty; the seat holds "+c.name+" and two lands",
			declared{id: {verdict(true), c.name + " declares makes_blocker, which an opponent's empty end step matches for a cast (#6860)"}},
			true, "a matched answer at an opponent's end step holds (rule 7)"))
	}
	{
		s := newSmall("krakenhavoc")
		row := battlefieldCard(s.g, s.seat, declaredRelic(game.AnswerRestrict))
		advanceTo(t, s.g, game.StepDraw)
		givePriority(s.g, s.seat)
		out = append(out, frameOf(t, s.g, s.seat, "opponent_draw_step_restrict",
			"an opponent's draw step, the stack empty; the seat holds a restrict row",
			declared{row: {verdict(false), "restrict matches an opponent's upkeep, not their draw step"}},
			false, "nothing the seat holds matches"))
	}
	for _, victim := range []string{"yours", "another player's"} {
		s := newSmall("krakenhavoc")
		row := battlefieldCard(s.g, s.seat, declaredRelic(game.AnswerSurvive))
		advanceTo(t, s.g, game.StepPrecombatMain)
		target, name, matches := s.bear, "opponent_murder_on_your_creature_survive", true
		if victim != "yours" {
			target, name, matches = s.otherBear, "opponent_murder_on_other_creature_survive", false
		}
		pushSpellAW(s.g, s.active, game.Card{Name: "Murder", TypeLine: "Instant", ManaCost: "{1}{B}{B}", OracleID: oracleMurder},
			game.TargetRef{Kind: game.TargetCard, ID: target})
		givePriority(s.g, s.seat)
		why := "the stack threatens nothing of the seat's"
		verdictWhy := "nothing the seat holds answers the opponent's item"
		if matches {
			why = "an opponent's spell targets a creature of the seat's"
			verdictWhy = "a matched answer to an opponent's item is a response (rule 6)"
		}
		out = append(out, frameOf(t, s.g, s.seat, name,
			"an opponent's Murder aimed at "+victim+" creature; the seat holds a survive row",
			declared{row: {verdict(matches), why}}, matches, verdictWhy))
	}
	{
		s := newSmall("krakenhavoc")
		battlefieldCard(s.g, s.seat, basic("Island", "Island"))
		opt := handCard(s.seat, game.Card{Name: "Opt", TypeLine: "Instant", ManaCost: "{U}", OracleID: oracleOptVO})
		advanceTo(t, s.g, game.StepPrecombatMain)
		pushSpellAW(s.g, s.active, game.Card{Name: "Grizzly Bears", TypeLine: "Creature — Bear", ManaCost: "{1}{G}", Power: 2, Toughness: 2})
		givePriority(s.g, s.seat)
		out = append(out, frameOf(t, s.g, s.seat, "value_instant_on_opponent_spell",
			"an opponent's creature spell on the stack; the seat holds Opt and an Island",
			declared{opt: {nil, "declared exactly value: value_only, and no verdict (#2877)"}},
			false, "a value instant is no response to an opponent's item by default (#2877), and the mana is none"))
	}
	{
		s := newSmall("krakenhavoc")
		row := battlefieldCard(s.g, s.seat, game.Card{
			Name: "Instance Relic", TypeLine: "Artifact",
			ActivatedAbilities: []game.ActivatedAbilityShape{{
				Label:  "Do something.",
				Effect: func(*game.Game, *game.StackItem) error { return nil },
			}},
		})
		advanceTo(t, s.g, game.StepEnd)
		givePriority(s.g, s.seat)
		out = append(out, frameOf(t, s.g, s.seat, "undeclared_row_at_opponent_end_step",
			"an opponent's end step, the stack empty; the seat holds a run-time row that declares nothing",
			declared{row: {nil, "declares nothing: interacts, classed as before"}},
			true, "an undeclared row is an ability as before, and an opponent's end step is a key window"))
	}
	// The graveyard kind (Q5, slice 9) parts from restrict in two windows:
	// an opponent's ability that targets a card in a graveyard matches
	// graveyard and not restrict, and an opponent's upkeep matches restrict
	// and not graveyard. An opponent's spell matches both.
	reanimation := func(s *small) {
		src := battlefieldCard(s.g, s.active, creature("Trigger Source", "{1}{G}{G}", 2, 1))
		card := graveyardCard(s.active, creature("Fallen Bear", "{1}{G}", 2, 2))
		advanceTo(t, s.g, game.StepPrecombatMain)
		pushAbilityAW(s.g, s.active, src, game.StackItemTriggered, "Trigger Source — return target card from your graveyard to your hand", nil,
			game.TargetRef{Kind: game.TargetCard, ID: card})
		givePriority(s.g, s.seat)
	}
	{
		s := newSmall("krakenhavoc")
		gy := battlefieldCard(s.g, s.seat, declaredRelic(game.AnswerGraveyard))
		rs := battlefieldCard(s.g, s.seat, declaredRelic(game.AnswerRestrict))
		reanimation(s)
		out = append(out, frameOf(t, s.g, s.seat, "opponent_reanimation_trigger_graveyard_and_restrict",
			"an opponent's trigger returns a card from their graveyard to their hand (Eternal Witness's enters trigger); the seat holds a graveyard row and a restrict row",
			declared{
				gy: {verdict(true), "the trigger targets a card in a graveyard, which exiling it leaves with an illegal target (CR 608.2b)"},
				rs: {verdict(false), "restrict matches an opponent's spell or upkeep, never an opponent's ability"},
			},
			true, "a matched answer to an opponent's item is a response (rule 6)"))
	}
	{
		s := newSmall("krakenhavoc")
		rs := battlefieldCard(s.g, s.seat, declaredRelic(game.AnswerRestrict))
		reanimation(s)
		out = append(out, frameOf(t, s.g, s.seat, "opponent_reanimation_trigger_restrict",
			"the same trigger; the seat holds only a restrict row (Ranger-Captain of Eos's kind)",
			declared{rs: {verdict(false), "restrict matches an opponent's spell or upkeep, never an opponent's ability"}},
			false, "nothing the seat holds answers the opponent's item"))
	}
	{
		s := newSmall("krakenhavoc")
		gy := battlefieldCard(s.g, s.seat, declaredRelic(game.AnswerGraveyard))
		advanceTo(t, s.g, game.StepPrecombatMain)
		pushSpellAW(s.g, s.active, game.Card{Name: "Grizzly Bears", TypeLine: "Creature — Bear", ManaCost: "{1}{G}", Power: 2, Toughness: 2})
		givePriority(s.g, s.seat)
		out = append(out, frameOf(t, s.g, s.seat, "opponent_creature_spell_graveyard",
			"an opponent's creature spell on the stack; the seat holds a graveyard row",
			declared{gy: {verdict(true), "graveyard matches any opponent's spell on the stack, as restrict does"}},
			true, "a matched answer to an opponent's item is a response (rule 6)"))
	}
	{
		s := newSmall("krakenhavoc")
		gy := battlefieldCard(s.g, s.seat, declaredRelic(game.AnswerGraveyard))
		advanceTo(t, s.g, game.StepUpkeep)
		givePriority(s.g, s.seat)
		out = append(out, frameOf(t, s.g, s.seat, "opponent_upkeep_graveyard",
			"an opponent's upkeep, the stack empty; the seat holds a graveyard row",
			declared{gy: {verdict(false), "graveyard matches an opponent's spell or an item aimed at a graveyard card, not their upkeep: that is restrict's"}},
			false, "nothing the seat holds matches"))
	}
	// The owner's decision of 2026-10-31 (#4734): animate and combat_grant,
	// which a manland, a Crew row and a keyword grant declare, no longer
	// match the seat's own beginning of combat, so a held one is no stop
	// there at the default settings, where the step is not ticked. The
	// server sends no verdict on them there, so they keep the class they
	// had before the amendment and a player who ticks the step still stops
	// (smartPassAgreement.test.ts asserts that half).
	{
		s := newSmall("Claude")
		manland := battlefieldCard(s.g, s.seat, declaredRelic(game.AnswerAnimate))
		grant := battlefieldCard(s.g, s.seat, declaredRelic(game.AnswerCombatGrant))
		advanceTo(t, s.g, game.StepBeginCombat)
		givePriority(s.g, s.seat)
		out = append(out, frameOf(t, s.g, s.seat, "own_beginning_of_combat_manland_and_keyword_grant",
			"the seat's own beginning of combat, the stack empty; the seat holds an animate row (a manland or a Crew row) and a combat_grant row (a keyword grant)",
			declared{
				manland: {nil, "animate no longer matches the seat's own beginning of combat (owner decision of 2026-10-31): no verdict, so the row keeps its old class and a ticked step still stops"},
				grant:   {nil, "combat_grant no longer matches the seat's own beginning of combat (owner decision of 2026-10-31): no verdict, so the row keeps its old class and a ticked step still stops"},
			},
			false, "nothing the seat holds matches, and beginning of combat is not a default stop; a player who ticks it still stops there"))
	}
	// Slice 7 (Q2 (a)): a targeted row may declare, and is matched by its
	// kind. Mother of Runes, untapped and not summoning sick, declares
	// protect. Before slice 7 its move carried only has_targets, an
	// ability that stopped the seat at every opponent item and key
	// window; the Murder on the seat's creature is the stop it is held
	// for, and the other two windows now pass.
	mother := func(s *small) uuid.UUID {
		return battlefieldCard(s.g, s.seat, game.Card{
			Name: "Mother of Runes", TypeLine: "Creature — Human Cleric",
			ManaCost: "{W}", OracleID: oracleMotherOfRunes, Power: 1, Toughness: 1,
		})
	}
	for _, victim := range []string{"yours", "another player's"} {
		s := newSmall("krakenhavoc")
		mor := mother(s)
		advanceTo(t, s.g, game.StepPrecombatMain)
		target, name, matches := s.bear, "targeted_protect_row_opponent_murder_on_your_creature", true
		if victim != "yours" {
			target, name, matches = s.otherBear, "targeted_protect_row_opponent_murder_on_other_creature", false
		}
		pushSpellAW(s.g, s.active, game.Card{Name: "Murder", TypeLine: "Instant", ManaCost: "{1}{B}{B}", OracleID: oracleMurder},
			game.TargetRef{Kind: game.TargetCard, ID: target})
		givePriority(s.g, s.seat)
		why := "the stack threatens nothing of the seat's"
		verdictWhy := "nothing the seat holds answers the opponent's item; before slice 7 Mother of Runes' has_targets stopped here"
		if matches {
			why = "an opponent's spell targets a creature of the seat's, which protection from a color answers"
			verdictWhy = "a matched answer to an opponent's item is a response (rule 6)"
		}
		out = append(out, frameOf(t, s.g, s.seat, name,
			"an opponent's Murder aimed at "+victim+" creature; the seat holds Mother of Runes, a targeted row that declares protect",
			declared{mor: {verdict(matches), why}}, matches, verdictWhy))
	}
	{
		s := newSmall("krakenhavoc")
		mor := mother(s)
		advanceTo(t, s.g, game.StepEnd)
		givePriority(s.g, s.seat)
		out = append(out, frameOf(t, s.g, s.seat, "targeted_protect_row_empty_opponent_end_step",
			"an opponent's end step, the stack empty; the seat holds Mother of Runes, a targeted row that declares protect",
			declared{mor: {verdict(false), "nothing threatens the seat or its permanents, and no combat involves it"}},
			false, "nothing the seat holds matches; before slice 7 Mother of Runes' has_targets stopped at this key window"))
	}
	// #6523: a stack that is entirely the seat's own passes (#323), except
	// when its top item is a triggered ability of the seat's that a move it
	// holds answers: Strionic Resonator copying it.
	for _, spellOnTop := range []bool{false, true} {
		s := newSmall("krakenhavoc")
		res := battlefieldCard(s.g, s.seat, game.Card{Name: "Strionic Resonator", TypeLine: "Artifact", OracleID: oracleStrionicResonatorOT})
		lands(s.g, s.seat, "Island", "Island", 2)
		src := battlefieldCard(s.g, s.seat, game.Card{Name: "Trigger Source", TypeLine: "Artifact"})
		advanceTo(t, s.g, game.StepPrecombatMain)
		// A fixed ID: the Resonator move's label names its target by a
		// short ID, which the fixture's canonicalisation does not reach.
		trig := pushAbilityAW(s.g, s.seat, src, game.StackItemTriggered, "your trigger", nil)
		s.g.WithWriteLock(func() {
			item := s.g.StackMeta[trig]
			delete(s.g.StackMeta, trig)
			item.ID = uuid.MustParse("00000000-0000-4000-8000-000000006523")
			s.g.StackMeta[item.ID] = item
		})
		name, note := "own_trigger_on_top_strionic_resonator", "the seat's own trigger alone on the stack; the seat holds Strionic Resonator and {2}"
		d := declared{res: {verdict(true), "the Resonator targets the seat's own trigger on top of the stack, which it answers (#6523)"}}
		stop, why := true, "an own-stack window whose top is the seat's trigger holds for a matched answer to it (rule 6, #6523)"
		if spellOnTop {
			pushSpellAW(s.g, s.seat, game.Card{Name: "Your Spell", TypeLine: "Instant", ManaCost: "{U}"})
			name, note = "own_spell_on_own_trigger_strionic_resonator", "the seat's own spell on top of its own trigger; the seat holds Strionic Resonator and {2}"
			d = declared{res: {nil, "the top of the stack is the seat's spell, not its trigger: classed as before"}}
			stop, why = false, "a stack that is entirely the seat's own, its spell on top, passes (rule 6, #323)"
		}
		givePriority(s.g, s.seat)
		out = append(out, frameOf(t, s.g, s.seat, name, note, d, stop, why))
	}
	// #6859: a revealed miracle whose trigger has resolved, in its
	// owner's own draw step with the stack empty. The cast is offered
	// for {W} under the grant, and the holder's next pass ends the grant
	// (closeMiracleWindowLocked), so smart auto-pass holds until the
	// holder casts it or passes by hand.
	{
		g := effectstest.NewCatalogGame(t)
		me := g.Seats[1]
		term := effectstest.DrawMiracleInOwnDrawStep(t, g, 1, "Terminus", "Sorcery", "{4}{W}{W}", effectstest.TerminusOracle)
		lands(g, me, "Plains", "Plains", 1)
		effectstest.RevealAndResolve(t, g, me)
		givePriority(g, me)
		out = append(out, frameOf(t, g, me, "revealed_miracle_own_draw_step",
			"the seat's own draw step, stack empty, after its revealed Terminus's miracle trigger resolved; the seat holds a Plains",
			declared{term: {verdict(false), "Terminus declares a sweep (#8396), which answers nothing on an empty stack; the miracle grant is what holds"}},
			true, "a cast under a live miracle grant holds: the holder's next pass would end the grant (#6859)"))
	}
	// #6965: an opponent's empty end step is where a draw instant is
	// cast. Intellectual Offering declares combat_grant, which matches no
	// combat there, but its cast draws three, so it matches.
	{
		s := newSmall("krakenhavoc")
		lands(s.g, s.seat, "Island", "Island", 5)
		id := handCard(s.seat, game.Card{Name: "Intellectual Offering", TypeLine: "Instant", ManaCost: "{4}{U}", OracleID: oracleIntellectualOfferingSP})
		advanceTo(t, s.g, game.StepEnd)
		givePriority(s.g, s.seat)
		out = append(out, frameOf(t, s.g, s.seat, "opponent_end_step_draw_instant",
			"an opponent's end step, the stack empty; the seat holds Intellectual Offering and five Islands",
			declared{id: {verdict(true), "Intellectual Offering draws three, which an opponent's empty end step matches for a cast whatever else it declares (#6965)"}},
			true, "a matched answer at an opponent's end step holds (rule 7)"))
	}
	// #6999 (ADR 0009's amendment of 2026-12-19): with the seat's own
	// trigger on top, a move the trigger would change or lose holds too:
	// one aimed at the trigger's source (Otawara bouncing your own Mystic
	// Remora in response to its cumulative upkeep), a copy of the seat's
	// spell below it (Stella Lee under her own exile trigger), and an
	// activation it would copy (Deepfathom Skulker under Ulalek). Each
	// board holds nothing else the move could aim at, so every move of
	// the declared source carries the one verdict.
	{
		tb := newTable3376(t, "krakenhavoc")
		g, me := tb.g, tb.claude
		remora := battlefieldCard(g, me, game.Card{Name: "Mystic Remora", TypeLine: "Enchantment", OracleID: oracleRemoraOT})
		ota := handCard(me, game.Card{Name: "Otawara, Soaring City", TypeLine: "Legendary Land", OracleID: oracleOtawaraOT})
		lands(g, me, "Island", "Island", 4)
		advanceTo(t, g, game.StepPrecombatMain)
		pushAbilityAW(g, me, remora, game.StackItemTriggered, remoraUpkeepLabel, nil)
		givePriority(g, me)
		out = append(out, frameOf(t, g, me, "own_trigger_source_otawara",
			"the seat's own Mystic Remora cumulative upkeep trigger alone on the stack; the seat holds Otawara, Soaring City and four Islands",
			declared{ota: {verdict(true), "Otawara's channel bounces the source of the seat's own trigger on top of the stack (#6999)"}},
			true, "an own-stack window whose top is the seat's trigger holds for a move aimed at its source (rule 6, #6999)"))
	}
	{
		tb := newTable3376(t, "krakenhavoc")
		g, me := tb.g, tb.claude
		stella := battlefieldCard(g, me, game.Card{Name: "Stella Lee, Wild Card", TypeLine: "Legendary Creature — Human Rogue", OracleID: oracleStellaLeeOT, Power: 3, Toughness: 3})
		advanceTo(t, g, game.StepPrecombatMain)
		g.WithWriteLock(func() {
			if g.SpellsCastThisTurn == nil {
				g.SpellsCastThisTurn = map[uuid.UUID]game.CastTally{}
			}
			g.SpellsCastThisTurn[me.ID] = game.CastTally{Total: 3}
		})
		pushSpellAW(g, me, game.Card{Name: "Your Spell", TypeLine: "Instant", ManaCost: "{U}"})
		pushAbilityAW(g, me, stella, game.StackItemTriggered, stellaTrigLabel, nil)
		givePriority(g, me)
		out = append(out, frameOf(t, g, me, "own_trigger_over_own_spell_stella_lee",
			"the seat's own Stella Lee exile trigger on top of its own instant, three spells cast this turn; the seat holds Stella Lee's copy",
			declared{stella: {verdict(true), "Stella Lee copies the seat's spell below its own trigger, which the own-stack carve-out would let resolve (#6999)"}},
			true, "an own-stack window whose top is the seat's trigger holds for a copy of the spell below it (rule 6, #6999)"))
	}
	{
		tb := newTable3376(t, "krakenhavoc")
		g, me := tb.g, tb.claude
		skulker := battlefieldCard(g, me, game.Card{Name: "Deepfathom Skulker", TypeLine: "Creature — Eldrazi", OracleID: oracleSkulkerOT, Power: 4, Toughness: 4})
		ulalek := battlefieldCard(g, me, game.Card{Name: "Ulalek, Fused Atrocity", TypeLine: "Legendary Creature — Eldrazi", OracleID: oracleUlalekOT, Power: 2, Toughness: 5})
		battlefieldCard(g, me, game.Card{Name: "Sol Ring", TypeLine: "Artifact", OracleID: oracleSolRingLegal})
		lands(g, me, "Island", "Island", 2)
		advanceTo(t, g, game.StepPrecombatMain)
		pushAbilityAW(g, me, ulalek, game.StackItemTriggered, ulalekTrigLabel, nil)
		givePriority(g, me)
		out = append(out, frameOf(t, g, me, "own_trigger_copies_activation_ulalek",
			"the seat's own Ulalek trigger alone on the stack; the seat holds Deepfathom Skulker, Sol Ring and two Islands",
			declared{skulker: {verdict(true), "Ulalek's trigger copies the seat's other activated abilities, so the Skulker's activation is one it changes (#6999)"}},
			true, "an own-stack window whose top is the seat's trigger holds for an activation it would copy (rule 6, #6999)"))
	}
	// #7048: the seat's own empty end step with more cards in hand than
	// its maximum hand size. The cleanup discard (CR 514.1) would take the
	// instant it holds, so a cast from that hand matches; at seven cards
	// Swords to Plowshares declares remove and is classed as before, and
	// the step passes.
	for _, over := range []bool{true, false} {
		s := newSmall("Claude")
		clearHand(s.seat)
		lands(s.g, s.seat, "Plains", "Plains", 1)
		advanceTo(t, s.g, game.StepEnd)
		swords := handCard(s.seat, game.Card{Name: "Swords to Plowshares", TypeLine: "Instant", ManaCost: "{W}", OracleID: oracleSwordsAW})
		n := 7
		if over {
			n = 8
		}
		padHand(s.seat, n)
		givePriority(s.g, s.seat)
		if over {
			out = append(out, frameOf(t, s.g, s.seat, "own_end_step_over_hand_size",
				"the seat's own end step, stack empty; the seat holds Swords to Plowshares and seven Islands (eight cards, maximum seven) and a Plains",
				declared{swords: {verdict(true), "a cast from a hand over the maximum hand size at the seat's own empty end step answers the cleanup discard (#7048)"}},
				true, "a matched answer with the stack empty holds in any window (rule 7)"))
			continue
		}
		out = append(out, frameOf(t, s.g, s.seat, "own_end_step_at_hand_size",
			"the seat's own end step, stack empty; the seat holds Swords to Plowshares and six Islands (seven cards, maximum seven) and a Plains",
			declared{swords: {nil, "Swords to Plowshares declares remove: classed as before"}},
			false, "the seat's own end step is not a stop at the default settings, and nothing is matched"))
	}
	// #7052: the seat's own trigger on top that does nothing to its
	// source. A Lightning Bolt aimed at that source is the same play after
	// the trigger resolves, so it keeps its verdict and the own-stack
	// carve-out passes. Only a trigger that sacrifices its source
	// (cumulative upkeep, echo, fading, vanishing) holds for it.
	{
		tb := newTable3376(t, "krakenhavoc")
		g, me := tb.g, tb.claude
		drainer := battlefieldCard(g, me, creature("Your Drainer", "{2}{B}", 4, 5))
		bolt := handCard(me, game.Card{Name: "Lightning Bolt", TypeLine: "Instant", ManaCost: "{R}", OracleID: oracleLightningBolt})
		lands(g, me, "Mountain", "Mountain", 1)
		advanceTo(t, g, game.StepPrecombatMain)
		pushAbilityAW(g, me, drainer, game.StackItemTriggered, "Your Drainer — you gain 2 life", nil)
		givePriority(g, me)
		out = append(out, frameOf(t, g, me, "own_trigger_source_left_alone",
			"the seat's own creature's life-gain trigger alone on the stack; the seat holds Lightning Bolt and a Mountain",
			declared{bolt: {nil, "the trigger does nothing to its source, so a bolt aimed at it is the same play after it resolves: classed as before (#7052)"}},
			false, "an own-stack window passes: the top is the seat's trigger, and nothing is matched (#323, #7052)"))
	}
	// #7547: #7048's window with a foretell card in the over-size hand.
	// Foretelling exiles it to be cast later, so the cleanup discard cannot
	// take it: the special action matches. At seven cards it carries no
	// verdict and is #2861's "special", off by default.
	for _, over := range []bool{true, false} {
		s := newSmall("Claude")
		clearHand(s.seat)
		lands(s.g, s.seat, "Island", "Island", 2)
		advanceTo(t, s.g, game.StepEnd)
		foretell := handCard(s.seat, handSizeSpecialCard("Hand Size Foretell", "Instant", oracleHandSizeForetell))
		n := 7
		if over {
			n = 8
		}
		padHand(s.seat, n)
		givePriority(s.g, s.seat)
		if over {
			out = append(out, frameOf(t, s.g, s.seat, "own_end_step_over_hand_size_foretell",
				"the seat's own end step, stack empty; the seat holds a card with foretell it can't pay to cast and seven Islands (eight cards, maximum seven) and two Islands on the battlefield",
				declared{foretell: {verdict(true), "foretelling a card from a hand over the maximum hand size at the seat's own empty end step answers the cleanup discard (#7547)"}},
				true, "a matched answer with the stack empty holds in any window (rule 7)"))
			continue
		}
		out = append(out, frameOf(t, s.g, s.seat, "own_end_step_at_hand_size_foretell",
			"the seat's own end step, stack empty; the seat holds a card with foretell it can't pay to cast and six Islands (seven cards, maximum seven) and two Islands on the battlefield",
			declared{foretell: {nil, "the hand is at its maximum, so foretelling answers nothing now: classed as before (#2861)"}},
			false, "the seat's own end step is not a stop at the default settings, and nothing is matched"))
	}
	// #7543: #7048's window with a cycler in the over-size hand. Cycling
	// discards the card itself, so the card the cleanup discard could take
	// becomes a new one; the activation matches.
	{
		s := newSmall("Claude")
		clearHand(s.seat)
		lands(s.g, s.seat, "Island", "Island", 1)
		advanceTo(t, s.g, game.StepEnd)
		cycler := handCard(s.seat, game.Card{Name: "Hand Size Cycler", TypeLine: "Instant", ManaCost: "{2}{U}", OracleID: oracleHandSizeCycler})
		padHand(s.seat, 8)
		givePriority(s.g, s.seat)
		out = append(out, frameOf(t, s.g, s.seat, "own_end_step_over_hand_size_cycling",
			"the seat's own end step, stack empty; the seat holds a card with cycling {1} and seven Islands (eight cards, maximum seven) and an Island",
			declared{cycler: {verdict(true), "an ability activated from a hand over the maximum hand size at the seat's own empty end step that discards its own card answers the cleanup discard (#7543)"}},
			true, "a matched answer with the stack empty holds in any window (rule 7)"))
	}
	// #7590: the seat's own empty upkeep with an opponent's Sheoldred, the
	// Apocalypse on the battlefield. Its row fires on the seat's draw in
	// the next step (CR 504.1), so Swords to Plowshares aimed at it, which
	// declares remove and carries no verdict anywhere else, matches.
	{
		tb := newTable3376(t, "Claude")
		g, me := tb.g, tb.claude
		battlefieldCard(g, tb.by["krakenhavoc"], sheoldredAW())
		lands(g, me, "Plains", "Plains", 1)
		swords := handCard(me, game.Card{Name: "Swords to Plowshares", TypeLine: "Instant", ManaCost: "{W}", OracleID: oracleSwordsAW})
		givePriority(g, me)
		out = append(out, frameOf(t, g, me, "own_upkeep_removal_at_draw_punisher",
			"the seat's own upkeep, stack empty; an opponent controls Sheoldred, the Apocalypse; the seat holds Swords to Plowshares and a Plains",
			declared{swords: {verdict(true), "removal aimed at an opponent's permanent whose row fires on the seat's draw, in the seat's own upkeep (#7590)"}},
			true, "a matched answer with the stack empty holds in any window (rule 7)"))
	}
	// #7701: an opponent's removal ability that targets reaches only its
	// target. Yawgmoth, Thran Physician's -1/-1 counter aimed at another
	// player's creature takes nothing of the seat's, so Selfless Spirit's
	// sacrifice answers nothing and the window passes; aimed at the seat's
	// creature it is a threat, and the spirit holds the stop.
	for _, victim := range []string{"yours", "another player's"} {
		s := newSmall("krakenhavoc")
		spirit := battlefieldCard(s.g, s.seat, game.Card{Name: "Selfless Spirit", TypeLine: "Creature — Spirit Cleric",
			ManaCost: "{1}{W}", OracleID: oracleSelflessSpiritT, Power: 2, Toughness: 1})
		yawgmoth := game.Card{Name: "Yawgmoth, Thran Physician", TypeLine: "Legendary Creature — Human Cleric",
			ManaCost: "{2}{B}{B}", OracleID: oracleYawgmothAW, Power: 2, Toughness: 4}
		src := battlefieldCard(s.g, s.active, yawgmoth)
		advanceTo(t, s.g, game.StepPrecombatMain)
		target, name, matches := s.bear, "opponent_removal_ability_on_your_creature", true
		if victim != "yours" {
			target, name, matches = s.otherBear, "opponent_removal_ability_on_other_creature", false
		}
		ref, label := activatedRefAW(t, yawgmoth, "Put a -1/-1 counter")
		pushAbilityAW(s.g, s.active, src, game.StackItemActivated, label, ref, game.TargetRef{Kind: game.TargetCard, ID: target})
		givePriority(s.g, s.seat)
		why := "a removal ability that targets reaches only its target, and it targets nothing of the seat's (#7701)"
		verdictWhy := "nothing the seat holds answers the opponent's item; before #7701 the ability read as an edict that reaches every seat"
		if matches {
			why = "an opponent's ability puts a -1/-1 counter on a creature of the seat's, which indestructible answers"
			verdictWhy = "a matched answer to an opponent's item is a response (rule 6)"
		}
		out = append(out, frameOf(t, s.g, s.seat, name,
			"an opponent's Yawgmoth, Thran Physician activation aimed at "+victim+" creature; the seat holds Selfless Spirit, a row that declares survive",
			declared{spirit: {verdict(matches), why}}, matches, verdictWhy))
	}
	// #7704: indestructible saves nothing from an exile sweep. An
	// opponent's Farewell exiling creatures holds no stop for Selfless
	// Spirit; Damnation, which destroys, does.
	for _, exile := range []bool{true, false} {
		s := newSmall("krakenhavoc")
		spirit := battlefieldCard(s.g, s.seat, game.Card{Name: "Selfless Spirit", TypeLine: "Creature — Spirit Cleric",
			ManaCost: "{1}{W}", OracleID: oracleSelflessSpiritT, Power: 2, Toughness: 1})
		advanceTo(t, s.g, game.StepPrecombatMain)
		name, why, verdictWhy := "opponent_destroy_sweep_survive_row",
			"an opponent's Damnation destroys every creature, which indestructible answers",
			"a matched answer to an opponent's item is a response (rule 6)"
		if exile {
			id := pushSpellAW(s.g, s.active, game.Card{Name: "Farewell", TypeLine: "Sorcery", ManaCost: "{4}{W}{W}", OracleID: oracleFarewellSS})
			s.g.WithWriteLock(func() { s.g.StackMeta[id].Modes = []int{1} })
			name, why, verdictWhy = "opponent_exile_sweep_survive_row",
				"indestructible saves nothing from an exile, so a sweep that only exiles leaves survive unmatched (#7704)",
				"nothing the seat holds answers the opponent's item; before #7704 every sweep matched survive"
		} else {
			pushSpellAW(s.g, s.active, game.Card{Name: "Damnation", TypeLine: "Sorcery", ManaCost: "{2}{B}{B}", OracleID: oracleDamnationSS})
		}
		givePriority(s.g, s.seat)
		out = append(out, frameOf(t, s.g, s.seat, name,
			"an opponent's "+map[bool]string{true: "Farewell exiling all creatures", false: "Damnation"}[exile]+" on the stack; the seat holds Selfless Spirit, a row that declares survive, and a creature",
			declared{spirit: {verdict(!exile), why}}, !exile, verdictWhy))
	}
	// #7542 (ADR 0009's amendment of 2026-12-23): the end step before the
	// seat's own turn is the last chance to use a {T} ability before the
	// permanent untaps. Thermo-Alchemist's ping holds there and at no other
	// opponent's end step; Mind Stone's draw gives up the Stone, and never
	// does.
	for _, tc := range []struct {
		name, active, note string
		stone, stop        bool
		why, stopWhy       string
	}{
		{"last_end_step_tap_ability", "Bot 1", "the end step of the player whose turn comes just before the seat's, stack empty; the seat holds an untapped Thermo-Alchemist",
			false, true, "an untargeted {T} ability with no other cost is lost at this end step (#7542)", "a matched answer at an opponent's end step holds (rule 7, #7542)"},
		{"earlier_end_step_tap_ability", "Slysloth", "the end step of the player two turns before the seat's, stack empty; the seat holds an untapped Thermo-Alchemist",
			false, false, "a value ability has no verdict at any earlier end step (#2853)", "nothing the seat holds is a response, and the ping can wait"},
		{"last_end_step_sacrifice_ability", "Bot 1", "the end step of the player whose turn comes just before the seat's, stack empty; the seat holds Mind Stone and an Island",
			true, false, "Mind Stone's draw sacrifices the Stone: a value ability, classed as before (#2853)", "nothing the seat holds is a response"},
	} {
		s := newSmall(tc.active)
		var row uuid.UUID
		want := verdict(true)
		if tc.stone {
			lands(s.g, s.seat, "Island", "Island", 1)
			row = battlefieldCard(s.g, s.seat, mindStone)
		} else {
			row = battlefieldCard(s.g, s.seat, thermoAlchemist)
		}
		if !tc.stop {
			want = nil
		}
		advanceTo(t, s.g, game.StepEnd)
		givePriority(s.g, s.seat)
		out = append(out, frameOf(t, s.g, s.seat, tc.name, tc.note, declared{row: {want, tc.why}}, tc.stop, tc.stopWhy))
	}
	// #7702 (ADR 0009's amendment of 2026-12-24): an unblocked attacker's
	// damage is stopped by protection on the player, not by hexproof on
	// what they control.
	for _, tc := range []struct {
		name, note, text, why string
		card                  game.Card
		inHand, stop          bool
		stopWhy               string
	}{
		{"opponent_unblocked_attacker_permanent_protect", "the seat holds Heroic Intervention", "Permanents you control gain hexproof and indestructible until end of turn.",
			"it protects only permanents, and an unblocked attacker damages the player (#7702)",
			game.Card{Name: "Heroic Intervention", TypeLine: "Instant", ManaCost: "{1}{G}", OracleID: oracleHeroicIntervPP}, true, false, "nothing the seat holds stops the damage"},
		{"opponent_unblocked_attacker_player_protect", "the seat controls The Stasis Coffin", "{2}, {T}, Exile The Stasis Coffin: You gain protection from everything until your next turn.",
			"protection on the player prevents the damage (CR 702.16e)",
			game.Card{Name: "The Stasis Coffin", TypeLine: "Legendary Artifact", ManaCost: "{3}", OracleID: oracleStasisCoffinPP}, false, true, "a matched answer in the declare blockers step"},
	} {
		s := newSmall("krakenhavoc")
		prev := game.OracleRulesText
		game.OracleRulesText = func(id string) (string, bool) { return tc.text, id == tc.card.OracleID }
		lands(s.g, s.seat, "Forest", "Forest", 2)
		var row uuid.UUID
		if tc.inHand {
			row = handCard(s.seat, tc.card)
		} else {
			row = battlefieldCard(s.g, s.seat, tc.card)
		}
		a := battlefieldCard(s.g, s.active, creature("Attacker", "{1}{G}", 2, 2))
		advanceTo(t, s.g, game.StepDeclareAttackers)
		if err := s.g.DeclareAttacker(a, s.seat.ID); err != nil {
			t.Fatalf("DeclareAttacker: %v", err)
		}
		advanceTo(t, s.g, game.StepDeclareBlockers)
		if err := s.g.FinishBlocks(s.seat.ID); err != nil {
			t.Fatalf("FinishBlocks: %v", err)
		}
		givePriority(s.g, s.seat)
		out = append(out, frameOf(t, s.g, s.seat, tc.name, "an opponent's unblocked attacker at the seat in declare blockers; "+tc.note,
			declared{row: {verdict(tc.stop), tc.why}}, tc.stop, tc.stopWhy))
		game.OracleRulesText = prev
	}
	// #7751, #7759 and #7758 (the same amendment). Loyalty 2 leaves each
	// Teferi only its +1.
	masterOfTime, hero := masterOfTimeLW, heroLW
	for _, tc := range []struct {
		name, active, note string
		card               game.Card
		emblem, spell      bool
		step               game.Step
		want               *bool
		why                string
		stop               bool
		stopWhy            string
	}{
		{"opponent_end_step_instant_loyalty", "krakenhavoc", "an opponent's empty end step; the seat controls Teferi, Master of Time, unused this turn", masterOfTime, false, false,
			game.StepEnd, verdict(true), "the activation is lost when this turn ends (#7751)", true, "a matched answer at an opponent's end step holds"},
		{"opponent_upkeep_instant_loyalty", "krakenhavoc", "an opponent's upkeep; the seat controls Teferi, Master of Time", masterOfTime, false, false,
			game.StepUpkeep, nil, "a value ability that can wait for the end step (#7751)", false, "nothing the seat holds is a response"},
		{"opponent_end_step_granted_loyalty", "krakenhavoc", "an opponent's empty end step; the seat controls Teferi, Hero of Dominaria and Teferi, Temporal Archmage's emblem", hero, true, false,
			game.StepEnd, verdict(true), "the activation is lost when this turn ends (#7759)", true, "a matched answer at an opponent's end step holds"},
		{"opponent_upkeep_granted_loyalty", "krakenhavoc", "an opponent's upkeep; the seat controls Teferi, Hero of Dominaria and Teferi, Temporal Archmage's emblem", hero, true, false,
			game.StepUpkeep, nil, "an untargeted loyalty row a grant opens is a value ability (#7759)", false, "nothing the seat holds is a response; before #7759 the undeclared row stopped the seat"},
		{"last_end_step_player_tap", "Bot 1", "the end step of the player whose turn comes just before the seat's, stack empty; the seat controls Loran of the Third Path", loranPT, false, false,
			game.StepEnd, verdict(true), "a {T} row whose every target is a player is lost at this end step (#7758)", true, "a matched answer at an opponent's end step holds"},
		{"earlier_end_step_player_tap", "Slysloth", "the end step of the player two turns before the seat's, stack empty; the seat controls Loran of the Third Path", loranPT, false, false,
			game.StepEnd, verdict(false), "the draw can wait for the end step just before the seat's turn (#7758)", false, "nothing the seat holds is a response"},
		{"opponent_spell_player_tap", "krakenhavoc", "an opponent's Opt on the stack; the seat controls Loran of the Third Path", loranPT, false, true,
			game.StepPrecombatMain, verdict(false), "a draw answers nothing (#7758)", false, "nothing the seat holds answers the spell; before #7758 the player target stopped the seat"},
		{"opponent_spell_player_tap_graveyard", "krakenhavoc", "an opponent's Opt on the stack; the seat controls Relic of Progenitus", relicPT, false, true,
			game.StepPrecombatMain, verdict(true), "the row targets a player but declares graveyard, which an opponent's spell matches", true, "a matched answer to an opponent's spell"},
	} {
		s := newSmall(tc.active)
		card := tc.card
		if card.Counters != nil {
			card.Counters = map[string]int{game.CounterLoyalty: 2}
		}
		row := battlefieldCard(s.g, s.seat, card)
		if tc.emblem {
			giveArchmageEmblem(t, s.g, s.seat)
		}
		advanceTo(t, s.g, tc.step)
		if tc.spell {
			pushSpellAW(s.g, s.active, game.Card{Name: "Opt", TypeLine: "Instant", ManaCost: "{U}", OracleID: oracleOptVO})
		}
		givePriority(s.g, s.seat)
		out = append(out, frameOf(t, s.g, s.seat, tc.name, tc.note, declared{row: {tc.want, tc.why}}, tc.stop, tc.stopWhy))
	}

	// #7859 (the owner's decision of 2026-12-24): the seat's own trigger
	// on top of an opponent's item is read like an all-own stack. An
	// opponent casts Divination, and the seat's Rhystic Study triggers
	// above it: Counterspell waits, because Divination can't resolve until
	// everyone has passed with it on top. The second frame is the same game
	// after the table passed and the trigger resolved.
	{
		s := newSmall("krakenhavoc")
		cs := counterspellAndIslands(s.g, s.seat)
		battlefieldCard(s.g, s.seat, rhysticStudyCard)
		castDivination(t, s.g, s.active)
		givePriority(s.g, s.seat)
		out = append(out, frameOf(t, s.g, s.seat, "own_trigger_over_opponent_spell",
			"an opponent's Divination under the seat's own Rhystic Study trigger; the seat holds Counterspell and two Islands",
			declared{cs: {verdict(false), "Counterspell answers Divination, not the trigger, and Divination waits under the seat's own trigger (#7992)"}},
			false, "the seat's own trigger on top passes, as an all-own stack does: Divination stops the seat once it is on top (#7859)"))
		resolveRhystic(t, s.g, s.active, s.seat)
		out = append(out, frameOf(t, s.g, s.seat, "own_trigger_resolved_opponent_spell_on_top",
			"the same game once the Rhystic Study trigger has resolved: the opponent's Divination is on top",
			declared{cs: {nil, "Counterspell declares remove: classed as before"}},
			true, "an opponent's spell on top and a counterspell held: a response (rule 6)"))
	}
	// #7906, #7992: Counterspell's only target is the opponent's spell at
	// the bottom, under the seat's own items or an opponent's harmless one,
	// so it waits until that spell is on top.
	waits := "Counterspell's only target is the opponent's spell below, under the seat's own items and harmless ones: it waits until that spell is on top (#7906, #7992)"
	for _, tc := range []struct {
		name, note string
		push       func(s *small, src uuid.UUID)
		stop       bool
		why        string
	}{
		{"two_own_triggers_over_opponent_spell", "two of the seat's own triggers above an opponent's spell",
			func(s *small, src uuid.UUID) {
				pushAbilityAW(s.g, s.seat, src, game.StackItemTriggered, "your trigger", nil)
				pushAbilityAW(s.g, s.seat, src, game.StackItemTriggered, "your trigger", nil)
			}, false, "each of the seat's own triggers resolves before the opponent's spell is on top (#7859)"},
		{"opponent_trigger_over_own_trigger", "an opponent's harmless trigger above the seat's own trigger above an opponent's spell",
			func(s *small, src uuid.UUID) {
				pushAbilityAW(s.g, s.seat, src, game.StackItemTriggered, "your trigger", nil)
				theirs := battlefieldCard(s.g, s.active, game.Card{Name: "Their Source", TypeLine: "Artifact"})
				pushAbilityAW(s.g, s.active, theirs, game.StackItemTriggered, "their trigger", nil)
			}, false, "the counter waits for the spell, and nothing else held answers anything (#7906, #7992)"},
		{"own_activation_over_opponent_spell", "the seat's own activated ability above an opponent's spell",
			func(s *small, src uuid.UUID) {
				pushAbilityAW(s.g, s.seat, src, game.StackItemActivated, "your ability", nil)
			}, false, "the seat's own ability resolves first and the spell gives another window once it is on top (#7992)"},
	} {
		s := newSmall("krakenhavoc")
		cs := counterspellAndIslands(s.g, s.seat)
		src := battlefieldCard(s.g, s.seat, game.Card{Name: "Your Source", TypeLine: "Artifact"})
		advanceTo(t, s.g, game.StepPrecombatMain)
		pushSpellAW(s.g, s.active, game.Card{Name: "Divination", TypeLine: "Sorcery", ManaCost: "{2}{U}"})
		tc.push(s, src)
		givePriority(s.g, s.seat)
		out = append(out, frameOf(t, s.g, s.seat, tc.name, tc.note+"; the seat holds Counterspell and two Islands",
			declared{cs: {verdict(false), waits}}, tc.stop, tc.why))
	}
	// A move that answers the trigger itself still stops (#6523).
	{
		s := newSmall("krakenhavoc")
		res := battlefieldCard(s.g, s.seat, game.Card{Name: "Strionic Resonator", TypeLine: "Artifact", OracleID: oracleStrionicResonatorOT})
		lands(s.g, s.seat, "Island", "Island", 2)
		src := battlefieldCard(s.g, s.seat, game.Card{Name: "Your Source", TypeLine: "Artifact"})
		advanceTo(t, s.g, game.StepPrecombatMain)
		pushSpellAW(s.g, s.active, game.Card{Name: "Divination", TypeLine: "Sorcery", ManaCost: "{2}{U}"})
		trig := pushAbilityAW(s.g, s.seat, src, game.StackItemTriggered, "your trigger", nil)
		// A fixed ID, as for #6523's frames above.
		s.g.WithWriteLock(func() {
			item := s.g.StackMeta[trig]
			delete(s.g.StackMeta, trig)
			item.ID = uuid.MustParse("00000000-0000-4000-8000-000000007859")
			s.g.StackMeta[item.ID] = item
		})
		givePriority(s.g, s.seat)
		out = append(out, frameOf(t, s.g, s.seat, "own_trigger_over_opponent_spell_strionic_resonator",
			"an opponent's spell under the seat's own trigger; the seat holds Strionic Resonator and {2}",
			declared{res: {verdict(true), "the Resonator targets the seat's own trigger on top of the stack, which it answers (#6523)"}},
			true, "a matched answer to the seat's own trigger holds with an opponent's item below too (rule 6, #6523, #7859)"))
	}
	// #7816: a value instant with attackers declared and the stack empty.
	// In the seat's own combat its postcombat main phase is still to come,
	// so the step passes; in an opponent's it stops as before (#2877).
	for _, own := range []bool{true, false} {
		active, name, whose := "krakenhavoc", "opponent_attack_value_instant", "an opponent's"
		want := struct {
			v   *bool
			why string
		}{nil, "declared exactly value: value_only, and no verdict outside the seat's own combat (#2877)"}
		why := "a value instant is an instant like any other in an opponent's combat, a key window (#2877)"
		if own {
			active, name, whose = "Claude", "own_attack_value_instant", "the seat's own"
			want.v, want.why = verdict(false), "a value cast in the seat's own combat waits for its postcombat main phase (#7816)"
			why = "nothing the seat holds answers anything, and its next main phase stops anyway (#7816)"
		}
		s := newSmall(active)
		clearHand(s.seat)
		lands(s.g, s.seat, "Island", "Island", 1)
		brainstorm := handCard(s.seat, brainstormOC)
		attacker := s.bear
		if !own {
			attacker = battlefieldCard(s.g, s.active, creature("Active Bear", "{1}{G}", 2, 2))
		}
		advanceTo(t, s.g, game.StepDeclareAttackers)
		if err := s.g.DeclareAttacker(attacker, s.other.ID); err != nil {
			t.Fatalf("DeclareAttacker: %v", err)
		}
		advanceTo(t, s.g, game.StepDeclareBlockers)
		givePriority(s.g, s.seat)
		out = append(out, frameOf(t, s.g, s.seat, name,
			whose+" declare blockers step with an unblocked attacker, the stack empty; the seat holds Brainstorm and an Island",
			declared{brainstorm: want}, !own, why))
	}
	// #7991: the seat's own declare attackers step with nothing attacking
	// (its creature is tapped, so no attack is offered) and the stack
	// empty. Lightning Bolt's cast has no verdict of its own, so it carries
	// false: the postcombat main phase comes next (CR 508.8), and the
	// ticked step reads nothing to play.
	{
		s := newSmall("Claude")
		clearHand(s.seat)
		lands(s.g, s.seat, "Mountain", "Mountain", 1)
		bolt := handCard(s.seat, game.Card{Name: "Lightning Bolt", TypeLine: "Instant", ManaCost: "{R}", OracleID: oracleLightningBolt})
		s.g.WithWriteLock(func() {
			for i := range s.g.Battlefield.Cards {
				if s.g.Battlefield.Cards[i].InstanceID == s.bear {
					s.g.Battlefield.Cards[i].Tapped = true
				}
			}
		})
		advanceTo(t, s.g, game.StepDeclareAttackers)
		givePriority(s.g, s.seat)
		out = append(out, frameOf(t, s.g, s.seat, "own_declare_attackers_nothing_attacking",
			"the seat's own declare attackers step with no creature attacking (its only one tapped) and the stack empty; the seat holds Lightning Bolt and a Mountain",
			declared{bolt: {verdict(false), "a cast with no verdict in the seat's own declare attackers step with nothing attacking answers nothing: its postcombat main phase comes next (#7991)"}},
			false, "nothing the seat holds answers anything, so the ticked step has nothing to play (rule 8, #7991)"))
	}
	// #7906: an opponent's spell under that opponent's trigger that
	// threatens nothing. Counterspell, which can target only the spell,
	// waits until the spell is on top; with the spell on top it stops.
	for _, buried := range []bool{true, false} {
		s := newSmall("krakenhavoc")
		cs := counterspellAndIslands(s.g, s.seat)
		theirs := battlefieldCard(s.g, s.active, game.Card{Name: "Their Source", TypeLine: "Artifact"})
		advanceTo(t, s.g, game.StepPrecombatMain)
		name, note := "counterspell_under_harmless_trigger", "an opponent's Divination under that opponent's trigger that threatens nothing"
		want := struct {
			v   *bool
			why string
		}{verdict(false), "Counterspell's only target is under a harmless item of an opponent's: it waits until that spell is on top (#7906)"}
		stop, why := false, "nothing the seat holds answers anything now: the spell gives another window once it is on top (CR 117.4, #7906)"
		if !buried {
			pushAbilityAW(s.g, s.active, theirs, game.StackItemTriggered, "their trigger", nil)
		}
		pushSpellAW(s.g, s.active, game.Card{Name: "Divination", TypeLine: "Sorcery", ManaCost: "{2}{U}"})
		if buried {
			pushAbilityAW(s.g, s.active, theirs, game.StackItemTriggered, "their trigger", nil)
		} else {
			name, note = "counterspell_over_harmless_trigger", "an opponent's Divination on top, over that opponent's trigger that threatens nothing"
			want.v, want.why = nil, "Counterspell declares remove: classed as before"
			stop, why = true, "the spell is on top, so the counter that can target it stops as before (rule 6)"
		}
		givePriority(s.g, s.seat)
		out = append(out, frameOf(t, s.g, s.seat, name, note+"; the seat holds Counterspell and two Islands",
			declared{cs: want}, stop, why))
	}
	// #7992's own frame, with Ian's caveat: the seat's Swords to Plowshares
	// on top of an opponent's spell. Counterspell held waits for the spell
	// (pass). Lightning Bolt held is a follow-up the seat could put on top
	// of its own now, so it stops.
	for _, follow := range []bool{false, true} {
		s := newSmall("krakenhavoc")
		clearHand(s.seat)
		advanceTo(t, s.g, game.StepPrecombatMain)
		pushSpellAW(s.g, s.active, game.Card{Name: "Divination", TypeLine: "Sorcery", ManaCost: "{2}{U}"})
		pushSpellAW(s.g, s.seat, game.Card{Name: "Swords to Plowshares", TypeLine: "Instant", ManaCost: "{W}"},
			game.TargetRef{Kind: game.TargetCard, ID: s.otherBear})
		name, note := "own_spell_over_opponent_spell_counter", "the seat's Swords to Plowshares above an opponent's Divination; the seat holds Counterspell and two Islands"
		var held uuid.UUID
		want := struct {
			v   *bool
			why string
		}{verdict(false), "Counterspell's only target is the opponent's spell under the seat's own: it waits until that spell is on top (#7992)"}
		stop, why := false, "the seat's own spell resolves first, and the spell below gives another window once it is on top (CR 117.4, #7992)"
		if follow {
			lands(s.g, s.seat, "Mountain", "Mountain", 1)
			held = handCard(s.seat, game.Card{Name: "Lightning Bolt", TypeLine: "Instant", ManaCost: "{R}", OracleID: oracleLightningBolt})
			name, note = "own_spell_over_opponent_spell_follow_up", "the seat's Swords to Plowshares above an opponent's Divination; the seat holds Lightning Bolt and a Mountain"
			want.v, want.why = nil, "Lightning Bolt aims at a creature or a player, not at the spell below: a follow-up, classed as before"
			stop, why = true, "a follow-up the seat could put on top of its own spell now keeps the stop (Ian's caveat on #7992, rule 6)"
		} else {
			held = counterspellAndIslands(s.g, s.seat)
		}
		givePriority(s.g, s.seat)
		out = append(out, frameOf(t, s.g, s.seat, name, note, declared{held: want}, stop, why))
	}
	// #8108: a face-down creature's turn-face-up in the same step reads
	// #7991's verdict, as a cast does.
	{
		s := newSmall("Claude")
		clearHand(s.seat)
		lands(s.g, s.seat, "Mountain", "Mountain", 1)
		withMorphCast(t, "{R}")
		down := battlefieldCard(s.g, s.seat, morphCreature())
		s.g.WithWriteLock(func() {
			for i := range s.g.Battlefield.Cards {
				switch s.g.Battlefield.Cards[i].InstanceID {
				case s.bear:
					s.g.Battlefield.Cards[i].Tapped = true
				case down:
					// Tapped too, so nothing can attack and no
					// declaration is on offer (#7991's frame).
					s.g.Battlefield.Cards[i].SetFaceDown(game.FaceDownMorphed)
					s.g.Battlefield.Cards[i].Tapped = true
				}
			}
		})
		advanceTo(t, s.g, game.StepPrecombatMain)
		s.g.WithWriteLock(func() {
			s.g.Turn.Step, s.g.Turn.Phase = game.StepDeclareAttackers, game.PhaseOf(game.StepDeclareAttackers)
		})
		givePriority(s.g, s.seat)
		out = append(out, frameOf(t, s.g, s.seat, "own_declare_attackers_nothing_attacking_turn_face_up",
			"the seat's own declare attackers step with no creature attacking (both tapped) and the stack empty; the seat can turn its tapped face-down creature face up for {R}",
			declared{down: {verdict(false), "a special action with no verdict in the seat's own declare attackers step with nothing attacking answers nothing (#7991, #8108)"}},
			false, "turning face up waits for the postcombat main phase: the ticked step has nothing to play (rule 8, #8108)"))
	}
	// #8109: the seat's own declare blockers step after its only attacker
	// left combat. Attackers were declared, so the step happens (CR
	// 508.8), with nothing attacking (CR 506.4).
	{
		s := newSmall("Claude")
		clearHand(s.seat)
		lands(s.g, s.seat, "Mountain", "Mountain", 1)
		bolt := handCard(s.seat, game.Card{Name: "Lightning Bolt", TypeLine: "Instant", ManaCost: "{R}", OracleID: oracleLightningBolt})
		advanceTo(t, s.g, game.StepDeclareAttackers)
		if err := s.g.DeclareAttacker(s.bear, s.other.ID); err != nil {
			t.Fatalf("DeclareAttacker: %v", err)
		}
		if err := s.g.PassPriority(); err != nil {
			t.Fatalf("PassPriority: %v", err)
		}
		var err error
		s.g.WithWriteLock(func() { err = s.g.ExileCardForEffect(s.bear) })
		if err != nil {
			t.Fatalf("exile the attacker: %v", err)
		}
		advanceTo(t, s.g, game.StepDeclareBlockers)
		givePriority(s.g, s.seat)
		out = append(out, frameOf(t, s.g, s.seat, "own_declare_blockers_every_attacker_left",
			"the seat's own declare blockers step after its only attacker was exiled in the declare attackers step, the stack empty; the seat holds Lightning Bolt and a Mountain",
			declared{bolt: {verdict(false), "a cast with no verdict in the seat's own declare blockers step with nothing attacking answers nothing: its postcombat main phase comes next (#8109)"}},
			false, "nothing is attacking, so nothing the seat holds answers anything and the ticked step has nothing to play (rule 8, #8109)"))
	}
	{
		s := newSmall("krakenhavoc")
		row := firstStrike(s, game.StepFirstStrikeDamage, "first strike")
		out = append(out, frameOf(t, s.g, s.seat, "first_strike_step_your_blocker_survive_done",
			"an opponent's first striker (no double strike) is blocked by the seat's creature, which survived; the first-strike damage step, the stack empty; the seat holds a survive row",
			declared{row: {verdict(false), "nothing the seat's blocker fights deals regular combat damage, so the combat can do nothing more to it (#8347, CR 510.4)"}},
			false, "nothing the seat holds matches"))
	}
	// #8258: a row that only taps a creature stops the table before attacks
	// on an opponent's turn and before blocks on the seat's own, and
	// nowhere else. Shacklegeist taps a creature the seat doesn't control;
	// one such creature is on the board, so its moves share a verdict.
	tapRow := func(s *small) uuid.UUID {
		clearHand(s.seat)
		battlefieldCard(s.g, s.seat, game.Card{
			Name: "Seat Spirit", TypeLine: "Creature — Spirit", ManaCost: "{W}", Power: 1, Toughness: 1,
		})
		return battlefieldCard(s.g, s.seat, game.Card{
			Name: "Shacklegeist", TypeLine: "Creature — Spirit", ManaCost: "{1}{U}", Power: 2, Toughness: 2,
			OracleID: "7a1e4880-9abb-4018-84bd-91b5ec702c51", Keywords: []string{"flying"},
		})
	}
	for _, c := range []struct {
		frame, note string
		step        game.Step
		ability     bool
		attack      bool
		stop        bool
		moveWhy     string
		why         string
	}{
		{"opponent_beginning_of_combat_tap_creature",
			"an opponent's beginning of combat, the stack empty; they control an untapped creature and the seat holds Shacklegeist's tap row",
			game.StepBeginCombat, false, false, true,
			"tapping the creature now keeps it from being declared as an attacker (#8258, CR 508.1a)",
			"a matched answer with the stack empty holds in any window (rule 7)"},
		{"opponent_harmless_ability_tap_creature",
			"an opponent's activated ability that aims at nothing is on the stack in their first main phase; the seat holds Shacklegeist's tap row",
			game.StepPrecombatMain, true, false, false,
			"the tap answers nothing outside the window before attacks (#8258)",
			"nothing the seat holds matches"},
		{"opponent_attackers_declared_tap_creature",
			"an opponent's declare attackers step after their creature attacked the seat; the seat holds Shacklegeist's tap row",
			game.StepDeclareAttackers, false, true, false,
			"tapping a creature already declared as an attacker does nothing to the combat (#8258)",
			"nothing the seat holds matches"},
		{"opponent_end_step_tap_creature",
			"an opponent's end step, the stack empty; the seat holds Shacklegeist's tap row",
			game.StepEnd, false, false, false,
			"the tap answers nothing once the combat is over (#8258)",
			"nothing the seat holds matches"},
	} {
		s := newSmall("krakenhavoc")
		row := tapRow(s)
		s.g.WithWriteLock(func() {
			for i := range s.g.Battlefield.Cards {
				if b := &s.g.Battlefield.Cards[i]; b.InstanceID == s.otherBear {
					b.Owner, b.Controller = s.active.ID, s.active.ID
				}
			}
		})
		advanceTo(t, s.g, c.step)
		if c.attack {
			if err := s.g.DeclareAttacker(s.otherBear, s.seat.ID); err != nil {
				t.Fatalf("DeclareAttacker: %v", err)
			}
		}
		if c.ability {
			pushAbilityAW(s.g, s.active, s.otherBear, game.StackItemActivated, "Scry 1.", nil)
		}
		givePriority(s.g, s.seat)
		out = append(out, frameOf(t, s.g, s.seat, c.frame, c.note,
			declared{row: {verdict(c.stop), c.moveWhy}}, c.stop, c.why))
	}
	{
		s := newSmall("Claude")
		row := tapRow(s)
		// The Spirits came in this turn, so no attack is still on offer
		// once the bear attacks: the frame is a priority window.
		s.g.WithWriteLock(func() {
			for i := range s.g.Battlefield.Cards {
				if c := &s.g.Battlefield.Cards[i]; c.Controller == s.seat.ID && c.InstanceID != s.bear {
					c.SummonedThisTurn = true
				}
			}
		})
		advanceTo(t, s.g, game.StepDeclareAttackers)
		if err := s.g.DeclareAttacker(s.bear, s.other.ID); err != nil {
			t.Fatalf("DeclareAttacker: %v", err)
		}
		givePriority(s.g, s.seat)
		out = append(out, frameOf(t, s.g, s.seat, "own_declare_attackers_tap_a_blocker",
			"the seat attacked a player with one untapped creature, the stack empty; the seat holds Shacklegeist's tap row",
			declared{row: {verdict(true), "tapping the creature now keeps it from being declared as a blocker (#8258, CR 509.1a)"}},
			true, "a matched answer with the stack empty holds in any window (rule 7)"))
	}
	// A Two-Headed Giant team's turn is both teammates' (CR 805.4a, ADR
	// 0248 §7): the wire's active_seat names the first and the viewer here
	// is the second, on their own turn.
	for _, c := range []struct {
		frame, note string
		step        game.Step
		stop        bool
		v           *bool
		moveWhy     string
		why         string
	}{
		{"team_turn_second_teammate_main", "a Two-Headed Giant team's first main phase", game.StepPrecombatMain, true, verdict(false),
			"nothing to answer in the seat's own main phase", "the seat's own main phase stops, whichever teammate it is"},
		{"team_turn_second_teammate_end_step", "a Two-Headed Giant team's end step", game.StepEnd, false, verdict(false),
			"makes_blocker fits an opponent's end step, not the seat's own", "an idle step of the seat's own turn passes"},
	} {
		g := teamTable(t)
		seat := g.Seats[1]
		lands(g, seat, "Plains", "Plains", 2)
		id := handCard(seat, game.Card{Name: "Raise the Alarm", TypeLine: "Instant", ManaCost: "{1}{W}", OracleID: oracleRaiseTheAlarmSP})
		advanceTo(t, g, c.step)
		givePriority(g, seat)
		out = append(out, frameOf(t, g, seat, c.frame,
			c.note+", the stack empty; the viewer is the team's second player and holds Raise the Alarm and two lands",
			declared{id: {c.v, c.moveWhy}}, c.stop, c.why))
	}
	// #10010 (ADR 0009's amendment of 2026-12-29): a removal held under an
	// opponent's ability that does nothing to the seat is false, and keeps
	// no verdict under one that drains each opponent.
	for _, c := range []struct {
		frame, note string
		card        game.Card
		label       string
		v           *bool
		stop        bool
		moveWhy     string
		why         string
	}{
		{"opponent_idle_ability_remove_only",
			"an opponent's Tireless Tracker landfall trigger is on the stack in their first main phase; the seat holds Swords to Plowshares and a Plains",
			trackerQ1(), "investigate", verdict(false), false,
			"its only answer is remove, and the trigger does nothing to the seat: removing its source doesn't stop it (CR 113.7a), and the seat gets priority again once it resolves (#10010)",
			"nothing the seat holds matches"},
		{"opponent_drain_ability_remove_only",
			"an opponent's Zulaport Cutthroat trigger (each opponent loses 1 life) is on the stack in their first main phase; the seat holds Swords to Plowshares and a Plains",
			zulaportQ1(), "each opponent loses", nil, true,
			"the trigger drains each opponent, so it reaches the seat: remove keeps today's windows (Q1, #10010)",
			"an instant with no verdict under an opponent's item is a response, as before"},
	} {
		s := newSmall("krakenhavoc")
		clearHand(s.seat)
		lands(s.g, s.seat, "Plains", "Plains", 1)
		id := handCard(s.seat, game.Card{Name: "Swords to Plowshares", TypeLine: "Instant", ManaCost: "{W}", OracleID: oracleSwordsAW})
		advanceTo(t, s.g, game.StepPrecombatMain)
		pushTriggerQ1(t, s.g, s.active, c.card, c.label)
		givePriority(s.g, s.seat)
		out = append(out, frameOf(t, s.g, s.seat, c.frame, c.note, declared{id: {c.v, c.moveWhy}}, c.stop, c.why))
	}
	// #10011 (the same amendment): Ranger-Captain of Eos's cast ban matches
	// a spell on its caster's own turn, and not one cast on another
	// player's turn.
	for _, c := range []struct {
		frame, note string
		ownTurn     bool
	}{
		{"cast_ban_casters_own_turn", "the active opponent's Lightning Bolt is on the stack in their first main phase; the seat holds Ranger-Captain of Eos", true},
		{"cast_ban_other_players_turn", "a non-active opponent's Lightning Bolt is on the stack in the active opponent's first main phase; the seat holds Ranger-Captain of Eos", false},
	} {
		s := newSmall("krakenhavoc")
		clearHand(s.seat)
		rc := battlefieldCard(s.g, s.seat, game.Card{Name: "Ranger-Captain of Eos", TypeLine: "Creature — Human Soldier Ranger",
			OracleID: oracleRangerCaptainAW, ManaCost: "{1}{W}{W}", Power: 3, Toughness: 3})
		advanceTo(t, s.g, game.StepPrecombatMain)
		caster := s.other
		moveWhy := "a cast ban stops only spells cast after it (CR 601.3): under a spell cast on another player's turn it stops nothing of that turn (#10011)"
		why := "nothing the seat holds matches"
		if c.ownTurn {
			caster = s.active
			moveWhy = "a cast ban under a spell its caster casts on their own turn stops the rest of that turn (#10011)"
			why = "a matched answer under an opponent's item holds"
		}
		pushSpellAW(s.g, caster, game.Card{Name: "Lightning Bolt", TypeLine: "Instant", ManaCost: "{R}", OracleID: oracleLightningBolt})
		givePriority(s.g, s.seat)
		out = append(out, frameOf(t, s.g, s.seat, c.frame, c.note, declared{rc: {verdict(c.ownTurn), moveWhy}}, c.ownTurn, why))
	}
	// #10092 (the amendment's second part, 2026-12-29): a removal held under
	// an opponent's cast trigger above their spell is false; the spell's
	// own window comes back once the trigger resolves.
	{
		s := newSmall("krakenhavoc")
		clearHand(s.seat)
		lands(s.g, s.seat, "Plains", "Plains", 1)
		id := handCard(s.seat, game.Card{Name: "Swords to Plowshares", TypeLine: "Instant", ManaCost: "{W}", OracleID: oracleSwordsAW})
		advanceTo(t, s.g, game.StepPrecombatMain)
		pushSpellAW(s.g, s.active, game.Card{Name: "Grizzly Bears", TypeLine: "Creature — Bear", ManaCost: "{1}{G}", Power: 2, Toughness: 2})
		rhystic := game.Card{Name: "Rhystic Study", TypeLine: "Enchantment", ManaCost: "{2}{U}", OracleID: oracleRhysticStudyAP3}
		pushTriggerQ1(t, s.g, s.other, rhystic, "draw unless caster pays")
		givePriority(s.g, s.seat)
		out = append(out, frameOf(t, s.g, s.seat, "opponent_cast_trigger_above_spell_remove_only",
			"the active opponent's Grizzly Bears is on the stack in their first main phase, and another opponent's Rhystic Study trigger above it; the seat holds Swords to Plowshares and a Plains",
			declared{id: {verdict(false), "its only answer is remove, and every item above the opponent's spell is an opponent's ability that does nothing to the seat: the spell's own window comes back once the trigger resolves (CR 117.3b, #10092)"}},
			false, "nothing the seat holds matches"))
	}
	// #10094 (the same part): Yawgmoth, Thran Physician declares sac_outlet
	// | remove. Under an opponent's ability that does nothing to the seat
	// neither kind matches, so it is false.
	{
		s := newSmall("krakenhavoc")
		clearHand(s.seat)
		yawg := battlefieldCard(s.g, s.seat, game.Card{Name: "Yawgmoth, Thran Physician", TypeLine: "Legendary Creature — Human Cleric",
			ManaCost: "{2}{B}{B}", OracleID: oracleYawgmothAP3, Power: 2, Toughness: 4})
		advanceTo(t, s.g, game.StepPrecombatMain)
		pushTriggerQ1(t, s.g, s.active, trackerQ1(), "investigate")
		givePriority(s.g, s.seat)
		out = append(out, frameOf(t, s.g, s.seat, "opponent_idle_ability_remove_and_sac_outlet",
			"an opponent's Tireless Tracker landfall trigger is on the stack in their first main phase; the seat controls Yawgmoth, Thran Physician and a creature to sacrifice",
			declared{yawg: {verdict(false), "it declares sac_outlet and remove: the trigger does nothing to the seat, so remove is false there (#10010) and sac_outlet matches nothing (#10094, ADR 0142 sweep ruling 4's union)"}},
			false, "nothing the seat holds matches"))
	}
	// #10095 (the owner's "make it smart"): under an opponent's Swiftfoot
	// Boots equip, a removal the seat can afford that can target the
	// creature being equipped stops: once the equip resolves the creature
	// has hexproof (CR 702.11b).
	{
		s := newSmall("krakenhavoc")
		clearHand(s.seat)
		lands(s.g, s.seat, "Plains", "Plains", 1)
		id := handCard(s.seat, game.Card{Name: "Swords to Plowshares", TypeLine: "Instant", ManaCost: "{W}", OracleID: oracleSwordsAW})
		// The commander is the only creature Swords can target, so the
		// frame's one Swords move is the one aimed at it.
		leaveBattlefieldAP3(s.g, s.bear, s.otherBear)
		cmdr := battlefieldCard(s.g, s.active, creature("Their Commander", "{2}{G}", 4, 4))
		boots := game.Card{Name: "Swiftfoot Boots", TypeLine: "Artifact — Equipment", ManaCost: "{2}", OracleID: oracleSwiftfootBootsQ1}
		src := battlefieldCard(s.g, s.active, boots)
		advanceTo(t, s.g, game.StepPrecombatMain)
		pushActivatedQ1(t, s.g, s.active, src, boots, "Equip", game.TargetRef{Kind: game.TargetCard, ID: cmdr})
		givePriority(s.g, s.seat)
		out = append(out, frameOf(t, s.g, s.seat, "opponent_boots_equip_removal_at_target",
			"an opponent's Swiftfoot Boots equip targeting their commander is on the stack in their first main phase; the seat holds Swords to Plowshares and a Plains",
			declared{id: {verdict(true), "a removal the seat can afford, aimed at the creature the Boots are equipping: once the equip resolves the creature has hexproof, so this window is the last (CR 702.11b, #10095)"}},
			true, "a matched answer under an opponent's item holds"))
	}
	return out
}

const (
	oracleRhysticStudyAP3 = "53236dd7-845a-444c-96d5-f41ed7325d8f"
	oracleYawgmothAP3     = "a1e232c0-dc38-47be-a5a0-f68bc1d86a29"
)

// leaveBattlefieldAP3 takes the cards with these ids off the battlefield.
func leaveBattlefieldAP3(g *game.Game, ids ...uuid.UUID) {
	drop := map[uuid.UUID]bool{}
	for _, id := range ids {
		drop[id] = true
	}
	g.WithWriteLock(func() {
		kept := g.Battlefield.Cards[:0]
		for _, c := range g.Battlefield.Cards {
			if !drop[c.InstanceID] {
				kept = append(kept, c)
			}
		}
		g.Battlefield.Cards = kept
	})
}

// TestSmartPassAgreement asserts every frame's moves carry the declared
// answers_now, and writes the fixture the readers' tests read.
func TestSmartPassAgreement(t *testing.T) {
	frames := buildSmartPassFrames(t)
	for _, f := range frames {
		t.Run(f.Name, func(t *testing.T) {
			if len(f.Moves) == 0 {
				t.Fatal("the frame declares no move")
			}
			if f.Verdict != "stop" && f.Verdict != "pass" {
				t.Fatalf("verdict %q is neither stop nor pass", f.Verdict)
			}
			for _, want := range f.Moves {
				n := 0
				for _, m := range f.View.LegalMoves {
					if m.Source.String() != want.Source || string(m.Kind) != want.Kind {
						continue
					}
					n++
					if verdictString(m.AnswersNow) != verdictString(want.AnswersNow) {
						t.Errorf("%s %s: answers_now %s, declared %s (%s)", want.Name, want.Kind,
							verdictString(m.AnswersNow), verdictString(want.AnswersNow), want.Why)
					}
				}
				if n == 0 {
					t.Errorf("%s %s: no such move in the frame", want.Name, want.Kind)
				}
			}
		})
	}
	writeSmartPassFixture(t, frames)
}

// writeSmartPassFixture compares the generated fixture against the
// committed one, or rewrites it under -update, as writeFixture does.
func writeSmartPassFixture(t *testing.T, frames []smartPassFrame) {
	t.Helper()
	body, err := json.MarshalIndent(frames, "", "  ")
	if err != nil {
		t.Fatalf("marshal fixture: %v", err)
	}
	body = append(canonicaliseIDs(body), '\n')
	if *updateFixture {
		if err := os.WriteFile(smartPassFixturePath, body, 0o644); err != nil {
			t.Fatalf("write fixture: %v", err)
		}
		t.Logf("wrote %s (%d frames, %d B)", smartPassFixturePath, len(frames), len(body))
		return
	}
	have, err := os.ReadFile(smartPassFixturePath)
	if err != nil {
		t.Fatalf("read %s (regenerate with `go test ./internal/legal/ -run TestSmartPassAgreement -update`): %v", smartPassFixturePath, err)
	}
	if string(have) != string(body) {
		t.Errorf("%s is stale: the frames the smart pass readers' tests read no longer match what this package produces.\n"+
			"Regenerate with: go test ./internal/legal/ -run TestSmartPassAgreement -update", smartPassFixturePath)
	}
}

// TestSmartPassAgreementFixtureIsSeatSafe re-checks, on the committed
// bytes, that no frame carries another seat's move list.
func TestSmartPassAgreementFixtureIsSeatSafe(t *testing.T) {
	body, err := os.ReadFile(smartPassFixturePath)
	if err != nil {
		t.Skipf("no fixture yet: %v", err)
	}
	var frames []smartPassFrame
	if err := json.Unmarshal(body, &frames); err != nil {
		t.Fatalf("unmarshal fixture: %v", err)
	}
	if len(frames) == 0 {
		t.Fatal("fixture is empty")
	}
	for _, f := range frames {
		for _, m := range f.View.LegalMoves {
			if m.Player.String() != f.Viewer {
				t.Errorf("%s: frame for %s carries a move belonging to %s", f.Name, f.Viewer, m.Player)
			}
		}
	}
}
