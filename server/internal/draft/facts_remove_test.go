package draft

import (
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// AnswerRemove is declared by everything that answers in the remove
// window (#4734, sweep ruling 1): a kill spell, but also a bounce and a
// shrink. The printed text decides which the draft facts call removal.
func TestDeclaredRemoveIsReadFromThePrintedText(t *testing.T) {
	remove := game.Purpose{Answers: game.AnswerRemove}
	for _, c := range []struct {
		name, text string
		removal    bool
		damage     int
	}{
		{"Murder", "destroy target creature.", true, 0},
		{"Repel", "put target creature on top of its owner's library.", true, 0},
		{"Lost in Space", "target artifact or creature's owner puts it on their choice of the top or bottom of their library.", true, 0},
		{"Swirling Torrent", "choose one or both — / • put target creature on top of its owner's library. / • return target creature to its owner's hand.", true, 0},
		{"Ambuscade", "target creature you control gets +1/+0 until end of turn. it deals damage equal to its power to target creature an opponent controls.", true, 0},
		{"Ashiok's Erasure", "exile target spell. when this enchantment leaves the battlefield, return the exiled card to its owner's hand.", true, 0},
		{"Unsummon", "return target creature to its owner's hand.", false, 0},
		{"Cyclonic Rift", "return target nonland permanent you don't control to its owner's hand. overload {6}{u}", false, 0},
		{"Aether Meltdown", "enchanted creature gets -4/-0.", false, 0},
		{"Last Gasp", "target creature gets -3/-3 until end of turn.", false, 3},
		{"Tragic Slip", "target creature gets -1/-1 until end of turn. morbid — that creature gets -13/-13 until end of turn instead if a creature died this turn.", false, 13},
		{"Electrolyze", "electrolyze deals 2 damage divided as you choose among one or two targets. draw a card.", false, 0},
	} {
		var f Facts
		readPurpose(&f, remove, c.text)
		if f.Removal != c.removal || f.Damage != c.damage {
			t.Errorf("%s: Removal %v Damage %d, want %v and %d", c.name, f.Removal, f.Damage, c.removal, c.damage)
		}
	}
}
