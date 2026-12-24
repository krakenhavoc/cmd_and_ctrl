package legal_test

import (
	"testing"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/legal"
)

const oidTOP = "7357a000-0000-4000-8000-000000000001"

func targetCard(id uuid.UUID) game.TargetRef {
	return game.TargetRef{Kind: game.TargetCard, ID: id}
}

// TestTargetOnYourPermanentReadsWhatTheItemDoes is #7357 (the owner's
// decision of 2026-12-23): an opponent's item that targets a permanent of
// yours and does it no harm a response could save it from matches no
// saving kind. What the engine cannot read keeps them all, but for
// `survive` where the text destroys nothing (#7396, survive_target.go).
func TestTargetOnYourPermanentReadsWhatTheItemDoes(t *testing.T) {
	const harmless, noSurvive = game.Answers(0), saving &^ game.AnswerSurvive
	for _, c := range []struct {
		name, text, label string
		want              game.Answers
	}{
		{"goad", "{3}, {T}: Goad target creature.", "goad target creature", harmless},
		{"tap", "Sacrifice an Eldrazi Scion: Tap target creature.", "tap target creature", harmless},
		{"tap and stun", "Whenever Fear of Sleep Paralysis or another enchantment you control enters, tap up to one target creature and put a stun counter on it.", "tap and stun", harmless},
		{"tap, and it stays tapped", "When this creature enters, tap target creature an opponent controls. That creature doesn't untap during its controller's next untap step.", "tap", harmless},
		{"can't attack or block", "{C}, {T}: Target creature can’t attack or block this turn.", "can't attack or block", harmless},
		{"out of combat", "{4}, {T}: Remove target attacking or blocking creature from combat.", "remove", harmless},
		{"a flood counter", "Whenever Xolatoyac enters or attacks, put a flood counter on target land. That land is an Island in addition to its other types for as long as it has a flood counter on it.", "flood", harmless},
		{"a comma in the source's name", "Whenever Puppet Master, String Puller attacks, goad target creature. It can't block this turn.", "goad", harmless},
		{"phase out", "−3: Target creature you don't control phases out.", "−3: Target creature you don't control phases out.", harmless},
		{"two phase out", "{2}{U}: Up to two target creatures phase out.", "phase out", harmless},
		{"phase out, then damage", "{T}: Target creature phases out. Then it deals 2 damage to itself.", "phase", saving},
		{"phase out, then an unknown clause", "{T}: Target creature phases out. Its controller juggles.", "phase", noSurvive},
		{"a reminder text that talks of damage", "{T}: Goad target creature. (It attacks and deals damage.)", "goad", harmless},

		{"destroy", "{T}: Destroy target creature.", "destroy target creature", saving},
		{"tap, then damage", "{T}: Tap target creature. It deals 3 damage to itself.", "tap", saving},
		{"tap, then an unknown clause", "{T}: Tap target creature. Its controller juggles.", "tap", noSurvive},
		{"a second target that is harmed", "{T}: Goad target creature, then exile target artifact.", "goad", noSurvive},
		{"a trigger that also sacrifices", "When this creature enters, each opponent sacrifices a creature, tap target creature.", "tap", noSurvive},
		{"a trigger whose first target is read past", "Whenever you cast a spell, put a -1/-1 counter on target creature, then draw a card.", "counter", saving},
		{"two abilities, one that harms", "{1}: Tap target creature.\n{2}: Destroy target creature.", "", saving},
		{"two abilities, the label picks the goad", "{1}: Goad target creature.\n{2}: Destroy target artifact.", "Source — goad target creature", harmless},
		{"any target", "{T}: Goad any target.", "goad", noSurvive},
		{"no text", "", "goad target creature", saving},
	} {
		t.Run(c.name, func(t *testing.T) {
			withOracleTexts(t, map[string]string{oidTOP: c.text})
			b := newKindBoard(t, 1, false)
			advanceTo(t, b.g, game.StepPrecombatMain)
			src := creature("Source", "{2}", 2, 2)
			src.OracleID = oidTOP
			id := battlefieldCard(b.g, b.active, src)
			pushAbilityAW(b.g, b.active, id, game.StackItemTriggered, c.label, nil, targetCard(b.bear))
			givePriority(b.g, b.seat)
			b.check(t, c.want)
		})
	}
}

