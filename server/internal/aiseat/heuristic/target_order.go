package heuristic

import (
	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/legal"
	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/protocol"
)

// target_order.go implements aiseat.TargetOrderer: the heuristic
// decides which of a spell's candidate targets survive the
// enumerator's expansion cap (#687, ADR 0033 §1).
//
// The cap (legal.Options.MaxExpansionPerSource, 12) is spent in
// candidate order, so before this a removal spell pointed at a board
// of twenty permanents was offered the first twelve the engine
// happened to walk — and the table leader's best creature could
// simply be absent from the move list. A policy cannot pick a move it
// was never offered, so no amount of scoring one layer up could fix
// it.
//
// It reuses THIS package's scoring rather than adding a second one,
// which is the whole reason the ordering is injected from up here
// instead of living in `legal`:
//
//   - a seat is priced by Weights.Threat, the same function the
//     attack rotation ranks opponents with (threat.go);
//   - a permanent is priced by Weights.boardValue, the same function
//     Evaluate adds up, so #727's attachment roles and every
//     restriction discount apply here too; with
//     Config.LordAnthemTargetOrder (#9787) an opposing lord also adds
//     what its anthems give (anthemLoss, the removal price's own read).
//
// Two things it deliberately does NOT do.
//
// It does not know what the SPELL does, beyond two declared facts: a cast
// that declares removal, at the card or in a mode (#10008), puts the bot's
// own permanents last (#7781), and a
// clause that declares itself Beneficial puts the bot's own side first
// (#7854). For anything else the ordering is by IMPORTANCE — the biggest
// objects on the table survive the cap, whoever controls them — and
// choosing among the survivors stays Decide's job, where the spell is known. That is the
// right split: this function's only power is to stop a target being
// dropped, and dropping the board's biggest permanent is wrong for
// every spell.
//
// It does not price anything else off the battlefield. A spell on the
// stack and a planeswalker's controller score zero, which keeps them in
// the engine's own order. A card in a graveyard did too, until a row
// that targets a card in any graveyard met forty of them and the cap
// bit (#8024): with Config.GraveyardTargetOrder it is ranked by its mana
// value (graveyard_target_order.go), not by permanentValue.

// TargetOrder implements aiseat.TargetOrderer. `in` carries the View
// and the Seat; Moves is empty, because this is called in order to
// build them.
//
// One evaluation of the board per decision, captured by the closure,
// so the enumerator's per-candidate call is a map lookup and some
// arithmetic rather than a re-scan of the battlefield.
func (p *Policy) TargetOrder(in aiseat.Input) legal.TargetOrder {
	p.mu.Lock()
	st := p.newState(in)
	p.mu.Unlock()
	removes := map[uuid.UUID]bool{}
	untaps := map[uuid.UUID]bool{}
	exiles := map[uuid.UUID]bool{}
	return func(c legal.TargetCandidate) float64 {
		id := c.ID.String()
		own := p.cfg.BeneficialOrdersOwnFirst && c.Beneficial
		// bot281: a modal bullet that only gives its player something.
		own = own || p.cfg.HelpfulModesOrderOwnFirst && c.Helps
		if c.Player {
			if own && id == st.me {
				return ownSeatFirstOrder
			}
			if p.cfg.OwnSeatLast && id == st.me {
				return ownSeatOrder
			}
			// bot281 (mode_damage_order.go): a face the damage kills.
			if v, ok := p.modeDamageSeatOrder(st, c); ok {
				return v
			}
			// data119 (team_losses.go): and the teammate's just before
			// it, so Arc Trail's "creature and …" pairs end at the other
			// team (seed 1190101).
			if p.cfg.OwnSeatLast && p.teamLossSeat(st, id) {
				return ownSeatOrder + 1
			}
			return st.w.Threat(st.evals[id])
		}
		if card := st.bf[id]; card != nil {
			// #8611 (untap_lands_order.go): a land-untap row's own
			// tapped lands first.
			if p.cfg.UntapLandsOrderTapped && isLand(card) && st.untapsLandsSource(c.Source, untaps) {
				return st.untapLandOrder(card)
			}
			v := st.w.boardValue(card, st.attach)
			// #9787: a lord by what its anthems give too, so the cap keeps
			// it ahead of the creatures it pumps.
			if p.cfg.LordAnthemTargetOrder {
				v += st.anthemLoss(p.cfg, card)
			}
			// data200 (star_target_order.go): a Star ally of convenience's
			// at its share, so an enemy's reaches the cap first.
			v = st.starAllyTargetOrder(p.cfg, card, v)
			// bot281 (mode_damage_order.go): a creature the damage kills.
			if p.modeDamageKills(st, c, card) {
				return v + modeKillOrder
			}
			if own && card.Controller == st.me {
				return v + ownBeneficialOrder
			}
			if (card.Controller == st.me || p.teamLossCard(st, card)) && p.removalCast(st, c.Source, removes) {
				return v + ownRemovalOrder
			}
			return v
		}
		// #8024 (graveyard_target_order.go): a graveyard card by its
		// mana value, so the cap keeps the biggest.
		if card := st.graveyard[id]; card != nil && p.cfg.GraveyardTargetOrder {
			// bot222 (graveyard_exile_order.go): the bot's own after the
			// opponents' for a source that exiles what it picks.
			if v, ok := p.graveyardExileOrder(st, card, c.Source, exiles); ok {
				return v
			}
			return graveyardTargetOrder(card)
		}
		return 0
	}
}

