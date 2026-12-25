package protocol

import "testing"

// trig50 (#8125): a token copy of a creature, and populate, are creature
// makers. Labels are the engine's, ability texts the printed lines.

var (
	trig50Kamahl = [2]string{"Kamahl, Heart of Krosa — creatures you control get +3/+3 and gain trample until end of turn",
		"At the beginning of combat on your turn, creatures you control get +3/+3 and gain trample until end of turn."}
	trig50Ouroboroid = [2]string{"Ouroboroid — put counters on each creature you control equal to its power",
		"At the beginning of combat on your turn, put X +1/+1 counters on each creature you control, where X is this creature's power."}
	trig50Helm = [2]string{"Helm of the Host — create a token that's a copy of equipped creature, except it isn't legendary and has haste",
		"At the beginning of combat on your turn, create a token that's a copy of equipped creature, except the token isn't legendary. That token gains haste."}
	trig50Rionya = [2]string{"Rionya, Fire Dancer — create X tokens that are copies of another target creature you control; they gain haste; exile them at the next end step",
		"At the beginning of combat on your turn, create X tokens that are copies of another target creature you control, where X is one plus the number of instant and sorcery spells you've cast this turn. They gain haste. Exile them at the beginning of the next end step."}
	trig50Phalanx = [2]string{"Mirage Phalanx — create a token that's a copy of this creature, except it has haste and loses soulbond; exile it at end of combat",
		"At the beginning of combat on your turn, create a token that's a copy of this creature, except it has haste and loses soulbond. Exile it at end of combat."}
	trig50Dovehawk = [2]string{"Nesting Dovehawk — populate",
		"At the beginning of combat on your turn, populate."}
	trig50Flamerush = [2]string{"Flamerush Rider — create a tapped and attacking token copy of another target attacking creature; exile it at end of combat",
		"Whenever this creature attacks, create a token that's tapped and attacking that's a copy of another target attacking creature. Exile the token at end of combat."}
	trig50Loyalist = [2]string{"Legion Loyalist — battalion: creatures you control gain first strike and trample and can't be blocked by creature tokens this turn",
		"Battalion — Whenever this creature and at least two other creatures attack, creatures you control gain first strike and trample until end of turn and can't be blocked by creature tokens this turn."}
	trig50Mishra = [2]string{"Mishra, Eminent One — create a Mishra's Warform token copy of target noncreature artifact you control",
		"At the beginning of combat on your turn, create a token that's a copy of target noncreature artifact you control, except its name is Mishra's Warform and it's a 4/4 Construct artifact creature in addition to its other types. It has haste. Sacrifice it at the beginning of the next end step."}
	trig50Artificer = [2]string{"Artificer Class — create a token that's a copy of target artifact you control",
		"At the beginning of your end step, create a token that's a copy of target artifact you control."}
)

// A token copy of a creature is a creature (CR 707.2), and populate makes
// one (CR 701.36a), so each goes before a team pump or counters on each
// creature you control, as a token maker with a size does. Seed 5061010
// (turns 11 to 13) had Helm of the Host beside Kamahl, in harvest order.
func TestSuggestTriggerOrderCreatureTokenCopiesBeforeTheTeamEffect(t *testing.T) {
	const rule = "tokens before what counts them"
	for _, maker := range [][2]string{trig50Helm, trig50Rionya, trig50Phalanx, trig50Dovehawk} {
		wantFirst(t, 40, maker, trig50Kamahl, rule)
		wantFirst(t, 40, maker, trig50Ouroboroid, rule)
	}
	// Flamerush Rider's copy enters attacking, so Legion Loyalist's
	// battalion gives it first strike and trample too.
	wantFirst(t, 40, trig50Flamerush, trig50Loyalist, rule)
	// A copy of a noncreature artifact is no creature unless the label
	// says so (Mishra's Warform is a 4/4, and was read before).
	if tr := traitsOf(trig50Artificer); tr.MakesCreatures {
		t.Errorf("Artificer Class's copy of an artifact was read as a creature maker")
	}
	if tr := traitsOf(trig50Mishra); !tr.MakesCreatures {
		t.Errorf("Mishra's 4/4 Warform is a creature maker")
	}
}
