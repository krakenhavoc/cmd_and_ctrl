package testsa

import (
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects/effectstest"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// answers_spells_burn_test.go — ADR 0009's amendment of 2026-10-30
// (#4734), slice 6's fifth batch: the catalog's plain damage instants.
// Each declares remove, as Lightning Bolt does: damage to a target, to
// each creature or to each opponent, and the fights and bites that have
// a creature you control deal damage to one you don't. remove keeps
// today's windows, so no stop is lost. Riders that answer nothing
// (draw, loot, life, mana, a Food or Blood token) add nothing. Two cards
// add a kind: Lightning Colt is an instant creature (makes_blocker, sweep
// ruling 7), and Resolute Rejection's target loses all abilities
// (restrict). Equal Treatment, which only raises damage, is left out.

// TestDamageInstantsDeclare pins every card of the batch.
func TestDamageInstantsDeclare(t *testing.T) {
	for _, r := range []struct {
		card string
		want game.Answers
	}{
		{"Arrows of Justice", game.AnswerRemove},
		{"Artillery Blast", game.AnswerRemove},
		{"Aura Barbs", game.AnswerRemove},
		{"Bitter Downfall", game.AnswerRemove},
		{"Bituminous Blast", game.AnswerRemove},
		{"Blastfire Bolt", game.AnswerRemove},
		{"Breath Weapon", game.AnswerRemove},
		{"Breath of Malfegor", game.AnswerRemove},
		{"Bring Low", game.AnswerRemove},
		{"Broadside Barrage", game.AnswerRemove},
		{"Chandra's Outrage", game.AnswerRemove},
		{"Command the Storm", game.AnswerRemove},
		{"Concentrated Fire", game.AnswerRemove},
		{"Consuming Corruption", game.AnswerRemove},
		{"Cosmium Blast", game.AnswerRemove},
		{"Crackling Doom", game.AnswerRemove},
		{"Crushing Pain", game.AnswerRemove},
		{"Cunning Strike", game.AnswerRemove},
		{"Deadly Riposte", game.AnswerRemove},
		{"Delayed Blast Fireball", game.AnswerRemove},
		{"Demon Bolt", game.AnswerRemove},
		{"Divine Arrow", game.AnswerRemove},
		{"Dual Shot", game.AnswerRemove},
		{"Electrify", game.AnswerRemove},
		{"Ember Shot", game.AnswerRemove},
		{"Explosive Welcome", game.AnswerRemove},
		{"Extended Absence", game.AnswerRemove},
		{"Fatal Blow", game.AnswerRemove},
		{"Fault Line", game.AnswerRemove},
		{"Fell the Pheasant", game.AnswerRemove},
		{"Fiery Cannonade", game.AnswerRemove},
		{"Fire and Brimstone", game.AnswerRemove},
		{"Fires of Undeath", game.AnswerRemove},
		{"First Volley", game.AnswerRemove},
		{"Flame Burst", game.AnswerRemove},
		{"Flame Javelin", game.AnswerRemove},
		{"Flame Sweep", game.AnswerRemove},
		{"Flaming Gambit", game.AnswerRemove},
		{"Flare", game.AnswerRemove},
		{"Focus Fire", game.AnswerRemove},
		{"Frantic Firebolt", game.AnswerRemove},
		{"Fry", game.AnswerRemove},
		{"Fuel the Flames", game.AnswerRemove},
		{"Galvanic Bombardment", game.AnswerRemove},
		{"Galvanize", game.AnswerRemove},
		{"Geistflame", game.AnswerRemove},
		{"Guerrilla Tactics", game.AnswerRemove},
		{"Gut Shot", game.AnswerRemove},
		{"Heat Ray", game.AnswerRemove},
		{"Heated Debate", game.AnswerRemove},
		{"Hexgold Slash", game.AnswerRemove},
		{"Hidetsugu's Second Rite", game.AnswerRemove},
		{"Homing Lightning", game.AnswerRemove},
		{"Howling Gale", game.AnswerRemove},
		{"Hungry Flames", game.AnswerRemove},
		{"Inferno", game.AnswerRemove},
		{"Inflame", game.AnswerRemove},
		{"Iron Verdict", game.AnswerRemove},
		{"Jaya's Greeting", game.AnswerRemove},
		{"Joust Through", game.AnswerRemove},
		{"Kabira Takedown", game.AnswerRemove},
		{"Kami's Flare", game.AnswerRemove},
		{"Kindle", game.AnswerRemove},
		{"Knockout Blow", game.AnswerRemove},
		{"Lens Flare", game.AnswerRemove},
		{"Lightning Colt", game.AnswerRemove | game.AnswerMakesBlocker},
		{"Lightning Dart", game.AnswerRemove},
		{"Lunge", game.AnswerRemove},
		{"Magmaquake", game.AnswerRemove},
		{"Magmatic Sinkhole", game.AnswerRemove},
		{"Magnificent End", game.AnswerRemove},
		{"Marvelous Melee", game.AnswerRemove},
		{"Misthios's Fury", game.AnswerRemove},
		{"Moonrager's Slash", game.AnswerRemove},
		{"Needle Drop", game.AnswerRemove},
		{"Neonate's Rush", game.AnswerRemove},
		{"Pierce the Sky", game.AnswerRemove},
		{"Pit Fight", game.AnswerRemove},
		{"Polliwallop", game.AnswerRemove},
		{"Psionic Blast", game.AnswerRemove},
		{"Puncture Blast", game.AnswerRemove},
		{"Punish the Enemy", game.AnswerRemove},
		{"Punishing Punch", game.AnswerRemove},
		{"Quarrel", game.AnswerRemove},
		{"Reciprocate", game.AnswerRemove},
		{"Rending Flame", game.AnswerRemove},
		{"Rending Volley", game.AnswerRemove},
		{"Resolute Rejection", game.AnswerRemove | game.AnswerRestrict},
		{"Retaliate", game.AnswerRemove},
		{"Rhystic Lightning", game.AnswerRemove},
		{"Righteous Blow", game.AnswerRemove},
		{"Sacred Fire", game.AnswerRemove},
		{"Sagittars' Volley", game.AnswerRemove},
		{"Sandblast", game.AnswerRemove},
		{"Sarkhan's Scorn", game.AnswerRemove},
		{"Scattershot", game.AnswerRemove},
		{"Sear", game.AnswerRemove},
		{"Searing Blaze", game.AnswerRemove},
		{"Searing Blood", game.AnswerRemove},
		{"Seismic Shudder", game.AnswerRemove},
		{"Self-Destruct", game.AnswerRemove},
		{"Shake the Foundations", game.AnswerRemove},
		{"Shower of Sparks", game.AnswerRemove},
		{"Sizzling Barrage", game.AnswerRemove},
		{"Slash of Talons", game.AnswerRemove},
		{"Soul's Fire", game.AnswerRemove},
		{"Spark Spray", game.AnswerRemove},
		{"Squall Line", game.AnswerRemove},
		{"Squash", game.AnswerRemove},
		{"Staggershock", game.AnswerRemove},
		{"Starfall", game.AnswerRemove},
		{"Starstorm", game.AnswerRemove},
		{"Sudden Shock", game.AnswerRemove},
		{"Sulfurous Blast", game.AnswerRemove},
		{"Super-Duper Death Ray", game.AnswerRemove},
		{"Synchronized Spellcraft", game.AnswerRemove},
		{"Thing Swing", game.AnswerRemove},
		{"Thunder Salvo", game.AnswerRemove},
		{"Torch Breath", game.AnswerRemove},
		{"Traumatic Critique", game.AnswerRemove},
		{"Truck Toss", game.AnswerRemove},
		{"Ultimate Alliance", game.AnswerRemove},
		{"Unleash Shell", game.AnswerRemove},
		{"Vampires' Vengeance", game.AnswerRemove},
		{"Void Helix", game.AnswerRemove},
		{"Volcanic Fallout", game.AnswerRemove},
		{"Volcanic Geyser", game.AnswerRemove},
		{"Volcanic Offering", game.AnswerRemove},
		{"Wanderer's Intervention", game.AnswerRemove},
		{"Warleader's Helix", game.AnswerRemove},
		{"Welding Sparks", game.AnswerRemove},
		{"Windstorm", game.AnswerRemove},
		{"Winter's Intervention", game.AnswerRemove},
		{"Wisecrack", game.AnswerRemove},
		{"Wizard's Lightning", game.AnswerRemove},
		{"Wrath of the Bloodmane", game.AnswerRemove},
	} {
		t.Run(r.card, func(t *testing.T) {
			if got := effectstest.SpecNamed(t, r.card).Purpose.Answers; got != r.want {
				t.Errorf("declares %s, want %s", got, r.want)
			}
		})
	}
}
