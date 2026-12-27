package testsl

import (
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// Every card with a static row in layers 3 to 5 and a later-layer row that
// does not carry on once the source loses its abilities (CR 613.6, #9116).
// One printed sentence uses effects.OnePrintedEffect and is not listed; a card
// here has been read, and its rows are apart for the reason given.
var laterLayerRowsThatStop = map[string][]string{
	"separate printed abilities": {
		"Adaptive Automaton", "Aerial Modification", "Ashaya, Soul of the Wild", "Borg Cube", "Borg Scout Sphere",
		"Class-4 Tactical Cube", "Coalition Flag", "Dragoon's Lance", "Dralnu's Crusade",
		"Dune Chanter", "Earl of Squirrel", "Graaz, Unstoppable Juggernaut", "Heliod, God of the Sun", "Hish of the Snake Cult",
		"I.K.S. Negh'Var, Imperial Flagship", "Inspirit, Flagship Vessel", "Iroas, God of Victory", "K'Vort-Class Raider",
		"Khod, Etlan Shiis Envoy", "Land Station", "Last Voyage of the _____", "Lumen-Class Frigate", "Nylea, God of the Hunt",
		"Oni Possession", "Phenax, God of Deception", "Purphoros, Bronze-Blooded", "Romulan Bird-of-Prey",
		"Sarcophagus, Ship of the Dead", "Swampbenders", "The Seriema", "Uthros Research Craft",
		"Lifecraft Engine", "Luxior and Shadowspear", "Luxior, Giada's Gift", "Rimefeather Owl", "Rin and Seri, Inseparabler",
		"Roshan, Hidden Magister", "Siege Modification", "Slivdrazi Monstrosity", "Stormtide Leviathan", "The Flesh Is Weak",
		"Thran Portal",
	},
	"becoming an Aura is the licid's own effect, what the Aura grants is another ability": {
		"Calming Licid", "Convulsing Licid", "Corrupting Licid", "Dominating Licid", "Enraging Licid", "Flanking Licid",
		"Gliding Licid", "Leeching Licid", "Nurturing Licid", "Quickening Licid", "Stinging Licid", "Tempting Licid",
		"Transmogrifying Licid",
	},
	"a plane, scheme or vanguard, which nothing makes lose its abilities": {
		"Event Horizon", "Karn", "Onakke Catacomb", "Sixth Stage of Magic Design", "Stroopwafel Cafe", "The Food Court",
	},
	"a choice made as it entered, not a static ability": {"Primal Clay"},
	"does nothing in a game":                            {"Everyone's an Impostor"},
}

func TestLaterLayerRowsThatStopWithTheirSourceAreListed(t *testing.T) {
	listed := map[string]bool{}
	for _, names := range laterLayerRowsThatStop {
		for _, n := range names {
			listed[n] = true
		}
	}
	found := map[string]bool{}
	for s := range effects.Each() {
		first := game.Layer7PT
		for _, st := range s.Static {
			if st.Layer >= game.Layer3Text {
				first = min(first, st.Layer)
			}
		}
		if first > game.Layer5Color {
			continue
		}
		stops := ""
		for _, st := range s.Static {
			// Abilities are lost in layer 6; a row before that has applied.
			if st.Layer >= game.Layer6Ability && !st.ContinuesAfterRemoval {
				stops = st.Label
			}
		}
		if stops != "" && !listed[s.Name] {
			t.Errorf("%s: the row %q stops when the source loses its abilities; if it is part of the same printed sentence as the earlier-layer row use OnePrintedEffect, otherwise list the card", s.Name, stops)
		}
		if stops != "" {
			found[s.Name] = true
		}
	}
	for n := range listed {
		if !found[n] {
			t.Errorf("%s is listed, but has no such row", n)
		}
	}
}
