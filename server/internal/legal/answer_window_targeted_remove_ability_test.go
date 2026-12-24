package legal_test

import (
	"testing"

	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// answer_window_targeted_remove_ability_test.go is #7701: an opponent's
// activated or triggered ability whose row declares `remove` and no Sweep
// was read as an edict that reaches every seat (abilityReaches), even when
// it targets someone else's permanent. Yawgmoth, Thran Physician's -1/-1
// counter on its controller's own Uro stopped every other player for
// Jolrael's pump, and Oblivion Ring's enters trigger set `survive` matching
// wide, so Selfless Spirit stopped you under an exile indestructible can't
// stop. A targeted removal ability now reaches only what it targets.

const (
	oracleYawgmothAW     = "a1e232c0-dc38-47be-a5a0-f68bc1d86a29"
	oracleOblivionRingAW = "bd9b9772-f5f9-4c6b-913e-7193bea5d0a7"
)

func TestAnswersNowTargetedRemoveAbilityReachesOnlyItsTarget(t *testing.T) {
	yawgmoth := game.Card{Name: "Yawgmoth, Thran Physician", TypeLine: "Legendary Creature — Human Cleric",
		OracleID: oracleYawgmothAW, ManaCost: "{2}{B}{B}", Power: 2, Toughness: 4}
	oRing := game.Card{Name: "Oblivion Ring", TypeLine: "Enchantment", OracleID: oracleOblivionRingAW, ManaCost: "{2}{W}"}
	saving := game.AnswerProtect | game.AnswerSurvive | game.AnswerPump | game.AnswerPrevent | game.AnswerSacOutlet

	// yawgmothOn has the active player activate Yawgmoth's first row at
	// the card `aim` picks (none when it returns uuid.Nil).
	yawgmothOn := func(aim func(b *kindBoard) uuid.UUID) func(t *testing.T, b *kindBoard) {
		return func(t *testing.T, b *kindBoard) {
			src := battlefieldCard(b.g, b.active, yawgmoth)
			ref, label := activatedRefAW(t, yawgmoth, "Put a -1/-1 counter")
			var targets []game.TargetRef
			if id := aim(b); id != uuid.Nil {
				targets = append(targets, game.TargetRef{Kind: game.TargetCard, ID: id})
			}
			pushAbilityAW(b.g, b.active, src, game.StackItemActivated, label, ref, targets...)
		}
	}
	oRingOn := func(aim func(b *kindBoard) uuid.UUID) func(t *testing.T, b *kindBoard) {
		return func(t *testing.T, b *kindBoard) {
			src := battlefieldCard(b.g, b.active, oRing)
			ref, label := triggerRefAW(t, oRing, "exile another target")
			pushAbilityAW(b.g, b.active, src, game.StackItemTriggered, label, ref,
				game.TargetRef{Kind: game.TargetCard, ID: aim(b)})
		}
	}
	theirOwn := func(b *kindBoard) uuid.UUID {
		return battlefieldCard(b.g, b.active, creature("Their Uro", "{1}{G}{U}", 6, 6))
	}
	thirdPlayers := func(b *kindBoard) uuid.UUID { return b.otherBear }
	yours := func(b *kindBoard) uuid.UUID { return b.bear }
	none := func(*kindBoard) uuid.UUID { return uuid.Nil }

	cases := []struct {
		name string
		push func(t *testing.T, b *kindBoard)
		want game.Answers
	}{
		{"Yawgmoth's counter on its controller's own creature", yawgmothOn(theirOwn), 0},
		{"Yawgmoth's counter on a third player's creature", yawgmothOn(thirdPlayers), 0},
		// Unchanged: aimed at yours, it is a threat to it.
		{"Yawgmoth's counter on your creature", yawgmothOn(yours), saving},
		// Unchanged: an "up to one" with no target chosen still reads as
		// an edict.
		{"Yawgmoth's activation with no target", yawgmothOn(none), saving},
		{"Oblivion Ring's trigger at a third player's creature", oRingOn(thirdPlayers), 0},
		// Aimed at yours, an exile: indestructible saves nothing from it
		// (#7396), and the edict reading no longer makes `survive` match
		// wide.
		{"Oblivion Ring's trigger at your creature", oRingOn(yours), saving &^ game.AnswerSurvive},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			withOracleTexts(t, map[string]string{
				oracleOblivionRingAW: "When this enchantment enters, exile another target nonland permanent.\nWhen this enchantment leaves the battlefield, return the exiled card to the battlefield under its owner's control.",
			})
			b := newKindBoard(t, 1, false)
			advanceTo(t, b.g, game.StepPrecombatMain)
			tc.push(t, b)
			givePriority(b.g, b.seat)
			b.check(t, tc.want)
		})
	}
}
