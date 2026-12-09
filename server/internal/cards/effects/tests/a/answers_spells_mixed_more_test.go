package testsa

import (
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects/effectstest"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// answers_spells_mixed_more_test.go — ADR 0009's amendment of
// 2026-10-30 (#4734), slice 6's twenty-second batch: instants that mix
// kinds other than removal — a pump with indestructibility or a
// return-when-it-dies, a token maker with a tap, a hexproof grant with
// an untap, a reanimation with haste, or a modal spell whose modes
// cross kinds. Each declares the union of what its clauses can give
// (sweep ruling 4): pump, survive, protect, prevent, combat_grant,
// restrict, graveyard, sac_outlet and makes_blocker for untapped
// creature tokens or a creature put onto the battlefield (ruling 7);
// amass is pump|makes_blocker (ruling 15). A mass bounce or an edict
// is remove; draw-and-ramp with no board effect is value.

// TestMixedInstantsDeclare pins every card of the batch.
func TestMixedInstantsDeclare(t *testing.T) {
	for _, r := range []struct {
		card string
		want game.Answers
	}{
		{"Abnormal Endurance", game.AnswerSurvive | game.AnswerPump},
		{"Adverse Conditions", game.AnswerRestrict | game.AnswerMakesBlocker},
		{"Ajani's Presence", game.AnswerSurvive | game.AnswerPump},
		{"And They Shall Know No Fear", game.AnswerSurvive | game.AnswerPump},
		{"Angelic Favor", game.AnswerMakesBlocker},
		{"Armor of Shadows", game.AnswerSurvive | game.AnswerPump},
		{"Baloth Cage Trap", game.AnswerMakesBlocker},
		{"Benevolent Offering", game.AnswerMakesBlocker},
		{"Blacksmith's Skill", game.AnswerProtect | game.AnswerSurvive | game.AnswerPump},
		{"Blessed Defiance", game.AnswerPump | game.AnswerCombatGrant | game.AnswerMakesBlocker},
		{"Boon of Erebos", game.AnswerSurvive | game.AnswerPump},
		{"Break of Day", game.AnswerSurvive | game.AnswerPump},
		{"Built to Last", game.AnswerSurvive | game.AnswerPump},
		{"Butcher's Glee", game.AnswerSurvive | game.AnswerPump | game.AnswerCombatGrant},
		{"Carrion", game.AnswerSacOutlet | game.AnswerMakesBlocker},
		{"Collective Override", game.AnswerMakesBlocker},
		{"Commence the Endgame", game.AnswerPump | game.AnswerMakesBlocker},
		{"Confront the Assault", game.AnswerMakesBlocker},
		{"Cosmic Rebirth", game.AnswerMakesBlocker},
		{"Crumb and Get It", game.AnswerSurvive | game.AnswerPump},
		{"Curious Herd", game.AnswerMakesBlocker},
		{"Dark Triumph", game.AnswerPump | game.AnswerSacOutlet},
		{"Defend the Rider", game.AnswerProtect | game.AnswerSurvive | game.AnswerMakesBlocker},
		{"Demonic Gifts", game.AnswerSurvive | game.AnswerPump},
		{"Demoralize", game.AnswerRestrict | game.AnswerCombatGrant},
		{"Diabolical Salvation", game.AnswerMakesBlocker},
		{"Djeru's Resolve", game.AnswerPrevent | game.AnswerCombatGrant},
		{"Dream's Grip", game.AnswerRestrict | game.AnswerCombatGrant},
		{"Ebony Charm", game.AnswerGraveyard | game.AnswerCombatGrant},
		{"Essence Flux", game.AnswerSurvive | game.AnswerPump},
		{"Ethereal Ambush", game.AnswerMakesBlocker},
		{"Even the Odds", game.AnswerMakesBlocker},
		{"Exotic Pets", game.AnswerMakesBlocker},
		{"Faebloom Trick", game.AnswerRestrict | game.AnswerMakesBlocker},
		{"Fake Your Own Death", game.AnswerSurvive | game.AnswerPump},
		{"Fated Intervention", game.AnswerMakesBlocker},
		{"Felonious Rage", game.AnswerPump | game.AnswerCombatGrant | game.AnswerMakesBlocker},
		{"Fleeting Reflection", game.AnswerProtect | game.AnswerCombatGrant},
		{"Gaea's Gift", game.AnswerProtect | game.AnswerSurvive | game.AnswerPump | game.AnswerCombatGrant},
		{"Gilt-Leaf Ambush", game.AnswerCombatGrant | game.AnswerMakesBlocker},
		{"Gorilla Tactics", game.AnswerMakesBlocker},
		{"Grave Birthing", game.AnswerGraveyard | game.AnswerMakesBlocker},
		{"Grim Return", game.AnswerMakesBlocker},
		{"Growth Spiral", game.AnswerValue},
		{"Illusionist's Gambit", game.AnswerPrevent | game.AnswerCombatGrant},
		{"Infuse with Vitality", game.AnswerSurvive | game.AnswerCombatGrant},
		{"Inspiring Call", game.AnswerSurvive | game.AnswerPump},
		{"Join Shields", game.AnswerProtect | game.AnswerSurvive | game.AnswerCombatGrant},
		{"Joint Exploration", game.AnswerValue},
		{"Karametra's Blessing", game.AnswerProtect | game.AnswerSurvive | game.AnswerPump},
		{"Kindred Summons", game.AnswerMakesBlocker},
		{"Macabre Mockery", game.AnswerPump | game.AnswerGraveyard | game.AnswerCombatGrant | game.AnswerMakesBlocker},
		{"Masterful Replication", game.AnswerMakesBlocker},
		{"Mutational Advantage", game.AnswerProtect | game.AnswerSurvive | game.AnswerPump | game.AnswerPrevent},
		{"Necrobite", game.AnswerSurvive | game.AnswerCombatGrant},
		{"Oblivion's Hunger", game.AnswerSurvive | game.AnswerPump},
		{"Occult Epiphany", game.AnswerMakesBlocker},
		{"Pact of the Titan", game.AnswerMakesBlocker},
		{"Pain 101", game.AnswerSurvive | game.AnswerCombatGrant},
		{"Perplexing Test", game.AnswerRemove},
		{"Presumed Dead", game.AnswerSurvive | game.AnswerPump},
		{"Rally for the Throne", game.AnswerMakesBlocker},
		{"Resistance Reunited", game.AnswerSurvive | game.AnswerPump},
		{"Reweave", game.AnswerRemove},
		{"Rotten Reunion", game.AnswerGraveyard | game.AnswerMakesBlocker},
		{"Run Wild", game.AnswerSurvive | game.AnswerCombatGrant},
		{"Savage Summoning", game.AnswerProtect | game.AnswerPump},
		{"Scales of Shale", game.AnswerSurvive | game.AnswerPump | game.AnswerCombatGrant},
		{"Scarblade's Malice", game.AnswerCombatGrant | game.AnswerMakesBlocker},
		{"Scars of the Veteran", game.AnswerPump | game.AnswerPrevent},
		{"Scintillating Encore", game.AnswerSurvive | game.AnswerPump},
		{"Secret Identity", game.AnswerProtect | game.AnswerPump | game.AnswerCombatGrant},
		{"Shields Up!", game.AnswerProtect | game.AnswerSurvive | game.AnswerPump},
		{"Sift Through Sands", game.AnswerValue},
		{"Silkguard", game.AnswerProtect | game.AnswerPump},
		{"Slip Out the Back", game.AnswerSurvive | game.AnswerPump},
		{"Smuggler's Surprise", game.AnswerProtect | game.AnswerSurvive | game.AnswerMakesBlocker},
		{"Sphinx's Approach", game.AnswerValue},
		{"Spiritual Visit", game.AnswerMakesBlocker},
		{"Stone Idol Trap", game.AnswerMakesBlocker},
		{"Strength of Arms", game.AnswerPump | game.AnswerMakesBlocker},
		{"Summoning Trap", game.AnswerMakesBlocker},
		{"Supernatural Stamina", game.AnswerSurvive | game.AnswerPump},
		{"Supper for Spiders", game.AnswerMakesBlocker},
		{"Swell of Growth", game.AnswerPump},
		{"Take the Bait", game.AnswerPrevent | game.AnswerCombatGrant},
		{"Tend the Pests", game.AnswerSacOutlet | game.AnswerMakesBlocker},
		{"Three Tree Battalion", game.AnswerPump | game.AnswerMakesBlocker},
		{"Thrilling Encore", game.AnswerMakesBlocker},
		{"Time Lord Regeneration", game.AnswerSurvive},
		{"Treacherous Urge", game.AnswerCombatGrant | game.AnswerMakesBlocker},
		{"Triton Tactics", game.AnswerPump | game.AnswerRestrict | game.AnswerCombatGrant},
		{"Turn Inside Out", game.AnswerPump | game.AnswerMakesBlocker},
		{"Unfathomable Truths", game.AnswerMakesBlocker},
		{"Unnatural Endurance", game.AnswerSurvive | game.AnswerPump},
		{"Veil of Secrecy", game.AnswerProtect | game.AnswerCombatGrant},
		{"Vincent's Limit Break", game.AnswerSurvive | game.AnswerPump},
		{"Vines of Vastwood", game.AnswerProtect | game.AnswerPump},
		{"Wall Off", game.AnswerMakesBlocker},
		{"Warm Welcome", game.AnswerValue},
		{"Waylay", game.AnswerMakesBlocker},
		{"White Sun's Zenith", game.AnswerMakesBlocker},
		{"Wicked Reward", game.AnswerPump | game.AnswerSacOutlet},
		{"Wild Shape", game.AnswerProtect | game.AnswerPump},
		{"You Come to the Gnoll Camp", game.AnswerPump | game.AnswerRestrict},
		{"You Look Upon the Tarrasque", game.AnswerSurvive | game.AnswerPump | game.AnswerPrevent},
	} {
		t.Run(r.card, func(t *testing.T) {
			if got := effectstest.SpecNamed(t, r.card).Purpose.Answers; got != r.want {
				t.Errorf("declares %s, want %s", got, r.want)
			}
		})
	}
}