// ownSeatOrder is the bot's own seat's place in the order with
// Config.OwnSeatLast (#6848): after every opponent, whatever its threat.
// With twelve or more first-clause candidates the capped enumeration
// gives each first pick one later pick, the first in this order, so
// with the bot the table's top threat every Arc Trail "creature and …"
// pair ended at the bot's own face.
const ownSeatOrder = -1e9

// ownBeneficialOrder and ownSeatFirstOrder are the bot's own permanent's
// and its own seat's place in the order of a clause the card declares
// Beneficial, with Config.BeneficialOrdersOwnFirst (#7854): before every
// opponent's, the permanents in their own order among themselves. Each of
// Rootcast Apprenticeship's three-mode selections gets about one offer of
// the cap, built from the first candidate of every clause, so ranked by
// boardValue and OwnSeatLast every counter went on the opponent's biggest
// creature and every Squirrel to an opponent. An opponent's picks stay
// legal and stay in the list where the cap leaves room.
const (
	ownBeneficialOrder = 1e6
	ownSeatFirstOrder  = 1e9
)

// ownRemovalOrder is the bot's own permanent's place in a removal cast's
// order with Config.RemovalOrdersOwnLast (#7781): after every opponent's,
// in their own order among themselves. A four-clause Decimate's capped
// product gives each artifact-creature-enchantment prefix one land, the
// first in this order, so ranked by boardValue alone every offer ended at
// the bot's own Forest. The pick of its own permanent stays offered and
// priced where the cap leaves room (own_removal.go decides it).
const ownRemovalOrder = -1e6

// removalCast reports whether src, the card the enumerator is ordering
// targets for, is a spell the bot casts that declares removal
// (declaresRemoval). Asked once per source, through seen. A permanent's
// row or a prompt's source is not in the hand, command zone, graveyard or
// exile, so it answers false and keeps the order it had.
func (p *Policy) removalCast(st *state, src uuid.UUID, seen map[uuid.UUID]bool) bool {
	if !p.cfg.RemovalOrdersOwnLast || src == uuid.Nil {
		return false
	}
	if r, ok := seen[src]; ok {
		return r
	}
	c := st.castSource(src.String())
	r := declaresRemoval(c) || p.cfg.ModeRemovalOrdersOwnLast && modeDeclaresRemoval(c)
	seen[src] = r
	return r
}

// modeDeclaresRemoval reports whether c is an instant or a sorcery with a
// mode whose own purpose declares that it removes what it picks: "remove"
// in its answers, or a bounce or an exile (#10008). Cryptic Command
// declares nothing at the card, only "removes_by_bounce" on its "Return
// target permanent" mode, so declaresRemoval missed it.
func modeDeclaresRemoval(c *protocol.CardView) bool {
	if c == nil || isPermanentSpell(c) || c.Modes == nil {
		return false
	}
	for i := range c.Modes.Options {
		pv := c.Modes.Options[i].Purpose
		if pv != nil && (purposeRemoves(pv) || pv.RemovesByBounce || pv.RemovesByExile) {
			return true
		}
	}
	return false
}

// FullestTargetSets is aiseat.FullestSetsOfferer (#6716):
// Config.FullestTargetSets.
func (p *Policy) FullestTargetSets() bool { return p.cfg.FullestTargetSets }

var _ aiseat.FullestSetsOfferer = (*Policy)(nil)

// SmallestSetPerCard is aiseat.SmallestSetsOfferer (#8408):
// Config.SmallestSetPerCard.
func (p *Policy) SmallestSetPerCard() bool { return p.cfg.SmallestSetPerCard }

var _ aiseat.SmallestSetsOfferer = (*Policy)(nil)

// EveryOpeningBottom is aiseat.OpeningBottomsOfferer (#8590):
// Config.EveryOpeningBottom.
func (p *Policy) EveryOpeningBottom() bool { return p.cfg.EveryOpeningBottom }

var _ aiseat.OpeningBottomsOfferer = (*Policy)(nil)

// compile-time proof that the heuristic really is a TargetOrderer.
// Without it the runner's type assertion would silently answer false
// after a signature change and the ordering would quietly stop
// happening — which is exactly the failure #687 describes, restored.
var _ aiseat.TargetOrderer = (*Policy)(nil)
