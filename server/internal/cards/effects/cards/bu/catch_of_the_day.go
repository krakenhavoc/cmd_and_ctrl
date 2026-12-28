package cardsbu

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// The answers Catch of the Day's three questions offer, as printed.
const (
	catchVigilance  = "Vigilance"
	catchWard       = "Ward {3}"
	catchIslandwalk = "Islandwalk"
	catchScry       = "Scry 2"
	catchGoad       = "Goad target creature an opponent controls"
	catchTap        = "Tap target creature an opponent controls"
	catchSixTwo     = "6/2"
	catchFourFour   = "4/4"
	catchTwoSix     = "2/6"
)

// The bundles of the answers that are abilities with text of their own.
// On-disk keys.
const (
	catchWardGrant = "catch-of-the-day/ward-3"
	catchScryGrant = "catch-of-the-day/attacks-scry-2"
	catchGoadGrant = "catch-of-the-day/attacks-goad"
	catchTapGrant  = "catch-of-the-day/attacks-tap"
)

// Catch of the Day — Creature — Serpent {5}{U}, */* (Mystery Booster 2
// playtest, #5465):
//
//	"As Catch of the Day enters the battlefield, choose one for each of the
//	 following.
//	 Keyword → Vigilance; ward {3}; or islandwalk.
//	 Whenever this creature attacks → Scry 2; goad target creature an
//	 opponent controls; or tap target creature an opponent controls.
//	 Size → 6/2; 4/4; or 2/6."
//
// Three as-enters questions (CR 614.12), asked in printed order
// (NoteOptionsAsEnters). The clause sets power and toughness, so all it
// determines is copiable (CR 707.2, 613.2a): each answer is written onto the
// permanent's copiable values (EntryForms, game/entry_form.go), the size, the
// keyword, or a granted bundle for ward {3} (CR 702.21a) and the attack
// trigger. There is never a moment on the battlefield with the printed */*, and
// counters and anthems apply on top.
//
// No simplification.
func init() {
	const name = "Catch of the Day"
	ward := effects.Ward(effects.WardMana("{3}"), name+" — ward {3}")
	scry := effects.WheneverThisAttacks(name+" — scry 2", effects.Do(effects.Scry{N: 2}))
	goad := effects.Targeting(
		effects.WheneverThisAttacks(name+" — goad target creature an opponent controls", effects.GoadTarget),
		effects.TargetCreature("target creature an opponent controls", effects.OpponentControls()))
	tap := effects.Targeting(
		effects.WheneverThisAttacks(name+" — tap target creature an opponent controls", effects.TapTheFirstLegalTarget),
		effects.TargetCreature("target creature an opponent controls", effects.OpponentControls()))
	effects.Register(effects.Spec{
		OracleID:     "9681be84-240c-4ea9-9aa0-5563c7933ceb",
		Name:         name,
		Completeness: effects.CompletenessFull,
		Purpose:      game.Purpose{Scry: 2},
		AsEnters: effects.NoteOptionsAsEnters(name,
			[]string{catchVigilance, catchWard, catchIslandwalk},
			[]string{catchScry, catchGoad, catchTap},
			[]string{catchSixTwo, catchFourFour, catchTwoSix}),
		EntryForms: []game.EntryForm{
			{Word: catchVigilance, Keywords: []string{"vigilance"}},
			{Word: catchWard, Keywords: []string{"ward"}, Grants: []string{catchWardGrant}},
			{Word: catchIslandwalk, Keywords: []string{"islandwalk"}},
			{Word: catchScry, Grants: []string{catchScryGrant}},
			{Word: catchGoad, Grants: []string{catchGoadGrant}},
			{Word: catchTap, Grants: []string{catchTapGrant}},
			{Word: catchSixTwo, SetsPT: true, Power: 6, Toughness: 2},
			{Word: catchFourFour, SetsPT: true, Power: 4, Toughness: 4},
			{Word: catchTwoSix, SetsPT: true, Power: 2, Toughness: 6},
		},
		// Read only by a permanent saved before EntryForms (#9427), which
		// kept its word. Never removed: a restore counts the rows (#522).
		Static: []game.StaticAbility{
			effects.StaticWhenNoted(catchVigilance, effects.GapB53SelfKeyword("vigilance")),
			effects.StaticWhenNoted(catchWard, effects.GapB53SelfKeyword("ward")),
			effects.StaticWhenNoted(catchIslandwalk, effects.GapB53SelfKeyword("islandwalk")),
			effects.StaticWhenNoted(catchSixTwo, effects.GapB53SelfBasePT(6, 2, "Catch of the Day is 6/2.")),
			effects.StaticWhenNoted(catchFourFour, effects.GapB53SelfBasePT(4, 4, "Catch of the Day is 4/4.")),
			effects.StaticWhenNoted(catchTwoSix, effects.GapB53SelfBasePT(2, 6, "Catch of the Day is 2/6.")),
		},
		Grants: []effects.AbilityGrant{
			{Key: catchWardGrant, Text: "Ward {3}", Triggered: []game.TriggeredAbility{ward}},
			{Key: catchScryGrant, Text: "Whenever this creature attacks, scry 2.", Triggered: []game.TriggeredAbility{scry}},
			{Key: catchGoadGrant, Text: "Whenever this creature attacks, goad target creature an opponent controls.", Triggered: []game.TriggeredAbility{goad}},
			{Key: catchTapGrant, Text: "Whenever this creature attacks, tap target creature an opponent controls.", Triggered: []game.TriggeredAbility{tap}},
		},
		// As Static above: for a permanent saved before EntryForms, and for a
		// trigger of one on the stack.
		Triggered: []game.TriggeredAbility{
			effects.WhenNoted(catchWard, ward),
			effects.WhenNoted(catchScry, scry),
			effects.WhenNoted(catchGoad, goad),
			effects.WhenNoted(catchTap, tap),
		},
	})
}
