package testsr

import (
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
)

// radical_idea_draws_7983_test.go — #7983 (judged65): instants and
// sorceries whose printed text has an unconditional "Draw a card." (or
// "Draw two / three cards.") line, and a declared Purpose with no Draws.
// The heuristic prices a spell by its declared purpose, so Radical Idea's
// jump-start read as a discard for nothing (366 offers, 4 casts in 24
// games). Each now declares the cards its controller draws.

func TestPlainDrawSpellsDeclareTheirDraws7983(t *testing.T) {
	for _, c := range []struct {
		name, oracleID string
		draws          int
	}{
		{"Airbending Lesson", "e101b744-9175-4aa5-bf80-d6944359e538", 1},
		{"Benefactor's Draught", "85113e73-26f7-4938-b7a7-607e704af0ca", 1},
		{"Borne Upon a Wind", "ce19962d-94f9-4b2b-b668-963c0acce308", 1},
		{"Carom", "05775dea-d7f0-4e0b-af4d-ba8d320dc4c0", 1},
		{"Cerulean Wisps", "a6605c50-558e-417c-8c75-6c45b06d6e13", 1},
		{"Chill of the Grave", "2ee4f7ba-7238-44b5-8315-9f50502ed796", 1},
		{"Corrupted Conviction", "b45e35df-9032-4482-89a6-c7c50c6d0a79", 2},
		{"Council's Deliberation", "3280488d-e94b-4d53-b279-c32ed711d4bc", 1},
		{"Cremate", "c6a2e410-b182-48d1-aeb2-bc8de27e9cd2", 1},
		{"Cryogenic Stasis", "846ba66c-a4eb-4d00-a0f1-d9f9524b9695", 1},
		{"Demand Answers", "c11e84a1-dbda-429b-8cd6-fd0deaefc689", 2},
		{"Determined", "df39fbee-6ddc-4733-a32e-cdaf369ecccf#1", 1},
		{"Dream Fracture", "c5843d13-855f-41dd-ac13-3c7f7e18bb39", 1},
		{"Electric Revelation", "c92af0f4-e5f1-4731-a781-b2ca360867a7", 2},
		{"Electrolyze", "07b222d7-24f2-4994-9004-ff6672ebe161", 1},
		{"Energybending", "c4c1e49d-5f14-486c-acf2-1952512b12b2", 1},
		{"Exclude", "a8c9f91a-b1e7-451d-b6db-ae865e2b853c", 1},
		{"Glimpse of Freedom", "02d78e76-8151-4851-bb4e-e0a1fa98756f", 1},
		{"Grave Consequences", "435c8d98-9fa3-40d8-9b7c-32474099e08e", 1},
		{"Grip of Amnesia", "0144d9bb-d3cb-4c23-b133-6653d7c3a76d", 1},
		{"Grip of the Roil", "c3c87292-2fc8-4759-b7b6-18a8b539b5d1", 1},
		{"Hieroglyphic Illumination", "60e358ec-eb11-4a16-a0ae-b7c064a8ea6c", 2},
		{"Hithlain Knots", "2c80fc55-86a0-403e-82ce-09ee03095d8a", 1},
		{"Ice", "ae92942b-919c-4ea9-b693-85fcef765d5a#1", 1},
		{"Illusion of Choice", "e3ad9287-ef13-4b66-9df8-b17e15bb4b0f", 1},
		{"Laquatus's Disdain", "68f330ca-8279-46c5-900d-a9b443676104", 1},
		{"Laughing Mad", "4f65e6a9-0d90-44b9-9b76-00814db2dbd8", 2},
		{"Mind Transfer Protocol", "0d80d0f7-a436-431c-a54e-e7dd7dbba8de", 1},
		{"Out of the Way", "9300874a-32a9-4869-b3e1-1b996403df4e", 1},
		{"Peek", "873abbf4-c9b5-4b8f-8cd0-613cf3b9b1d5", 1},
		{"Ponder", "02090581-61aa-4348-ad57-451be8ee91c2", 1},
		{"Pop Quiz", "dda9ac6c-1ab2-4f77-b499-f03d587163d8", 1},
		{"Precognitive Perception", "275d0b90-a8d6-4388-b7db-34615287f532", 3},
		{"Psychotic Fury", "1bf982e9-5868-46bf-81e3-f29ada33d169", 1},
		{"Quick Study", "7bff8d4a-1c7d-48b8-b3e3-737dd6f01823", 2},
		{"Quicken", "cf188dd3-1927-481b-b8c0-93b1222dbf53", 1},
		{"Radical Idea", "fd51dce2-8e8a-4686-910e-1bbc2825d190", 1},
		{"Rapier Wit", "cf43518b-bfec-443d-a6c0-f2d848dc5fa8", 1},
		{"Render Inert", "e9ece3c6-81c2-441a-acce-c109aaa9026b", 1},
		{"Reprieve", "f0449cbd-855c-4c20-a1f5-f76a395d8d39", 1},
		{"Reroute", "997f5a5a-9ee1-4b66-9ffc-d1a2e996e615", 1},
		{"Restrain", "5aa66cb0-86b9-4e85-9a17-df78416d682d", 1},
		{"Revitalize", "b1385b03-cb4b-4812-857f-7421f1df39af", 1},
		{"Ritual of Rejuvenation", "7c9d8065-9ab0-4468-a11c-383bd036029f", 1},
		{"Scatter Arc", "424683a5-d239-400d-af2b-9c00d1d32d7f", 1},
		{"Scout's Warning", "f65cba6a-3ef4-4841-b2c1-578b2a2c3300", 1},
		{"Shimmering Mirage", "d1720ddc-d6ad-4d78-8dd7-29539bbb73da", 1},
		{"Sphinx's Insight", "01f675c3-d1c4-45c8-8a2e-75f535db3025", 2},
		{"Spiritualize", "15c4a13e-33ae-4d08-bb1a-535d8b82ca07", 1},
		{"Steady Progress", "d2145ad3-fe7e-459b-b155-1b3ed089e936", 1},
		{"Summitfest Closing Ceremony", "dcbe6911-0071-4305-a9f5-3396ce4f5618", 1},
		{"Think Twice", "fa85c5a2-8e83-4624-a35a-a0bbf17ecbb4", 1},
		{"Thought Scour", "83101ba8-a569-4827-8c53-9ca0dfcd59a7", 1},
		{"Turf Wound", "8dc48180-1482-40c4-8c5f-1724018e9c5b", 1},
		{"Vivify", "7b58e277-a969-4c7f-8143-ee4f6bd1e3ed", 1},
		{"You Are Already Dead", "c1157d79-38ea-4a88-b346-7b12614ff78a", 1},
	} {
		spec, ok := effects.Lookup(c.oracleID)
		if !ok {
			t.Errorf("%s (%s) is not registered", c.name, c.oracleID)
			continue
		}
		if spec.Name != c.name {
			t.Errorf("%s resolves to %q", c.oracleID, spec.Name)
		}
		if spec.Purpose.Draws != c.draws {
			t.Errorf("%s declares %d draws, want %d", c.name, spec.Purpose.Draws, c.draws)
		}
	}
}
