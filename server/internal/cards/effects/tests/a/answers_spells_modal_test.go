package testsa

import (
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects/effectstest"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// answers_spells_modal_test.go — ADR 0009's amendment of 2026-10-30
// (#4734), slice 6's seventh batch: the catalog's modal instants (charms,
// commands, escalate and entwine spells) whose every mode is a clause an
// earlier batch already reads. Each declares, on the card, the union of
// what any mode can give (sweep ruling 4); no mode declares its own, so
// the card's declaration speaks for every mode (legal.castAnswersOf).
// Counter, destroy, damage, bounce, shrink and edict modes are remove;
// a tap mode is restrict; graveyard exile, and returning a card from any
// graveyard (Naya Charm), is graveyard; +N/+N and +1/+1 counters are
// pump; a combat keyword or an untap is combat_grant; creature tokens
// are makes_blocker; a damage shield is prevent; a blink or returning
// your own creature to hand is survive. A card whose modes answer
// nothing (tutors, regrowth for your own cards) is value.

// TestModalInstantsDeclare pins every card of the batch.
func TestModalInstantsDeclare(t *testing.T) {
	for _, r := range []struct {
		card string
		want game.Answers
	}{
		{"Abuna's Chant", game.AnswerPrevent},
		{"Aether Shockwave", game.AnswerRestrict},
		{"Applied Biomancy", game.AnswerPump | game.AnswerRemove},
		{"Artful Takedown", game.AnswerRemove | game.AnswerRestrict},
		{"Artistic Refusal", game.AnswerRemove},
		{"Azula Always Lies", game.AnswerPump | game.AnswerRemove},
		{"Bant Charm", game.AnswerRemove},
		{"Barbed Lightning", game.AnswerRemove},
		{"Battle Menu", game.AnswerPump | game.AnswerRemove | game.AnswerMakesBlocker},
		{"Blue Elemental Blast", game.AnswerRemove},
		{"Borrowed Grace", game.AnswerPump},
		{"Borrowed Hostility", game.AnswerPump | game.AnswerCombatGrant},
		{"Borrowed Malevolence", game.AnswerPump | game.AnswerRemove},
		{"Brokers Charm", game.AnswerPump | game.AnswerRemove},
		{"Cabaretti Charm", game.AnswerPump | game.AnswerRemove | game.AnswerCombatGrant | game.AnswerMakesBlocker},
		{"Cast into the Fire", game.AnswerRemove},
		{"Change the Equation", game.AnswerRemove},
		{"Compel Brutality", game.AnswerRemove},
		{"Confounding Riddle", game.AnswerRemove},
		{"Confusticate and Bebother", game.AnswerRemove},
		{"Crash and Burn", game.AnswerRemove},
		{"Crosis's Charm", game.AnswerRemove},
		{"Darigaaz's Charm", game.AnswerPump | game.AnswerRemove},
		{"Dathon and Picard at El-Adrel", game.AnswerPump | game.AnswerRemove | game.AnswerCombatGrant},
		{"Decoy Ploy", game.AnswerValue},
		{"Destroy Evil", game.AnswerRemove},
		{"Dromar's Charm", game.AnswerRemove},
		{"Drown in the Loch", game.AnswerRemove},
		{"Evolution Charm", game.AnswerCombatGrant},
		{"Fever Charm", game.AnswerPump | game.AnswerRemove | game.AnswerCombatGrant},
		{"Flourishing Strike", game.AnswerPump | game.AnswerRemove},
		{"Fortify", game.AnswerPump},
		{"Frontline Rush", game.AnswerPump | game.AnswerMakesBlocker},
		{"Fulminous Forte", game.AnswerRemove},
		{"Giantfall", game.AnswerRemove},
		{"Glorious Decay", game.AnswerRemove | game.AnswerGraveyard},
		{"Go Forth", game.AnswerPump},
		{"Goblin Surprise", game.AnswerPump | game.AnswerMakesBlocker},
		{"Grixis Charm", game.AnswerPump | game.AnswerRemove},
		{"Hydroblast", game.AnswerRemove},
		{"Icy Reception", game.AnswerRemove},
		{"Izzet Charm", game.AnswerRemove},
		{"Jund Charm", game.AnswerPump | game.AnswerRemove | game.AnswerGraveyard},
		{"Keep Out", game.AnswerRemove},
		{"Kill! Maim! Burn!", game.AnswerRemove},
		{"Konstrari Charm", game.AnswerPump | game.AnswerRemove | game.AnswerCombatGrant},
		{"Midnight Charm", game.AnswerRemove | game.AnswerRestrict | game.AnswerCombatGrant},
		{"Mishra's Onslaught", game.AnswerPump | game.AnswerMakesBlocker},
		{"Mouser Attack!", game.AnswerPump | game.AnswerCombatGrant | game.AnswerMakesBlocker},
		{"Naya Charm", game.AnswerRemove | game.AnswerRestrict | game.AnswerGraveyard},
		{"Null Elemental Blast", game.AnswerRemove},
		{"Overwhelming Surge", game.AnswerRemove},
		{"Parch", game.AnswerRemove},
		{"Pawpatch Formation", game.AnswerRemove},
		{"Prismari Charm", game.AnswerRemove},
		{"Pyroblast", game.AnswerRemove},
		{"Rain of Rust", game.AnswerRemove},
		{"Rakdos Charm", game.AnswerRemove | game.AnswerGraveyard},
		{"Recuperate", game.AnswerPrevent},
		{"Red Elemental Blast", game.AnswerRemove},
		{"Return to Nature", game.AnswerRemove | game.AnswerGraveyard},
		{"Roar of the Kha", game.AnswerPump | game.AnswerCombatGrant},
		{"School Daze", game.AnswerRemove},
		{"Scour for Scrap", game.AnswerValue},
		{"Season of Renewal", game.AnswerValue},
		{"Set Phasers to . . .", game.AnswerRemove | game.AnswerRestrict},
		{"Sheoldred's Edict", game.AnswerRemove},
		{"Silumgar's Command", game.AnswerRemove},
		{"Stingerquill Charm", game.AnswerRemove | game.AnswerCombatGrant | game.AnswerMakesBlocker},
		{"Subtle Strike", game.AnswerPump | game.AnswerRemove},
		{"Sultai Charm", game.AnswerRemove},
		{"Supreme Will", game.AnswerRemove},
		{"Test of Courage", game.AnswerRemove | game.AnswerGraveyard},
		{"Test of Priorities", game.AnswerSurvive},
		{"Thorin's Last Stand", game.AnswerPump | game.AnswerRemove},
		{"Thunderbolt", game.AnswerRemove},
		{"Treva's Charm", game.AnswerRemove},
		{"Umbral Juke", game.AnswerRemove | game.AnswerMakesBlocker},
		{"Umezawa's Charm", game.AnswerPump | game.AnswerRemove},
		{"Urza's Rebuff", game.AnswerRemove | game.AnswerRestrict},
		{"Winterflame", game.AnswerRemove | game.AnswerRestrict},
		{"You Happen On a Glade", game.AnswerValue},
		{"You're Ambushed on the Road", game.AnswerSurvive | game.AnswerPump},
		{"You're Confronted by Robbers", game.AnswerRestrict | game.AnswerMakesBlocker},
	} {
		t.Run(r.card, func(t *testing.T) {
			if got := effectstest.SpecNamed(t, r.card).Purpose.Answers; got != r.want {
				t.Errorf("declares %s, want %s", got, r.want)
			}
		})
	}
}
