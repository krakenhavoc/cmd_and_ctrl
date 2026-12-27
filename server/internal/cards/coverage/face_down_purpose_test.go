package coverage

import (
	"regexp"
	"strings"
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/oracletext"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// face_down_purpose_test.go — #7916: every catalog card that prints
// "manifest" or "cloak" either declares the face-down 2/2s it puts down for
// its controller (Purpose.FaceDown), beside the words that say so, or is
// listed here with the reason it does not.

type faceDownDeclaration struct {
	name, text string
	slot       string // card, activated or triggered
	fires      game.TriggerFrequency
	n          int
	fromHand   bool
}

var faceDownDeclared = map[string]faceDownDeclaration{
	"c15c13d2-8db9-4801-a1f0-f087f2551c92": {name: "Scroll of Fate", text: "{T}: Manifest a card from your hand.", slot: "activated", n: 1, fromHand: true},
	"ae0701c1-7a99-46fe-bcb1-ea33ad2a0fc9": {name: "Mastery of the Unseen", text: "{3}{W}: Manifest the top card of your library.", slot: "activated", n: 1},
	"cbf0190a-198b-49cc-8c79-4028da07fa77": {name: "Veiled Ascension", text: "At the beginning of your upkeep, you may cloak the top card of your library.", slot: "triggered", fires: game.FiresYourUpkeep, n: 1},
	"8ec7c7ce-23a5-4ba7-8cfd-4caf8601a9c8": {name: "Whisperwood Elemental", text: "At the beginning of your end step, manifest the top card of your library.", slot: "triggered", fires: game.FiresYourEndStep, n: 1},
	"afc9e1d3-b012-49e9-8d22-89abbee03c22": {name: "Primordial Mist", text: "At the beginning of your end step, you may manifest the top card of your library.", slot: "triggered", fires: game.FiresYourEndStep, n: 1},
	"0f5b79ca-9f80-420b-a6c5-bb2a9a95c7e7": {name: "Soul Summons", text: "Manifest the top card of your library.", slot: "card", n: 1},
	"df5a66d1-61f6-44d9-b464-3ee739e78dce": {name: "Manifest Dread", text: "Manifest dread.", slot: "card", n: 1},
	"831954c6-a16d-47bc-80f8-831003521095": {name: "Unnatural Summons", text: "Manifest dread.", slot: "card", n: 1},
	"4fc69345-4c1f-4113-8e1c-15b8e2e597fc": {name: "Write into Being", text: "Manifest one of those cards", slot: "card", n: 1},
	"c0604afb-eae2-41c8-b390-dbc0f7e025ed": {name: "Ethereal Ambush", text: "Manifest the top two cards of your library.", slot: "card", n: 2},
	"94b15f1d-827b-45e9-a684-5d0c52ea0a09": {name: "Hide in Plain Sight", text: "cloak two of them", slot: "card", n: 2},
	"fb683e18-50b8-4821-9a1a-86c6dea63ac9": {name: "Temur War Shaman", text: "When this creature enters, manifest the top card of your library.", slot: "card", n: 1},
	"1b8870fd-2d8a-42af-8173-b747d8d4c04f": {name: "They Came from the Pipes", text: "When this enchantment enters, manifest dread twice.", slot: "card", n: 2},
	"5c104ac8-738a-4a9d-a68b-5706018d2061": {name: "Threats Around Every Corner", text: "When this enchantment enters, manifest dread.", slot: "card", n: 1},
	"aa1d8bfa-729a-4e10-8069-57a1d4f4392b": {name: "Growing Dread", text: "When this enchantment enters, manifest dread.", slot: "card", n: 1},
	"b0b2ca8c-cb5a-45f8-ae7c-63ad9ebb4afd": {name: "Unsettling Twins", text: "When this creature enters, manifest dread.", slot: "card", n: 1},
	"7c48aa73-4576-4a21-ba0f-d5253128ee7c": {name: "Ethrimik, Imagined Fiend", text: "When Ethrimik enters, manifest dread.", slot: "card", n: 1},
	"6cf8a502-6620-460f-8fab-b4ede28beb11": {name: "Curator Beastie", text: "Whenever this creature enters or attacks, manifest dread.", slot: "card", n: 1},
	"73b8adea-1786-44fc-b190-bf240b07f5b6": {name: "Cryptic Coat", text: "When this Equipment enters, cloak the top card of your library", slot: "card", n: 1},
	"93a04ce0-9b8e-4d69-82bf-d4c89a9856a9": {name: "Killer's Mask", text: "When this Equipment enters, manifest dread", slot: "card", n: 1},
	"50de5faa-d22e-4909-a1ff-3810cfcfcb1a": {name: "Dissection Tools", text: "When this Equipment enters, manifest dread", slot: "card", n: 1},
	"513dbf8a-a250-4fd9-a5ae-2fb9c4810ecc": {name: "Conductive Machete", text: "When this Equipment enters, manifest dread", slot: "card", n: 1},
	"8a265910-2e10-4e97-88ab-c0cb1a712eb8": {name: "Cursed Windbreaker", text: "When this Equipment enters, manifest dread", slot: "card", n: 1},
	"2b9384a0-db2d-49e2-b121-6b81a0d77722": {name: "Cloudform", text: "When this enchantment enters, it becomes an Aura with enchant creature. Manifest the top card of your library", slot: "card", n: 1},
	"f2df375c-3741-409f-91d1-21bf632b2e1d": {name: "Lightform", text: "When this enchantment enters, it becomes an Aura with enchant creature. Manifest the top card of your library", slot: "card", n: 1},
	"2a108899-76b4-4f85-8a59-91838fc26f4a": {name: "Rageform", text: "When this enchantment enters, it becomes an Aura with enchant creature. Manifest the top card of your library", slot: "card", n: 1},
}

// faceDownLeftOut is the rest, by reason.
var faceDownLeftOut = map[string]string{
	// It is not a face-down permanent of this card's: the words are part of a name.
	"4527c622-cebe-41eb-9178-4895cccffe99": "Burning Cloak",
	"64132f93-66ac-4794-8c07-a88f9ed0e22b": "Cloak and Dagger, Entwined",
	"0631a529-4af6-47a4-b913-efbe6b2aadfd": "The Dogronmaster",
	"4d23b22b-31a5-4eec-b894-2dd5a7138c5a": "The Kami War // O-Kagachi Made Manifest",
	// It pays off a manifest and makes none.
	"8cbe71d3-b77b-49a7-9c51-ed308011b8b0": "Paranormal Analyst",
	// The face-down card is another player's.
	"39f4bf0e-47d5-4ae8-a504-71acda849850": "Kozilek, the Broken Reality",
	"70dc830e-d05b-4fc7-88dd-879e140b3fbf": "Reality Shift",
	"90aa9113-5148-486b-a1c6-b4230e6d3e41": "Unwanted Remake",
	"71faaee5-70ff-449c-85c8-560eb189a0a7": "Unexplained Absence",
	"c650d0ae-d63e-4647-89cb-360d853e9985": "You're Toast!",
	"bde67dfb-706b-4942-a365-984ea6e97a2b": "Unidentified Hovership",
	"628ae0e4-5d54-48a1-a24c-b9c1d862df9d": "Fear of Impostors",
	"2ff470ee-4532-4ded-a684-a2c0d1253fb3": "Sash and Waistcoat, Unmen",
	// It is cards of another player's library, on a hit or an opponent's upkeep.
	"f60cd1d8-eeb6-41a3-af32-3e2a54937ca2": "Thieving Amalgam",
	"6d9ab641-ba99-4b27-a84e-8c2ae57a2fc1": "Orochi Soul-Reaver",
	"87957d09-7e22-40fe-8770-ff66d1934a38": "Etrata, Deadly Fugitive",
	// Declared another way: Manifests on its you_cast row, tokens on its landfall row.
	"d6158860-ada8-4e39-8156-23dee2f68f79": "Ugin's Mastery",
	"75bf0f27-9df1-4ab4-97a8-94bb3223bdf9": "Zimone, Mystery Unraveler",
	// The body gets counters or a grant the 2/2 would leave out, or its count is X.
	"ddbe6d9b-ea69-449c-a765-b3c16ff60c08": "Formless Nurturing",
	"4e75fc29-68e3-41a9-9f59-adb4460663b2": "Fierce Invocation",
	"d96ac790-428b-4a64-8dbd-6baa73eb6210": "Wildcall",
	"663d9559-6619-46fe-8ff4-655f1d5e0e4c": "Valgavoth's Onslaught",
	"068e44dc-578b-4d58-b354-4077bd222e1c": "Harrowing Swarm",
	// A Room's door unlocks it, and the card's own purpose is not one door's.
	"2b46394e-d337-4b1a-88e6-7fdac2ee4ac4": "Underwater Tunnel // Slimy Aquarium",
	"34d0d070-fcaf-410e-a002-012cbe104fb7": "Moldering Gym // Weight Room",
	"4d01b62b-b924-4da5-8ff5-b2f29d7f19b2": "Ticket Booth // Tunnel of Hate",
	"8869df0c-fe84-4964-8d38-a8ecefa9c252": "Experimental Lab // Staff Room",
	// No reader prices a row that fires this often (a death, an attack, an opponent's upkeep, a filtered cast).
	"0274f286-46a1-4028-878a-88c2146a895c": "Sultai Emissary",
	"114725ef-ac81-4d13-9153-0a303c3ce9c4": "Innocuous Rat",
	"e7aeabd9-a72c-47ee-b275-b025d7142766": "Bashful Beastie",
	"09c275bd-8323-485e-81f6-aff1f99d0d03": "Hauntwoods Shrieker",
	"b1a0e129-27f0-4a09-b00d-497e18777306": "Abhorrent Oculus",
	"214cfbc8-369e-4035-9b65-80d0e0024889": "Cryptic Pursuit",
	// It takes a card from hand, and its pick is not tagged as a manifest.
	"e8aa0d7d-e5f6-4d66-bdc1-315483e1b256": "Vannifar, Evolved Enigma",
	// Conditional, or one half of an effect whose other half is undeclared.
	"cf2c507a-41b4-457b-bbe8-edcdfcc681ac": "Glitch Interpreter",
	"7a335332-87ff-42dc-a547-c84295dd8138": "Unnerving Grasp",
	"8e121178-e9e3-43a5-a174-ecbe47d759f9": "Under the Skin",
	"bac0fcee-9c1a-46b7-86c8-ffbfcc1e96de": "Become Anonymous",
	"be0a3925-8e0d-4ef6-85cb-c9f5eef6b4bb": "Turn Inside Out",
	"39b359c1-48b8-43a7-b972-54764eadd2c7": "Jeskai Infiltrator",
	"3bf20e68-0e19-4242-bfba-a8a1bb244685": "Ghastly Conscription",
	"3ee92331-5c48-4941-997b-11229298fca7": "The Good Time Sleuth",
	"d5b01af8-c1b4-41b9-83f6-6d51258dc96d": "Pursued by Something",
	"7b62c53a-46a2-4c57-9eab-0c6706795b4e": "Defiant Survivor",
	"75c81ce4-ca1d-464a-bb39-e568f8ebf71f": "Arashin War Beast",
	"89b88a6c-92be-43eb-9de4-f79cc75c6d90": "Guardian of the Forgotten",
	"7010bfbb-8aea-473b-a9a5-27488de13cc5": "Disturbing Mirth",
	"2a6b32cd-a0f5-4e3e-9069-b525d485f84f": "Soul-Strike Technique",
	"50676eba-a55a-4749-bb07-74a30e015781": "Omarthis, Ghostfire Initiate",
	"266561cc-d014-48cc-ba5d-fa72f3a91736": "Stay Hidden, Stay Silent",
	"4f7e4aff-ef68-44fe-a0dc-b9ab0ecd7146": "Expose the Culprit",
	"8d75c41f-8318-4944-ac20-b12904c7883f": "The Battle of Dragon Brothers // Fate Reforged",
	"a06a5a46-612e-4cd2-8a21-3857ace4b1f9": "Hamza, Might of the Yathan",
	"f1405552-b39c-4460-9563-b9f14ee483e0": "Sleuth Instructor",
	"e7627740-ec16-4863-b004-3d3db1cd8720": "Roalesk, Prime Specimen",
	"b3e101ee-ad39-4776-9721-0afdce2c5d5d": "Lurker in the Deep",
	"49c0aac5-d650-4ada-a194-3bf77f104bc1": "Ransom Note",
	// It could be declared, and is left for another change.
	"3bcb5ad4-818e-4f10-aaff-188d713b160b": "Qarsi High Priest",
	"55b0518e-9c87-4f0e-81c2-9c984f760be1": "Twist Reality",
	"a11d8372-87fb-40a2-b638-314c6a5af03b": "Break Down the Door",
	"6fb3d9a8-40f7-439b-82ae-c74e146979ae": "Verdant Dread",
}

// faceDownPurposes is each FaceDown declaration on spec, by where it is.
func faceDownPurposes(spec effects.Spec) []faceDownDeclaration {
	var out []faceDownDeclaration
	add := func(slot string, p game.Purpose) {
		if p.FaceDown != 0 {
			out = append(out, faceDownDeclaration{slot: slot, fires: p.Fires, n: p.FaceDown, fromHand: p.FaceDownFromHand})
		}
	}
	add("card", spec.Purpose)
	if spec.Modes != nil {
		for _, o := range spec.Modes.Options {
			add("mode", o.Purpose)
		}
	}
	for _, a := range spec.Activated {
		add("activated", a.Purpose)
	}
	for _, tr := range spec.Triggered {
		add("triggered", tr.Purpose)
	}
	return out
}

func TestFaceDownBodiesMatchTheOracleText(t *testing.T) {
	fx := loadOracleFixture(t)
	prints := regexp.MustCompile(`(?i)\b(manifests?|cloaks?)\b`)
	seen := map[string]bool{}
	for _, spec := range effects.All() {
		id := strings.Split(spec.OracleID, "#")[0]
		var text string
		card, printed := fx[id]
		for _, f := range card.AllFaces() {
			text += oracletext.StripReminder(f.Text) + "\n"
		}
		got := faceDownPurposes(spec)
		want, declared := faceDownDeclared[id]
		_, left := faceDownLeftOut[id]
		if !declared {
			if len(got) != 0 {
				t.Errorf("%s (%s) declares %+v and is not in faceDownDeclared", spec.Name, id, got)
			}
			if printed && prints.MatchString(text) && !left {
				t.Errorf("%s (%s) prints a manifest or a cloak: declare Purpose.FaceDown, or list it with the reason", spec.Name, id)
			}
			seen[id] = seen[id] || left && prints.MatchString(text)
			continue
		}
		seen[id] = true
		if left {
			t.Errorf("%s is both declared and left out", spec.Name)
		}
		if !strings.Contains(text, want.text) {
			t.Errorf("%s prints %q, want it to hold %q", spec.Name, text, want.text)
		}
		if want.fromHand != strings.Contains(want.text, "from your hand") {
			t.Errorf("%s: fromHand is %v for %q", spec.Name, want.fromHand, want.text)
		}
		row := faceDownDeclaration{slot: want.slot, fires: want.fires, n: want.n, fromHand: want.fromHand}
		if len(got) != 1 || got[0] != row {
			t.Errorf("%s declares %+v, want %+v", spec.Name, got, row)
		}
	}
	for id, d := range faceDownDeclared {
		if !seen[id] {
			t.Errorf("%s (%s) is not in the catalog", d.name, id)
		}
	}
	for id, name := range faceDownLeftOut {
		if !seen[id] {
			t.Errorf("%s (%s) is left out and prints no manifest or cloak: the entry is stale", name, id)
		}
	}
}
