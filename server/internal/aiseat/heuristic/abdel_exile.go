package heuristic

import (
	"strings"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// abdel_exile.go is Config.PriceExileForSoldiers (#8402): Abdel Adrian,
// Gorion's Ward's enters pick, "exile any number of other nonland
// permanents you control until Abdel Adrian leaves the battlefield.
// Create a 1/1 white Soldier creature token for each permanent exiled
// this way."
//
// The pick declared nothing, so every answer was the flat "choose cards"
// 0.5 and the enumerator's first, "choose nothing", stood in all 4 of
// bot152's prompts (seeds 1521000 T5, 1521003 T7, 1521004 T7, 1521005
// T6), with the bot's own Inspiring Leader and Oblivion Ring offered at
// the same price as its creatures. Now each pick is priced as a trade:
//
//   - a creature is worth the Soldier it becomes, less what it is worth on
//     the battlefield (permanentValue). A card comes back when Abdel
//     leaves, so abdelReturnShare of it is credited back; a token exiled
//     ceases to exist (CR 111.7), so it is not.
//   - a noncreature permanent is never exiled. A Background's grant
//     leaves with it, an Oblivion Ring's exile ends and hands back what it
//     answered (CR 610.3), and an artifact or enchantment does what a 1/1
//     doesn't. abdelNeverExile prices it below every other answer.
//
// So "nothing" still stands on a board whose creatures each beat a 1/1,
// and a body a Soldier beats (a 0/1 Plant, a spent 1/1) is exiled.

const (
	// abdelExileQuestion is the start of Abdel Adrian's prompt question.
	abdelExileQuestion = "Abdel Adrian — exile any number of other nonland permanents"
	// abdelReturnShare is the share of an exiled card's worth credited
	// for its coming back when Abdel leaves the battlefield.
	abdelReturnShare = 0.15
	// abdelNeverExile is the cost of exiling a noncreature permanent.
	abdelNeverExile = 100.0
)

// abdelSoldier is the 1/1 white Soldier token each exile makes.
var abdelSoldier = protocol.CardView{
	Name:          "Soldier",
	TypeLine:      "Token Creature — Soldier",
	Colors:        []string{"W"},
	Power:         1,
	Toughness:     1,
	IsToken:       true,
	SummoningSick: true,
}

// exileForSoldiersValue prices an answer to Abdel Adrian's pick: the
// Soldiers it makes against what it exiles. ok is false for any other
// prompt, or with Config.PriceExileForSoldiers off.
func (p *Policy) exileForSoldiersValue(st *state, ch *protocol.PendingChoiceView, named []string) (float64, bool) {
	if !p.cfg.PriceExileForSoldiers || ch == nil || !strings.HasPrefix(ch.Reason, abdelExileQuestion) {
		return 0, false
	}
	soldier := abdelSoldier
	soldier.Controller, soldier.Owner = st.me, st.me
	gain := st.permanentValue(&soldier)
	v := 0.0
	for _, id := range named {
		c := st.bf[id]
		if c == nil {
			continue
		}
		if !isCreature(c) {
			v -= abdelNeverExile
			continue
		}
		loss := st.permanentValue(c)
		if !c.IsToken {
			loss *= 1 - abdelReturnShare
		}
		v += gain - loss
	}
	return v, true
}
