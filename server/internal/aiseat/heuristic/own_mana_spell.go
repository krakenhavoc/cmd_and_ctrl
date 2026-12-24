package heuristic

import "github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"

// own_mana_spell.go is Config.CastWaitsForOwnManaSpell (#8035): a cast
// waits while the bot's own mana rock or dork is on the stack.
//
// #6696's CastWaitsForOwnStack holds a cast while the stack holds only the
// bot's own items and one of its abilities adds mana or draws, and #7015
// added a land search. A permanent spell that will tap for mana changes the
// turn's mana the same way, and it was not read: in judged-257c4622-761-s3
// (judged68) the bot cast Thran Dynamo, then Abrade in response with the
// Swamp and Commander's Sphere, and the 5 mana The Lord of Pain needed once
// the Dynamo resolved was gone. A spell's card is on the stack with its
// mana abilities (CardView.ManaAbilities); a land is never a spell.

// manaPermanentSpell reports whether stack item it is a spell whose card,
// once it resolves, is a permanent with a mana ability.
func (st *state) manaPermanentSpell(it *protocol.StackItemView) bool {
	if st.view == nil || it.SourceCardID == "" {
		return false
	}
	for i := range st.view.Stack.Cards {
		c := &st.view.Stack.Cards[i]
		if c.InstanceID != it.SourceCardID {
			continue
		}
		return len(c.ManaAbilities) > 0 && !isLand(c) && isPermanentSpell(c)
	}
	return false
}
