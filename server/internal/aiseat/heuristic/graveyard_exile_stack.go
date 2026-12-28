package heuristic

import (
	"strings"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// graveyard_exile_stack.go holds two fixes to how the bot spends graveyard
// exiles, both from bot276's graveyard-hate audit.
//
// Config.StackExileIsNoReanimation (#9677): stackAimsAtGraveyard
// (graveyard_exile_hold.go, #8219) ends the hold on a one-shot graveyard
// exile when an opposing stack item is aimed at a card in a graveyard the
// row exiles, because that item is presumed to be a reanimation. Some of
// those items are graveyard exiles themselves. At seed 2760006 on turn 6,
// Ghost Vacuum's "{T}: Exile target card from a graveyard." was aimed at
// Garruk's Uprising, the only card in Meren's graveyard. The bot answered by
// sacrificing Nihil Spellbomb at that graveyard, priced at +5.30 (0.3 for
// the card, 2.0 for the pick, 3 for Uprising's mana value), to exile a card
// that was already on its way out. With the switch on, an item counts only
// if it is not itself an exile of the card: neither its row nor its spell
// declares the graveyard answer or exiles that pick (Ghost Vacuum, Withered
// Wretch, Scavenging Ooze, Cling to Dust).
//
// Config.PriceOneCardGraveyardExile (#9678): Relic of Progenitus's
// "{T}: Target player exiles a card from their graveyard." targets a
// player. It gives up nothing, so the hold never sees it, and it was priced
// as any player target is: a flat +2.30 at the table leader. In seed
// 2760002 it was tapped every upkeep, four of six times at an empty
// graveyard while another seat's held cards. With the switch on, the row is
// priced by the target's graveyard. An empty graveyard, the bot's own or a
// teammate's is priced at emptyActivation, below passing. Otherwise it is
// worth the least card the owner can give up: oneCardExileNoncreature when
// the graveyard holds a noncreature card, else oneCardExileCreature.

// The least card a "target player exiles a card from their graveyard"
// takes: the owner gives up a noncreature card while it has one.
const (
	oneCardExileNoncreature = 0.3
	oneCardExileCreature    = 0.6
)

// itemExilesItsPick reports whether stack item it is itself a graveyard
// exile, so it is no reanimation for the bot to answer. That holds when the
// item's row (an activated or triggered ability) or its spell declares the
// graveyard answer, or exiles its first pick. A source that cannot be found
// counts as no exile, as before.
func (st *state) itemExilesItsPick(it *protocol.StackItemView) bool {
	exiles := func(p *protocol.PurposeView) bool {
		if p == nil {
			return false
		}
		if p.Declares("graveyard") {
			return true
		}
		e := entryAt(p, 0)
		return e != nil && e.Exiles
	}
	if it.Kind == "spell" {
		card := st.stack[it.SourceCardID]
		if card == nil {
			return false
		}
		for _, p := range stackItemPurposes(card, it) {
			if exiles(p) {
				return true
			}
		}
		return false
	}
	src := st.bf[it.SourceCardID]
	if src == nil {
		src = st.graveyard[it.SourceCardID]
	}
	if src == nil || it.Label == "" {
		return false
	}
	for i := range src.ActivatedAbilities {
		if row := &src.ActivatedAbilities[i]; row.Label == it.Label && exiles(row.Purpose) {
			return true
		}
	}
	for i := range src.AbilityRows {
		if r := &src.AbilityRows[i]; r.Kind == it.Kind && r.Label == it.Label && exiles(r.Purpose) {
			return true
		}
	}
	return false
}

// oneCardGraveyardExile prices m's activation as described at the top of
// this file. ok is false when the switch is off or the row is not such a
// row.
func (p *Policy) oneCardGraveyardExile(st *state, cp activateParams) (float64, string, bool) {
	if !p.cfg.PriceOneCardGraveyardExile || len(cp.Targets) != 1 || cp.Targets[0].Kind != "player" {
		return 0, "", false
	}
	src := st.bf[cp.SourceCardID]
	if src == nil || src.Controller != st.me {
		return 0, "", false
	}
	row := rowAt(src, cp.AbilityIndex)
	if row == nil || row.Purpose == nil || !row.Purpose.Declares("graveyard") || row.SacrificeSelf || row.ExileSelf ||
		row.Purpose.ExilesTargetGraveyard || !strings.Contains(strings.ToLower(row.Label), "exiles a card from their graveyard") {
		return 0, "", false
	}
	id := cp.Targets[0].ID
	s := st.seatByID(id)
	if id == st.me || st.mate(id) || s == nil {
		return emptyActivation, "activate: it exiles a card of the bot's own side", true
	}
	if len(s.Graveyard.Cards) == 0 {
		return emptyActivation, "activate: the graveyard it picks is empty", true
	}
	for j := range s.Graveyard.Cards {
		if !isCreature(&s.Graveyard.Cards[j]) {
			return oneCardExileNoncreature, "activate: the card its owner gives up", true
		}
	}
	return oneCardExileCreature, "activate: the creature card its owner gives up", true
}
