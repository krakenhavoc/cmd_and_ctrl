package legal_test

import (
	"testing"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/oracletext"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// withOracleTexts installs a card database that knows these Oracle texts
// by oracle ID, as the server's deck.Collection does at boot.
func withOracleTexts(t *testing.T, texts map[string]string) {
	t.Helper()
	prev := game.OracleRulesText
	game.OracleRulesText = func(id string) (string, bool) {
		s, ok := texts[id]
		return s, ok
	}
	t.Cleanup(func() { game.OracleRulesText = prev })
}

const (
	oidShintaiTOY    = "7334a000-0000-4000-8000-000000000001"
	oidBumbleTOY     = "7334a000-0000-4000-8000-000000000002"
	oidXanderTOY     = "7334a000-0000-4000-8000-000000000003"
	oidEdictTOY      = "7334a000-0000-4000-8000-000000000004"
	oidShuffleTOY    = "7334a000-0000-4000-8000-000000000005"
	oidUnknownTOY    = "7334a000-0000-4000-8000-000000000006"
	oidBoltTOY       = "7334a000-0000-4000-8000-000000000007"
	oidSignTOY       = "7334a000-0000-4000-8000-000000000008"
	oidAtogatogTOY   = "7334a000-0000-4000-8000-000000000009"
	oidCostlessDrawY = "7334a000-0000-4000-8000-00000000000a"
)

// TestTargetOnYouReadsWhatTheItemDoes is #7334 (the owner's decisions of
// 2026-12-22, ADR 0009's amendment to Q4 (a)): an opponent's item that
// targets you matches sac_outlet only when it makes you sacrifice, and
// protect and prevent only when it harms you. What the engine cannot
// read keeps all three.
func TestTargetOnYouReadsWhatTheItemDoes(t *testing.T) {
	withOracleTexts(t, map[string]string{
		oidShintaiTOY: "First strike\nAt the beginning of your end step, you may pay {1}. When you do, Go-Shintai of Ancient Wars deals X damage to target player or planeswalker, where X is the number of Shrines you control.",
		oidBumbleTOY:  "Vigilance\nWhenever you cast a spell, target opponent draws a card. Put a +1/+1 counter on target creature. It gains flying until end of turn. If this is the second time this ability has resolved this turn, you draw two cards.",
		oidXanderTOY: "When Lord Xander enters, target opponent discards half the cards in their hand, rounded down.\n" +
			"Whenever Lord Xander attacks, defending player mills half their library, rounded down.\n" +
			"When Lord Xander dies, target opponent sacrifices half the nonland permanents they control of their choice, rounded down.",
		oidEdictTOY:      "{2}{B}, {T}: Target player sacrifices a creature of their choice.",
		oidShuffleTOY:    "{T}: Target player shuffles their graveyard into their library.",
		oidBoltTOY:       "Lightning Bolt deals 3 damage to any target.",
		oidSignTOY:       "Target player draws two cards and loses 2 life.",
		oidAtogatogTOY:   "Sacrifice an Atog creature: Atogatog gets +X/+X until end of turn, where X is the sacrificed creature's power.",
		oidCostlessDrawY: "{1}, Sacrifice a creature: Target player draws a card.",
	})
	const toy = game.AnswerProtect | game.AnswerPrevent | game.AnswerSacOutlet
	harm := game.AnswerProtect | game.AnswerPrevent

	ability := func(oid, label string) func(t *testing.T, b *kindBoard) {
		return func(t *testing.T, b *kindBoard) {
			src := creature("Source", "{2}", 2, 2)
			src.OracleID = oid
			id := battlefieldCard(b.g, b.active, src)
			pushAbilityAW(b.g, b.active, id, game.StackItemTriggered, label, nil,
				targetPlayer(b.seat))
		}
	}
	spell := func(oid string) func(t *testing.T, b *kindBoard) {
		return func(t *testing.T, b *kindBoard) {
			pushSpellAW(b.g, b.active, game.Card{Name: "Toy Spell", TypeLine: "Instant", ManaCost: "{R}", OracleID: oid}, targetPlayer(b.seat))
		}
	}

	cases := []struct {
		name string
		push func(t *testing.T, b *kindBoard)
		want game.Answers
	}{
		{"Go-Shintai's damage: protect and prevent, no sacrifice outlet", ability(oidShintaiTOY, "Go-Shintai of Ancient Wars — deals X damage to target player or planeswalker"), harm},
		{"Ms. Bumbleflower's draw: nothing", ability(oidBumbleTOY, "Ms. Bumbleflower — target opponent draws a card; a +1/+1 counter on target creature"), 0},
		{"Lord Xander's discard trigger: not read as its dies trigger", ability(oidXanderTOY, "Lord Xander — target opponent discards half the cards in their hand, rounded down"), harm},
		{"Lord Xander's dies trigger: an edict", ability(oidXanderTOY, "Lord Xander — target opponent sacrifices half the nonland permanents they control of their choice, rounded down"), toy},
		{"a targeted edict", ability(oidEdictTOY, "Edict Engine — target player sacrifices a creature"), toy},
		{"a draw whose cost sacrifices: nothing", ability(oidCostlessDrawY, "Draw Engine — target player draws a card"), 0},
		{"a clause the reading does not know: all three", ability(oidShuffleTOY, "Shuffle Engine — target player shuffles"), toy},
		{"a card the database does not know: all three", ability(oidUnknownTOY, "Unknown — target player"), toy},
		{"a source with no oracle ID: all three", ability("", "Token — target player"), toy},
		{"Lightning Bolt at you: protect and prevent", spell(oidBoltTOY), harm | onSpell},
		{"draw and lose life: protect and prevent", spell(oidSignTOY), harm | onSpell},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			b := newKindBoard(t, 1, false)
			advanceTo(t, b.g, game.StepPrecombatMain)
			tc.push(t, b)
			givePriority(b.g, b.seat)
			b.check(t, tc.want)
		})
	}
}

