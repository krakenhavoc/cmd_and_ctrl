package cardsso

import (
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
)

// Spellskite — Artifact Creature — Phyrexian Horror {2}, 0/4:
//
//	"{U/P}: Change a target of target spell or ability to this
//	 creature. ({U/P} can be paid with either {U} or 2 life.)"
//
// The card the pinned retarget was built for (#1743, ADR 0019's
// 2026-10-01 amendment). "Change a target … to this creature" is CR
// 115.7b with the destination fixed: ChangeTargets.ToSource, over the
// same gate a free retarget runs, so each of the card's 2020-08-07
// rulings is the engine's behaviour rather than this file's:
//
//   - the ability may target ANY spell or ability — one Spellskite is
//     not a legal target for, or one with no targets at all — and
//     then no targets are changed. So the clause is a bare
//     TargetSpellOrAbility, with no "single target" predicate;
//   - Spellskite must be a legal target for the slot it takes, judged
//     for the redirected item's controller: the slot's clause, its
//     zones, hexproof, shroud, protection;
//   - a change that would make another target illegal ("another
//     target creature", a clause that already names Spellskite) is
//     not made;
//   - with several instances of the word "target", or several targets
//     under one ("any number of target permanents", Deepglow Skate),
//     Spellskite's controller chooses which ONE target changes, as
//     the ability resolves — a prompt over the current targets that
//     could legally become Spellskite, opened only when there are two
//     or more;
//   - if Spellskite leaves the battlefield before the ability
//     resolves, nothing changes.
//
// The new target becomes a target of the redirected spell or ability
// (CR 115.7), so a ward on Spellskite — or anything watching for it
// becoming a target — triggers, attributed to that item's controller.
//
// {U/P} is a Phyrexian symbol on an activation (#917,
// ActivateAbilityParams.PhyrexianLife), so the ability costs {U} or 2
// life, and the activation menu offers both.
//
// Two instances of "target" that chose the SAME object (CR 601.2c
// allows it unless the second says "another") are one thing to click on
// the board, and which slot becomes Spellskite matters when the two
// clauses do different things (Azorius Ploy aimed at one creature
// twice: one sentence stops its combat damage, the other stops damage
// to it). The board cannot point at an instance of a word, only at an
// object, so (#3860) once the creature is settled a second question
// asks WHICH instance changes -- one option per slot, labelled with the
// clause it answers -- and the choice is the controller's, as the
// 2020-08-07 ruling has it. See game.finishPinnedRetargetLocked.
//
// The row declares its slot a redirect and `protect` (#7416, ADR 0009's
// amendment of 2026-12-23), as Bolt Bend does: smart auto-pass stops for
// it only under an opponent's item that targets you, a permanent you
// control, or a spell or ability you control, not under every item on
// the stack as a counter would.
func init() {
	effects.Register(effects.Spec{
		OracleID:     "e0aa6ce0-ca31-433b-ac6c-32b8675cdb71",
		Name:         "Spellskite",
		Completeness: effects.CompletenessFull,
		Activated: []effects.ActivatedAbility{{
			Label:   "{U/P}: Change a target of target spell or ability to this creature.",
			Cost:    effects.ManaCost("{U/P}"),
			Purpose: game.Purpose{Answers: game.AnswerProtect, Targets: game.ForTargets(effects.RedirectsTarget(0))}, // #7416: a redirect, not a counter
			Targets: effects.TargetSpellOrAbility("target spell or ability"),
			Effect:  effects.ChangeATargetToThisCreature("Spellskite — choose the target to change to Spellskite", false),
		}},
	})
}
