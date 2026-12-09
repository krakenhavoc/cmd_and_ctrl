package testsa

import (
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects/effectstest"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// answers_spells_defence_test.go — ADR 0009's amendment of 2026-10-30
// (#4734), slice 6's eighteenth batch: defensive and tempo instants.
// A tap, a "doesn't untap", a stun counter, "can't attack or block" or
// "can't cast spells" is restrict (sweep ruling 14); a damage shield is
// prevent; hexproof, shroud and protection are protect; a blink, phasing
// out, regeneration, indestructible or returning your own permanent
// that died this turn is survive; graveyard exile or reordering is
// graveyard; a spell whose cost sacrifices a creature is sac_outlet.
// Bouncing one of yours and one of theirs is remove|survive; "damage
// can't be prevented" and "can't be regenerated" stay remove. Card
// draw with no board effect is value. Fog stays undeclared on purpose:
// internal/legal pins it as the undeclared cast.

// TestDefensiveInstantsDeclare pins every card of the batch.
func TestDefensiveInstantsDeclare(t *testing.T) {
	for _, r := range []struct {
		card string
		want game.Answers
	}{
		{"A Good Day to Pie", game.AnswerRestrict},
		{"Abeyance", game.AnswerRestrict},
		{"Aether Tradewinds", game.AnswerSurvive | game.AnswerRemove},
		{"Alchemist's Retrieval", game.AnswerSurvive | game.AnswerRemove},
		{"Apostle's Blessing", game.AnswerProtect},
		{"Assimilate the Wounded", game.AnswerGraveyard},
		{"Autumn's Veil", game.AnswerProtect},
		{"Batwing Brume", game.AnswerPrevent},
		{"Blessed Breath", game.AnswerProtect},
		{"Blinding Beam", game.AnswerRestrict},
		{"Blustersquall", game.AnswerRestrict},
		{"Brought Back", game.AnswerSurvive},
		{"Burnt Offering", game.AnswerSacOutlet},
		{"Candles' Glow", game.AnswerPrevent},
		{"Center Soul", game.AnswerProtect},
		{"Change of Heart", game.AnswerRestrict},
		{"Chant of Vitu-Ghazi", game.AnswerPrevent},
		{"Chilling Grasp", game.AnswerRestrict},
		{"Choking Tethers", game.AnswerRestrict},
		{"Clever Concealment", game.AnswerSurvive},
		{"Cling to Dust", game.AnswerGraveyard},
		{"Cloudshift", game.AnswerSurvive},
		{"Constant Mists", game.AnswerPrevent},
		{"Continue?", game.AnswerSurvive},
		{"Corrupted Conviction", game.AnswerSacOutlet},
		{"Cosmic Intervention", game.AnswerSurvive},
		{"Costly Plunder", game.AnswerSacOutlet},
		{"Decision Paralysis", game.AnswerRestrict},
		{"Deep Wood", game.AnswerPrevent},
		{"Defiling Tears", game.AnswerSurvive},
		{"Dispatch", game.AnswerRemove | game.AnswerRestrict},
		{"Divine Resilience", game.AnswerSurvive},
		{"Donatello's Science Lesson", game.AnswerRestrict},
		{"Dredge", game.AnswerSacOutlet},
		{"Eerie Interlude", game.AnswerSurvive},
		{"Embolden", game.AnswerPrevent},
		{"Emerge Unscathed", game.AnswerProtect},
		{"Encircling Fissure", game.AnswerPrevent},
		{"Ensnare", game.AnswerRestrict},
		{"Ethereal Grasp", game.AnswerRestrict},
		{"Eviscerator's Insight", game.AnswerSacOutlet},
		{"Falling Timber", game.AnswerPrevent},
		{"Falter", game.AnswerRestrict},
		{"Fend Off", game.AnswerPrevent},
		{"Festival of the Guildpact", game.AnswerPrevent},
		{"Flare of Fortitude", game.AnswerProtect | game.AnswerSurvive},
		{"Flaring Pain", game.AnswerRemove},
		{"Framed!", game.AnswerRestrict},
		{"Frost Breath", game.AnswerRestrict},
		{"Frostveil Ambush", game.AnswerRestrict},
		{"Gigadrowse", game.AnswerRestrict},
		{"Gilded Light", game.AnswerProtect},
		{"Glyph of Delusion", game.AnswerRestrict},
		{"Grave Consequences", game.AnswerGraveyard},
		{"Grave Expectations", game.AnswerGraveyard},
		{"Gravebind", game.AnswerRemove},
		{"Grip of the Roil", game.AnswerRestrict},
		{"Heavy Fog", game.AnswerPrevent},
		{"Homesickness", game.AnswerRestrict},
		{"Icy Blast", game.AnswerRestrict},
		{"Imaginary Threats", game.AnswerRestrict},
		{"Invisible Force Field", game.AnswerSurvive},
		{"Malakir Rebirth", game.AnswerSurvive},
		{"Mandate of Peace", game.AnswerRestrict},
		{"March of Swirling Mist", game.AnswerSurvive},
		{"Mask of the Mimic", game.AnswerSacOutlet},
		{"Meditate", game.AnswerValue},
		{"Memory Plunder", game.AnswerValue},
		{"Mental Modulation", game.AnswerRestrict},
		{"Misinformation", game.AnswerGraveyard},
		{"Moment of Silence", game.AnswerRestrict},
		{"Momentous Fall", game.AnswerSacOutlet},
		{"Moonhold", game.AnswerRestrict},
		{"Nasty End", game.AnswerSacOutlet},
		{"Not Dead After All", game.AnswerSurvive},
		{"Nurgle's Conscription", game.AnswerGraveyard | game.AnswerMakesBlocker},
		{"Obscuring Haze", game.AnswerPrevent},
		{"Off Balance", game.AnswerRestrict},
		{"Orim's Chant", game.AnswerRestrict},
		{"Orim's Cure", game.AnswerPrevent},
		{"Panic", game.AnswerRestrict},
		{"Peel Out", game.AnswerPrevent},
		{"Peel from Reality", game.AnswerSurvive | game.AnswerRemove},
		{"Permafrost Trap", game.AnswerRestrict},
		{"Plagiarize", game.AnswerValue},
		{"Plumb the Forbidden", game.AnswerSacOutlet},
		{"Plunder the Trollshaws", game.AnswerValue},
		{"Plunge into Darkness", game.AnswerSacOutlet},
		{"Pollen Lullaby", game.AnswerPrevent | game.AnswerRestrict},
		{"Pollen Remedy", game.AnswerPrevent},
		{"Prismatic Strands", game.AnswerPrevent},
		{"Rapier Wit", game.AnswerRestrict},
		{"Ravenous Trap", game.AnswerGraveyard},
		{"Reality Ripple", game.AnswerSurvive},
		{"Reckoner's Bargain", game.AnswerSacOutlet},
		{"Redeem the Lost", game.AnswerProtect},
		{"Reknit", game.AnswerSurvive},
		{"Remedy", game.AnswerPrevent},
		{"Repopulate", game.AnswerGraveyard},
		{"Rescue from the Underworld", game.AnswerSacOutlet},
		{"Respite", game.AnswerPrevent},
		{"Restoration Magic", game.AnswerProtect | game.AnswerSurvive},
		{"Revealing Wind", game.AnswerPrevent},
		{"Rime Chill", game.AnswerRestrict},
		{"Rite of Undoing", game.AnswerSurvive | game.AnswerRemove},
		{"Royal Treatment", game.AnswerProtect},
		{"Sacrifice", game.AnswerSacOutlet},
		{"Sail into the West", game.AnswerGraveyard},
		{"Scrollshift", game.AnswerSurvive},
		{"Secrets of the Key", game.AnswerValue},
		{"Send to Sleep", game.AnswerRestrict},
		{"Sheltering Word", game.AnswerProtect},
		{"Shoving Match", game.AnswerRestrict},
		{"Shred Memory", game.AnswerGraveyard},
		{"Siren's Ruse", game.AnswerSurvive},
		{"Sivvi's Ruse", game.AnswerPrevent},
		{"Snag", game.AnswerPrevent},
		{"Snow Day", game.AnswerRestrict},
		{"Spare from Evil", game.AnswerProtect},
		{"Stall for Time", game.AnswerRestrict},
		{"Stave Off", game.AnswerProtect},
		{"Succumb to the Cold", game.AnswerRestrict},
		{"Sudden Salvation", game.AnswerSurvive},
		{"Sudden Storm", game.AnswerRestrict},
		{"Suffer the Past", game.AnswerGraveyard},
		{"Sunfire Balm", game.AnswerPrevent},
		{"Tamiyo's Safekeeping", game.AnswerProtect | game.AnswerSurvive},
		{"Teferi's Reproach", game.AnswerProtect | game.AnswerSurvive},
		{"Temporal Tribulation", game.AnswerSurvive},
		{"Time and Tide", game.AnswerSurvive},
		{"Trap the Trespassers", game.AnswerRestrict},
		{"Treacherous Greed", game.AnswerSacOutlet},
		{"Turnabout", game.AnswerRestrict | game.AnswerCombatGrant},
		{"Ultimate Magic: Holy", game.AnswerSurvive | game.AnswerPrevent},
		{"Village Rites", game.AnswerSacOutlet},
		{"Vision Charm", game.AnswerSurvive},
		{"Waterbender's Restoration", game.AnswerSurvive},
		{"Wicked Slumber", game.AnswerRestrict},
		{"Will of the Naga", game.AnswerRestrict},
		{"Worthy Cause", game.AnswerSacOutlet},
		{"You See a Guard Approach", game.AnswerProtect | game.AnswerRestrict},
	} {
		t.Run(r.card, func(t *testing.T) {
			if got := effectstest.SpecNamed(t, r.card).Purpose.Answers; got != r.want {
				t.Errorf("declares %s, want %s", got, r.want)
			}
		})
	}
}
