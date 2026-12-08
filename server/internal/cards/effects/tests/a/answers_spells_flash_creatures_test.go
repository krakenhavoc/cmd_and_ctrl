package testsa

import (
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects/effectstest"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// answers_spells_flash_creatures_test.go — ADR 0009's amendment of
// 2026-10-30 (#4734), slice 6's ninth batch: the catalog's creatures
// with flash. A creature cast at instant speed enters untapped and can
// block, so it declares makes_blocker (sweep ruling 7), as Mouse
// Trapper does. The batch takes flash creatures whose other text does
// nothing as the creature is cast or enters: keywords, triggers on
// later events (attacks, deaths, draws, upkeeps) and activated
// abilities, which declare on their own rows. A creature that can't
// block or enters tapped is left out. Three add remove for what they
// do as they enter: Cloudthresher and Saavik deal damage, and Hixus
// exiles a creature that deals combat damage to you the turn it
// entered.

// TestFlashCreaturesDeclare pins every card of the batch.
func TestFlashCreaturesDeclare(t *testing.T) {
	for _, r := range []struct {
		card string
		want game.Answers
	}{
		{"Agent Venom", game.AnswerMakesBlocker},
		{"Ambush Paratrooper", game.AnswerMakesBlocker},
		{"Ambush Viper", game.AnswerMakesBlocker},
		{"Anafenza, Unyielding Lineage", game.AnswerMakesBlocker},
		{"Appendage Amalgam", game.AnswerMakesBlocker},
		{"Ashcoat Bear", game.AnswerMakesBlocker},
		{"Aven Reedstalker", game.AnswerMakesBlocker},
		{"Benalish Knight", game.AnswerMakesBlocker},
		{"Bold Plagiarist", game.AnswerMakesBlocker},
		{"Bounding Wolf", game.AnswerMakesBlocker},
		{"Brineborn Cutthroat", game.AnswerMakesBlocker},
		{"Captain Marvel, Earth's Protector", game.AnswerMakesBlocker},
		{"Chromium, the Mutable", game.AnswerMakesBlocker},
		{"Cloaked Siren", game.AnswerMakesBlocker},
		{"Cloudthresher", game.AnswerRemove | game.AnswerMakesBlocker},
		{"Crystacean", game.AnswerMakesBlocker},
		{"Darksteel Sentinel", game.AnswerMakesBlocker},
		{"Dawn's Light Archer", game.AnswerMakesBlocker},
		{"Defender of Chaos", game.AnswerMakesBlocker},
		{"Defender of Law", game.AnswerMakesBlocker},
		{"Dimensional Infiltrator", game.AnswerMakesBlocker},
		{"Doc Ock's Henchmen", game.AnswerMakesBlocker},
		{"Drudge Reavers", game.AnswerMakesBlocker},
		{"Edgar, Moonlit Sovereign", game.AnswerMakesBlocker},
		{"Elementalist Adept", game.AnswerMakesBlocker},
		{"Enduring Curiosity", game.AnswerMakesBlocker},
		{"Errant, Street Artist", game.AnswerMakesBlocker},
		{"Faerie Invaders", game.AnswerMakesBlocker},
		{"Faerie Mastermind", game.AnswerMakesBlocker},
		{"Faerie Vandal", game.AnswerMakesBlocker},
		{"Fire Nation Ambushers", game.AnswerMakesBlocker},
		{"Fleetfeather Cockatrice", game.AnswerMakesBlocker},
		{"Galewind Moose", game.AnswerMakesBlocker},
		{"Havenwood Wurm", game.AnswerMakesBlocker},
		{"Hired Blade", game.AnswerMakesBlocker},
		{"Hixus, Prison Warden", game.AnswerRemove | game.AnswerMakesBlocker},
		{"Horizon Chimera", game.AnswerMakesBlocker},
		{"Hussar Patrol", game.AnswerMakesBlocker},
		{"Illusory Ambusher", game.AnswerMakesBlocker},
		{"Illvoi Galeblade", game.AnswerMakesBlocker},
		{"Izzet Staticaster", game.AnswerMakesBlocker},
		{"King Cheetah", game.AnswerMakesBlocker},
		{"Kolinahr Priest", game.AnswerMakesBlocker},
		{"Living Tempest", game.AnswerMakesBlocker},
		{"Lochmere Serpent", game.AnswerMakesBlocker},
		{"Masked Blackguard", game.AnswerMakesBlocker},
		{"Merfolk of the Depths", game.AnswerMakesBlocker},
		{"Mischievous Sneakling", game.AnswerMakesBlocker},
		{"Needlebug", game.AnswerMakesBlocker},
		{"Nephalia Seakite", game.AnswerMakesBlocker},
		{"Nimble Pilferer", game.AnswerMakesBlocker},
		{"Nymris, Oona's Trickster", game.AnswerMakesBlocker},
		{"Otherworldly Escort", game.AnswerMakesBlocker},
		{"Plumeveil", game.AnswerMakesBlocker},
		{"Pouncing Cheetah", game.AnswerMakesBlocker},
		{"Raging Kavu", game.AnswerMakesBlocker},
		{"Research Thief", game.AnswerMakesBlocker},
		{"Riptide Turtle", game.AnswerMakesBlocker},
		{"Saavik, Stoic Student", game.AnswerRemove | game.AnswerMakesBlocker},
		{"Sentinels of Glen Elendra", game.AnswerMakesBlocker},
		{"Shadow Kin", game.AnswerMakesBlocker},
		{"Shambleshark", game.AnswerMakesBlocker},
		{"Shielded Aether Thief", game.AnswerMakesBlocker},
		{"Simian Grunts", game.AnswerMakesBlocker},
		{"Skylasher", game.AnswerMakesBlocker},
		{"Skyline Predator", game.AnswerMakesBlocker},
		{"Slitherwisp", game.AnswerMakesBlocker},
		{"Spectacular Spider-Man", game.AnswerMakesBlocker},
		{"Spectral Sailor", game.AnswerMakesBlocker},
		{"Sphinx of Forgotten Lore", game.AnswerMakesBlocker},
		{"Spire Monitor", game.AnswerMakesBlocker},
		{"Stormrider Spirit", game.AnswerMakesBlocker},
		{"Swift Spinner", game.AnswerMakesBlocker},
		{"Tangle Spider", game.AnswerMakesBlocker},
		{"The Unagi of Kyoshi Island", game.AnswerMakesBlocker},
		{"Tigra, Feline Fury", game.AnswerMakesBlocker},
		{"Trapjaw Kelpie", game.AnswerMakesBlocker},
		{"Unrooted Ancestor", game.AnswerMakesBlocker},
		{"Vexing Gull", game.AnswerMakesBlocker},
		{"Wind Strider", game.AnswerMakesBlocker},
		{"Wolfir Avenger", game.AnswerMakesBlocker},
		{"Wrangler of the Damned", game.AnswerMakesBlocker},
		{"Wydwen, the Biting Gale", game.AnswerMakesBlocker},
		{"Zareth San, the Trickster", game.AnswerMakesBlocker},
		{"Zealous Guardian", game.AnswerMakesBlocker},
	} {
		t.Run(r.card, func(t *testing.T) {
			if got := effectstest.SpecNamed(t, r.card).Purpose.Answers; got != r.want {
				t.Errorf("declares %s, want %s", got, r.want)
			}
		})
	}
}