// TestReadTargetOnYouAtogatogCostIsNoEdict pins the cost cut: a holder's
// own "Sacrifice an Atog:" is a cost, and such a card has no clause that
// targets a player.
func TestReadTargetOnYouAtogatogCostIsNoEdict(t *testing.T) {
	withOracleTexts(t, map[string]string{
		oidAtogatogTOY: "Sacrifice an Atog creature: Atogatog gets +X/+X until end of turn, where X is the sacrificed creature's power.",
	})
	b := newKindBoard(t, 1, false)
	advanceTo(t, b.g, game.StepPrecombatMain)
	src := creature("Atogatog", "{W}{U}{B}{R}{G}", 5, 5)
	src.OracleID = oidAtogatogTOY
	id := battlefieldCard(b.g, b.active, src)
	pushAbilityAW(b.g, b.active, id, game.StackItemActivated, "Atogatog — gets +X/+X", nil, targetPlayer(b.seat))
	givePriority(b.g, b.seat)
	// No player-targeting clause is read, so all three are kept.
	b.check(t, game.AnswerProtect|game.AnswerPrevent|game.AnswerSacOutlet)
}

// TestTargetOnYouReadsTheAbilitysOwnClause reads a catalog ability's own
// printed clause (oracletext.AbilityText, as the stack shows it), with no
// card database installed: Lord Xander's enters trigger is a discard, not
// his dies trigger's sacrifice, and Ms. Bumbleflower's is a draw.
func TestTargetOnYouReadsTheAbilitysOwnClause(t *testing.T) {
	texts := map[string]oracletext.Card{
		"d17bfa94-5046-46ae-80af-be5d1d35af13": {Name: "Lord Xander, the Collector", Faces: []oracletext.Face{{Name: "Lord Xander, the Collector", Text: "When Lord Xander enters, target opponent discards half the cards in their hand, rounded down.\nWhenever Lord Xander attacks, defending player mills half their library, rounded down.\nWhen Lord Xander dies, target opponent sacrifices half the nonland permanents they control of their choice, rounded down."}}},
		"25636214-c6ea-4655-a5e8-98e735da5b05": {Name: "Ms. Bumbleflower", Faces: []oracletext.Face{{Name: "Ms. Bumbleflower", Text: "Vigilance\nWhenever you cast a spell, target opponent draws a card. Put a +1/+1 counter on target creature. It gains flying until end of turn. If this is the second time this ability has resolved this turn, you draw two cards."}}},
	}
	oracletext.SetSource(func(id uuid.UUID) (oracletext.Card, bool) {
		c, ok := texts[id.String()]
		return c, ok
	})
	t.Cleanup(func() { oracletext.SetSource(nil) })

	xander := game.Card{Name: "Lord Xander, the Collector", TypeLine: "Legendary Creature — Vampire Demon Noble", ManaCost: "{4}{U}{B}{R}", OracleID: "d17bfa94-5046-46ae-80af-be5d1d35af13", Power: 6, Toughness: 6}
	bumble := game.Card{Name: "Ms. Bumbleflower", TypeLine: "Legendary Creature — Rabbit Citizen", ManaCost: "{1}{G}{W}{U}", OracleID: "25636214-c6ea-4655-a5e8-98e735da5b05", Power: 1, Toughness: 5}
	cases := []struct {
		name  string
		card  game.Card
		label string
		want  game.Answers
	}{
		{"Lord Xander's discard", xander, "discards half", game.AnswerProtect | game.AnswerPrevent},
		{"Lord Xander's edict", xander, "sacrifices half", game.AnswerProtect | game.AnswerPrevent | game.AnswerSacOutlet},
		{"Ms. Bumbleflower's draw", bumble, "draws a card", 0},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			b := newKindBoard(t, 1, false)
			advanceTo(t, b.g, game.StepPrecombatMain)
			ref, label := triggerRefAW(t, tc.card, tc.label)
			src := battlefieldCard(b.g, b.active, tc.card)
			pushAbilityAW(b.g, b.active, src, game.StackItemTriggered, label, ref, targetPlayer(b.seat))
			givePriority(b.g, b.seat)
			b.check(t, tc.want)
		})
	}
}

func targetPlayer(p *game.Player) game.TargetRef {
	return game.TargetRef{Kind: game.TargetPlayer, ID: p.ID}
}
