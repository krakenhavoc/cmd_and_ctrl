package testscr

import (
	"strings"
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/cards/effects"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// discards_hand_test.go — #7634: a spell whose controller always discards
// their whole hand declares it (Purpose.DiscardsHand).

func TestDiscardsHandGuard(t *testing.T) {
	refusal := func(spec effects.Spec) (msg string) {
		defer func() {
			if r := recover(); r != nil {
				msg, _ = r.(string)
			}
		}()
		spec.Name = "Test Card"
		effects.CheckSpecPurposes(spec)
		return ""
	}
	for _, c := range []struct {
		name string
		spec effects.Spec
		want string // "" = accepted
	}{
		{"on the card", effects.Spec{Purpose: game.Purpose{DiscardsHand: true}}, ""},
		{"beside a printed draw", effects.Spec{Purpose: game.Purpose{DiscardsHand: true, Draws: 2}}, ""},
		{"beside a printed discard", effects.Spec{Purpose: game.Purpose{DiscardsHand: true, Discards: 1}}, "DiscardsHand"},
		{"on an activated row", effects.Spec{Activated: []effects.ActivatedAbility{{Label: "a", Purpose: game.Purpose{DiscardsHand: true}}}}, "DiscardsHand"},
	} {
		if got := refusal(c.spec); (c.want == "") != (got == "") || !strings.Contains(got, c.want) {
			t.Errorf("%s: got %q, want a refusal containing %q", c.name, got, c.want)
		}
	}
}

func TestSpellsThatDiscardTheirCastersHandDeclareIt(t *testing.T) {
	for _, oracle := range []string{
		"82c8f5dd-563d-4fd0-bd43-7ee2001d3777", // Apocalypse
		"b2402ac0-8ab8-413c-bac4-9f4ba2163c58", // Behold the Beyond
		"a6079dff-9479-4665-aba5-2cddefb9a2bc", // Blood for the Blood God!
		"925feb7e-7876-430b-b95a-92b236a2e409", // Change of Fortune
		"9e0ed4b0-28b5-44be-ab83-f1e8eb07138d", // Contract from Below
		"7e0d60d7-cb27-4e45-80d4-c29aef5d56b6", // Dangerous Wager
		"c527eb80-ccac-40b8-8377-c31121613128", // Dark Deal
		"13e94530-defb-4c9b-9ec7-bb7789ec2630", // Decaying Time Loop
		"cc519689-031c-48ba-9c79-3f5a435a0848", // Drastic Revelation
		"011af4c1-e8ed-44bf-b7b5-dfdc18524cd0", // Heartwarming Redemption
		"c88eff74-def5-42ea-873c-b3b479f6fe18", // Ill-Gotten Gains
		"0ff41fce-fbd4-4892-81b2-62f9c4bc5724", // Juggle the Performance
		"ba995901-bb32-45ed-8af8-f98784b5a9b0", // One with Nothing
		"b908fad9-25a6-441b-bba8-0d7fc12ee2dc", // Path of the Pyromancer
		"8fb7ad08-9bb2-49f1-8ed0-8cc8abca4fe0", // Peer Past the Veil
		"01766d9b-b2af-4a27-9e65-08c82e7d7637", // Pyretic Charge
		"ece854f8-8c60-4f30-894f-2286d3dd61b9", // Reforge the Soul
		"9853d789-b048-4cba-a64d-db2694ca9173", // Shattered Perception
		"686cce6e-18ec-45b0-8d2e-74fa353a905e", // Tolarian Winds
		"15e4938d-1cd3-4670-9de5-2dc10abe4c19", // Wheel of Fate
		"a8abd966-de7b-46a3-8ac7-8747ab35653a", // Wheel of Fortune
		"7bbc5f3a-f8fb-47e8-837e-ce319bc489de", // Whispering Madness
		"08becc07-28bc-4a2f-a6b0-28a2998d2f50", // Windfall
	} {
		if !game.CardPurposeOf(game.Card{OracleID: oracle}).DiscardsHand {
			t.Errorf("%s does not declare DiscardsHand", oracle)
		}
	}
}