// Before blocks the combat adds none of the kinds that wait for them
// (#7229), so what an opponent's item does to your permanent decides
// there too: a goad matches none, an exile all but survive (#7396). A
// goad threatens nothing, so the combat waits for it to resolve (#7852).
func TestTargetOnYourPermanentReadsWhatTheItemDoesBeforeBlocks(t *testing.T) {
	const combat = game.AnswerPump | game.AnswerCombatGrant | game.AnswerAnimate | game.AnswerMakesBlocker
	for text, want := range map[string]game.Answers{
		"{T}: Goad target creature.":    0,
		"{T}: Exile target creature.":   combat | saving&^game.AnswerSurvive,
		"{T}: Destroy target creature.": combat | saving,
	} {
		t.Run(text, func(t *testing.T) {
			withOracleTexts(t, map[string]string{oidTOP: text})
			b := newKindBoard(t, 1, false)
			b.attack(t, battlefieldCard(b.g, b.active, creature("Attacker", "{2}{G}", 3, 3)), b.seat.ID)
			src := creature("Source", "{2}", 2, 2)
			src.OracleID = oidTOP
			id := battlefieldCard(b.g, b.active, src)
			pushAbilityAW(b.g, b.active, id, game.StackItemActivated, "Source", nil, targetCard(b.bear))
			givePriority(b.g, b.seat)
			b.check(t, want)
		})
	}
}

// A spell does everything its text says, so every line is read.
func TestTargetOnYourPermanentReadsEveryLineOfASpell(t *testing.T) {
	for _, c := range []struct {
		name, text string
		modes      []int
		want       game.Answers
	}{
		{"tap and draw", "Tap target creature.\nDraw a card.", nil, onSpell},
		{"a keyword line", "Up to two target creatures can't block this turn.\nFlashback {3}{R}", nil, onSpell},
		{"a wipe on another line", "Tap target creature.\nDestroy all other creatures.", nil, saving&^game.AnswerSurvive | onSpell},
		{"a modal spell", "Choose one —\n• Tap target creature.\n• Destroy target creature.", []int{0}, saving | onSpell},
	} {
		t.Run(c.name, func(t *testing.T) {
			withOracleTexts(t, map[string]string{oidTOP: c.text})
			b := newKindBoard(t, 1, false)
			advanceTo(t, b.g, game.StepPrecombatMain)
			id := pushSpellAW(b.g, b.active, game.Card{Name: "Toy Spell", TypeLine: "Instant", ManaCost: "{R}", OracleID: oidTOP}, targetCard(b.bear))
			b.g.WithWriteLock(func() { b.g.StackMeta[id].Modes = c.modes })
			givePriority(b.g, b.seat)
			b.check(t, c.want)
		})
	}
}

// A goaded creature's own "Sacrifice this creature: …" row waits too, and
// removal in the same place still matches it.
func TestSelfSacrificeIgnoresAHarmlessTarget(t *testing.T) {
	rc := game.Card{Name: "Ranger-Captain of Eos", TypeLine: "Creature — Human Soldier Ranger", OracleID: oracleRangerCaptainAW, ManaCost: "{1}{W}{W}", Power: 3, Toughness: 3}
	for text, want := range map[string]bool{
		"{T}: Goad target creature.":    false,
		"{T}: Destroy target creature.": true,
	} {
		t.Run(text, func(t *testing.T) {
			withOracleTexts(t, map[string]string{oidTOP: text})
			b := newKindBoard(t, 1, false)
			captain := battlefieldCard(b.g, b.seat, rc)
			advanceTo(t, b.g, game.StepPrecombatMain)
			src := creature("Source", "{2}", 2, 2)
			src.OracleID = oidTOP
			id := battlefieldCard(b.g, b.active, src)
			pushAbilityAW(b.g, b.active, id, game.StackItemTriggered, "Source", nil, targetCard(captain))
			givePriority(b.g, b.seat)
			wantVerdict(t, legal.EnumerateFor(b.g, b.seat.ID), "Ranger-Captain", captain, legal.KindActivate, verdict(want))
		})
	}
}

