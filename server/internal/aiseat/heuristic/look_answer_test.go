package heuristic_test

import (
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat/heuristic"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// look_answer_test.go covers Config.LookWantsAnswer (#7147): a removal
// spell in a look into hand is worth what it would remove.

// #7623's LookPicksPriceAnswers prices the same creature removal by itself,
// so both go off.
var lookIgnoresAnswer = func(c *heuristic.Config) { c.LookWantsAnswer, c.LookPicksPriceAnswers = false, false }

func TestLookWantsAnswerSwitch(t *testing.T) {
	if heuristic.BaselineConfig().LookWantsAnswer || !heuristic.DefaultConfig().LookWantsAnswer {
		t.Error("want LookWantsAnswer on in DefaultConfig and off in BaselineConfig")
	}
}

// judged-879cd731-1569-s1's shape: Dragonlord Ojutai's look takes the
// removal for the opponent's flier, not a small body.
func TestALookIntoHandTakesTheAnswerToTheThreat(t *testing.T) {
	targets := func(c protocol.CardView, cards ...string) protocol.CardView {
		c.LegalTargets = &protocol.LegalTargetsView{Min: 1, Max: 1, Cards: cards}
		return c
	}
	ape := &protocol.TargetReturnView{CreatureTokens: 1, TokenPower: 3, TokenToughness: 3}
	threat := creature(cardID(70), 1, "Aurelia, the Law Above", 4, 4, withCost("{3}{R}{W}"), withAbilities("flying", "vigilance", "haste"))
	bear := creature(cardID(71), 1, "Grizzly Bears", 2, 2, withCost("{1}{G}"))
	body := creature(cardID(2), 0, "Esper Sentinel", 1, 1, withCost("{U}"))
	pongify := removalSpell(cardID(1), "Pongify", "{U}", "creature", ape)

	pick := func(removal protocol.CardView, lands int, theirs protocol.CardView, hand ...protocol.CardView) string {
		t.Helper()
		ch := libraryChoice("look", "Dragonlord Ojutai — put one of them into your hand", 1, 1, body, removal)
		seats := []protocol.PlayerView{newSeat(0, withLibrary(body, removal), withHand(hand...)), newSeat(1), newSeat(2)}
		in := tutorPick(t, seats, append(islands(lands), theirs), "combat_damage", ch)
		if on, off := chose(t, in, decide(t, heuristic.New(), in)), chose(t, in, decide(t, withConfig(lookIgnoresAnswer), in)); on != off {
			return on + " / " + off
		} else {
			return on
		}
	}
	hits := targets(pongify, threat.InstanceID)

	if got := pick(hits, 7, threat); got != "take Pongify / take Esper Sentinel" {
		t.Errorf("against Aurelia: %q (on / off)", got)
	}
	burn := func(damage int) protocol.CardView {
		c := targets(removalSpell(cardID(1), "Burn", "{U}", "creature", nil), threat.InstanceID)
		c.Purpose.Targets = &[]protocol.TargetPurposeView{{Damage: damage}}
		return c
	}
	if got := pick(burn(4), 7, threat); got != "take Burn / take Esper Sentinel" {
		t.Errorf("4 damage at a 4/4: %q (on / off)", got)
	}

	flicker := targets(removalSpell(cardID(1), "Flicker", "{U}", "creature", nil), threat.InstanceID)
	flicker.Purpose.Targets = &[]protocol.TargetPurposeView{{Flickers: true}}
	held := targets(removalSpell(cardID(10), "Rapid Hybridization", "{U}", "creature", ape), threat.InstanceID)
	sturdy := threat
	sturdy.Abilities = append([]string{"indestructible"}, threat.Abilities...)
	dear := hits
	dear.ManaCost = "{3}{U}"
	for name, got := range map[string]string{
		"no legal target":           pick(targets(pongify), 7, threat),
		"the target's own body":     pick(targets(pongify, bear.InstanceID), 7, bear),
		"an answer already in hand": pick(hits, 7, threat, held),
		"3 damage at a 4/4":         pick(burn(3), 7, threat),
		"a flicker":                 pick(flicker, 7, threat),
		"an indestructible target":  pick(hits, 7, sturdy),
		"a spell not castable yet":  pick(dear, 2, threat),
	} {
		if got != "take Esper Sentinel" {
			t.Errorf("%s: %q, want the body with the switch on and off", name, got)
		}
	}
}
