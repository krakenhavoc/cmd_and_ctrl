package heuristic

import (
	"math"
	"strings"
	"testing"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// yumaBoard is #8698's window: Yuma, Proud Protector 6/6 beside a Desert and
// a Forest, "sent" already attacking them, and a lone 1/7 that blocks Yuma
// for free.
func yumaBoard() (yuma protocol.CardView, cards []protocol.CardView) {
	yuma = protocol.CardView{InstanceID: "yuma", Name: "Yuma, Proud Protector", Owner: "me", Controller: "me", TypeLine: "Legendary Creature — Human Ranger", Power: 6, Toughness: 6,
		AbilityRows: []protocol.AbilityRowView{
			{Kind: "triggered", Purpose: &protocol.PurposeView{Fires: "self_attacks", SacrificePayoff: &protocol.SacrificePayoffView{Draws: 1, Of: "land"}}},
			{Kind: "triggered", Purpose: &protocol.PurposeView{Fires: "your_card_binned", FiresSubtype: "Desert", Tokens: 1, CreatureTokens: 1, CreatureTokenPower: 4, CreatureTokenToughness: 2, CreatureTokenKeywords: "reach"}},
		}}
	return yuma, []protocol.CardView{yuma,
		{InstanceID: "sent", Owner: "me", Controller: "me", TypeLine: "Creature — Plant", Power: 4, Toughness: 4, Tapped: true, AttackingTarget: "them"},
		{InstanceID: "desert", Name: "Shefet Dunes", Owner: "me", Controller: "me", TypeLine: "Land — Desert", Tapped: true},
		{InstanceID: "forest", Name: "Forest", Owner: "me", Controller: "me", TypeLine: "Basic Land — Forest", Tapped: true},
		{InstanceID: "wall", Owner: "them", Controller: "them", TypeLine: "Creature — Wall", Power: 1, Toughness: 7},
	}
}

// The attack is worth the card and the Plant the best land makes: the
// Desert. Without one, or with the switch off, less or nothing.
func TestAttackCountsTheSacrificeItOffers(t *testing.T) {
	value := func(on bool, edit func(cards []protocol.CardView)) float64 {
		yuma, cards := yumaBoard()
		if edit != nil {
			edit(cards)
		}
		st, _ := ownPumpState(30, &yuma, cards...)
		cfg := DefaultConfig()
		cfg.PriceAttackSacrifices = on
		return NewWithConfig(cfg).attackTriggerValue(st, st.bf["yuma"], "them")
	}
	desert := value(true, nil)
	none := value(true, func(c []protocol.CardView) { c[2].TypeLine = "Land" })
	borrowed := value(true, func(c []protocol.CardView) { c[2].Owner = "them" })
	token := value(true, func(c []protocol.CardView) { c[2].IsToken = true })
	if off := value(false, nil); off != 0 {
		t.Errorf("switch off: %+.2f, want 0", off)
	}
	if desert <= none+1 {
		t.Errorf("with a Desert %+.2f, without %+.2f: the Plant is not counted", desert, none)
	}
	if borrowed >= desert-1 || token >= desert-1 {
		t.Errorf("a Desert another player owns %+.2f, a token %+.2f, the bot's own %+.2f: only a card of the bot's makes the Plant", borrowed, token, desert)
	}
	if unsaid := value(true, func(c []protocol.CardView) {
		c[0].AbilityRows[0].Purpose = &protocol.PurposeView{Fires: "self_attacks", SacrificePayoff: &protocol.SacrificePayoffView{Draws: 1}}
	}); unsaid != 0 {
		t.Errorf("a row that does not say what it takes: %+.2f, want 0", unsaid)
	}
}

// The prompt takes the land the attack was priced on.
func TestTheSacrificePromptTakesTheDesert(t *testing.T) {
	yuma, cards := yumaBoard()
	st, _ := ownPumpState(30, &yuma, cards...)
	ch := &protocol.PendingChoiceView{Source: "yuma", ChooseMax: 1}
	for _, on := range []bool{true, false} {
		cfg := DefaultConfig()
		cfg.PriceAttackSacrifices = on
		p := NewWithConfig(cfg)
		desert, _ := p.sacrificePayoffValue(st, ch, []string{"desert"})
		forest, _ := p.sacrificePayoffValue(st, ch, []string{"forest"})
		if on != (desert > forest+1) {
			t.Errorf("switch %v: Desert %+.2f, Forest %+.2f", on, desert, forest)
		}
		if atk := p.attackTriggerValue(st, st.bf["yuma"], "them"); on && math.Abs(atk-desert) > 1e-9 {
			t.Errorf("the attack counts %+.2f, the prompt's best answer is %+.2f", atk, desert)
		}
	}
}

// Yuma joins a declared race that left it home, unless its trigger does not
// pay for the attack or the bot has no life to spare.
func TestTriggeringAttackerJoinsADeclaredRace(t *testing.T) {
	for _, c := range []struct {
		name string
		on   bool
		life int
		edit func(cards []protocol.CardView)
		want bool
	}{
		{"joins", true, 30, nil, true},
		{"switch off", false, 30, nil, false},
		{"no life to spare", true, 8, nil, false},
		{"no trigger", true, 30, func(c []protocol.CardView) { c[0].AbilityRows = nil }, false},
		{"the block costs more", true, 30, func(c []protocol.CardView) { c[4].Power, c[4].Toughness = 9, 9 }, false},
	} {
		yuma, cards := yumaBoard()
		if c.edit != nil {
			c.edit(cards)
		}
		st, moves := ownPumpState(c.life, &yuma, cards...)
		cfg := DefaultConfig()
		cfg.RaceSendsTriggerExtras = c.on
		cfg.AttackKeepsBlockers = false
		plan := &racePlan{target: "them", swing: []*protocol.CardView{st.bf["sent"]}, crack: 7}
		d, ok := NewWithConfig(cfg).raceTriggerExtra(st, moves, plan)
		if ok != c.want {
			t.Errorf("%s: sent %v (%s), want %v", c.name, ok, d.Reason, c.want)
		}
		if ok && !strings.Contains(d.Reason, "Yuma") {
			t.Errorf("%s: reason %q does not name the attacker", c.name, d.Reason)
		}
	}
}

// A row the source's own attack fires is no answer to what declining a tax
// gives away (Svyelun's ward {1} on another Merfolk), and leaves no blocker
// when its source is removed.
func TestAnAttackRowIsNoTaxAndNoBlockerLeft(t *testing.T) {
	c := &protocol.CardView{TypeLine: "Creature", AbilityRows: []protocol.AbilityRowView{{Kind: "triggered",
		Purpose: &protocol.PurposeView{Draws: 1, Tokens: 1, CreatureTokens: 1}}}}
	if _, ok := declineGift(c); !ok || !leavesABlocker(c) {
		t.Error("an undeclared firing no longer counts")
	}
	c.AbilityRows[0].Purpose.Fires = "self_attacks"
	if g, ok := declineGift(c); ok || leavesABlocker(c) {
		t.Errorf("a self_attacks row still counts: gift %+v, blocker %v", g, leavesABlocker(c))
	}
}