// A redirect still answers a goad on your creature: it moves the goad
// onto something else (#7416). Only the saving kinds ignore it.
func TestSpellskiteStillRedirectsAGoadOffYourCreature(t *testing.T) {
	withOracleTexts(t, map[string]string{oidTOP: "{3}, {T}: Goad target creature."})
	g, me, opp, _, skite, bear := skiteBoard(t)
	src := creature("Source", "{2}", 2, 2)
	src.OracleID = oidTOP
	id := battlefieldCard(g, opp, src)
	goad := pushAbilityAW(g, opp, id, game.StackItemActivated, "goad target creature", nil, targetCard(bear))
	if got := skiteVerdict(t, g, me, skite, goad); got != "true" {
		t.Errorf("Spellskite at an opponent's goad on your creature: answers_now %s, want true", got)
	}
}

// TestTargetOnYourPermanentReadsTheChosenMode is #7918: an opponent's
// ability with one chosen mode is read by that mode's bullet, not by its
// whole "choose one —" line. Lost Jitte's "can't block" and "untap" modes
// aimed at your permanent match no saving kind; a harmful mode, or two
// modes at once, keeps the match.
func TestTargetOnYourPermanentReadsTheChosenMode(t *testing.T) {
	const jitte = "Whenever equipped creature deals combat damage, put a charge counter on Lost Jitte.\n" +
		"Remove a charge counter from Lost Jitte: Choose one —\n• Untap target land.\n• Target creature can't block this turn.\n• Put a +1/+1 counter on equipped creature.\n" +
		"Equip {2}"
	jitteModes := &game.ModeSpec{Prompt: "Choose one", Min: 1, Max: 1, Options: []game.ModeOption{
		{Label: "Untap target land."},
		{Label: "Target creature can't block this turn."},
		{Label: "Put a +1/+1 counter on equipped creature."},
	}}
	const harm = "{2}: Choose one —\n• Destroy target creature.\n• Tap target creature."
	harmModes := &game.ModeSpec{Prompt: "Choose one", Min: 1, Max: 2, Options: []game.ModeOption{
		{Label: "Destroy target creature."},
		{Label: "Tap target creature."},
	}}
	for _, c := range []struct {
		name, text string
		spec       *game.ModeSpec
		modes      []int
		want       game.Answers
	}{
		{"can't block", jitte, jitteModes, []int{1}, 0},
		{"untap", jitte, jitteModes, []int{0}, 0},
		{"tap", harm, harmModes, []int{1}, 0},
		{"destroy", harm, harmModes, []int{0}, saving},
		{"two modes", harm, harmModes, []int{0, 1}, saving},
		{"no mode spec", jitte, nil, []int{1}, saving &^ game.AnswerSurvive},
	} {
		t.Run(c.name, func(t *testing.T) {
			withOracleTexts(t, map[string]string{oidTOP: c.text})
			b := newKindBoard(t, 1, false)
			advanceTo(t, b.g, game.StepPrecombatMain)
			src := creature("Source", "{2}", 2, 2)
			src.OracleID = oidTOP
			id := battlefieldCard(b.g, b.active, src)
			item := pushAbilityAW(b.g, b.active, id, game.StackItemActivated, "Remove a charge counter: Choose one", nil, targetCard(b.bear))
			b.g.WithWriteLock(func() {
				it := b.g.StackMeta[item]
				it.Modes = c.modes
				if c.spec != nil {
					it.SetModeSpecForTest(c.spec)
				}
			})
			givePriority(b.g, b.seat)
			b.check(t, c.want)
		})
	}
}
