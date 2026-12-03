package game

import "github.com/google/uuid"

// double_team.go — Double team (S82 GAP7 seam S7-15, #6479; ADR 0099
// amendment 2026-11-24), an Alchemy keyword the Comprehensive Rules do
// not define. The cards' reminder text is the rule:
//
//	Double team (When this creature attacks, if it's not a token,
//	conjure a duplicate of it into your hand. Then both cards
//	perpetually lose double team.)
//
// WHY A TOKEN. Like melee (melee.go) and flanking, double team is a
// TRIGGERED keyword the engine derives from the object's layered
// ability list (keywordTriggersFor), so a printed double team (stamped
// by the deck importer from Scryfall's keywords array), one an effect
// grants until end of turn (Liara of the Flaming Fist) and one gained
// perpetually (Sworn to the Legion, Card.PerpetualKeywords) all trigger
// through one walk, and a creature that has lost it does not.
//
// THE TRIGGER. "When this creature attacks" watches EventAttack for the
// source itself, emitted only for a declared attacker (CR 508.3a). "If
// it's not a token" is an intervening if (CR 603.4): checked as the
// attack triggers it, so a token never puts the ability on the stack,
// and again as it resolves.
//
// THE DUPLICATE. S7-13's ConjureDuplicateForEffect: a new card in the
// trigger controller's hand with the creature's printed characteristics
// and its perpetual changes (so it has double team too, if the creature
// had it printed or perpetually), and none of its game state. The
// creature is the card by instance ID wherever it now is: a perpetual
// change follows the card, so one that left the battlefield with the
// trigger on the stack is still duplicated and still loses double team.
//
// THE LOSS. "Then both cards perpetually lose double team" is one
// perpetual RemoveKeywordsMod on the creature's card and on the
// duplicate, sharing one timestamp (perpetual.go). On the battlefield
// it is a layer-6 removal at that timestamp (CR 613.1f, 613.7), so it
// takes a printed double team, a perpetually gained one and an
// until-end-of-turn grant made before it; a perpetual gain made after it
// (GainKeywordPerpetuallyForEffect) is a timestamped grant of its own
// and survives.
//
// MULTIPLE INSTANCES. Double team has no rule of its own on the point,
// so CR 113.2c's general one applies: each instance functions
// independently. It is CUMULATIVE (KeywordIsCumulative): a granted
// double team beside a printed one is two triggers, each conjuring a
// duplicate of the card as it then is.
//
// Nothing here is reachable from Game: the trigger is a package-level
// value keywordTriggersFor hands out, as melee's is, the body is a
// registered key, and the loss is Card.Perpetual data. The snapshot and
// the wire are unchanged but for the mod kind a Card.Perpetual record
// may now carry.

// KeywordDoubleTeam is double team's canonical token.
const KeywordDoubleTeam = "double team"

// doubleTeamLabel is the stack label every double team trigger carries.
const doubleTeamLabel = "Double team — conjure a duplicate into your hand, then both perpetually lose double team"

// doubleTeamKey is the body every double team trigger names (ADR 0041
// P9): an on-disk identity, never renamed or reused. Params.Object is
// the attacking creature.
const doubleTeamKey = "double-team/conjure"

var doubleTeamBody = BodyRef{key: doubleTeamKey}

func init() {
	DelayedBody(doubleTeamKey, func(g *Game, item *StackItem, p EffectParams) error {
		return g.resolveDoubleTeamLocked(item, p.Object.ID)
	})
}

// doubleTeamTrigger is the one TriggeredAbility a single instance of
// double team is. A package-level value, never mutated.
var doubleTeamTrigger = TriggeredAbility{
	Keyword: KeywordDoubleTeam,
	Watches: []EventKind{EventAttack},
	AppliesTo: func(ev Event, source *Card, _ Characteristic, _ *Game) bool {
		return ev.CardID != uuid.Nil && ev.CardID == source.InstanceID && !IsTokenPtr(source)
	},
	Build: func(_ Event, source *Card, _ Characteristic, _ *Game) *StackItem {
		self := ObjectRef{ID: source.InstanceID, Epoch: source.ObjectEpoch}
		return NewKeyedTriggeredItem(source, doubleTeamLabel, doubleTeamBody, EffectParams{Object: self})
	},
}

// resolveDoubleTeamLocked conjures a duplicate of the creature's card
// into the controller's hand, then has both cards perpetually lose
// double team. A card that is gone from every zone, or is a token by
// now (CR 603.4's second check), does nothing.
//
// Caller must hold g.mu in write mode (resolution frame).
func (g *Game) resolveDoubleTeamLocked(item *StackItem, id uuid.UUID) error {
	if item == nil || id == uuid.Nil {
		return nil
	}
	c := g.findCardByIDLocked(id)
	if c == nil || IsTokenPtr(c) {
		return nil
	}
	name := c.Name
	dups, err := g.ConjureDuplicateForEffect(ConjureSpec{
		Player: item.Controller,
		Source: item.SourceCardID,
		Zone:   ZoneHand,
	}, id)
	if err != nil {
		return err
	}
	both := append([]uuid.UUID{id}, dups...)
	for _, cid := range both {
		if err := g.loseKeywordPerpetuallyLocked(cid, name, KeywordDoubleTeam); err != nil {
			return err
		}
	}
	return nil
}

// LoseKeywordPerpetuallyForEffect is "<card> perpetually loses
// <keyword>": a perpetual layer-6 removal of that keyword, at a fresh
// timestamp (perpetual.go). The card may be in any zone; one that is
// gone changes nothing.
//
// Caller must hold g.mu in write mode.
func (g *Game) LoseKeywordPerpetuallyForEffect(cardID uuid.UUID, sourceName, keyword string) error {
	return g.loseKeywordPerpetuallyLocked(cardID, sourceName, keyword)
}

func (g *Game) loseKeywordPerpetuallyLocked(cardID uuid.UUID, sourceName, keyword string) error {
	kw, ok := CanonicalKeyword(keyword)
	if !ok {
		return ErrInvalidParam
	}
	return g.PerpetuallyModifyForEffect(cardID, sourceName, RemoveKeywordsMod(kw))
}

// perpetuallyLostKeyword reports whether the card perpetually lost the
// keyword at some point (a perpetual RemoveKeywordsMod naming it).
func (c *Card) perpetuallyLostKeyword(kw string) bool {
	for _, p := range c.Perpetual {
		if p.Mod.Kind != ModRemoveKeywords {
			continue
		}
		for _, k := range p.Mod.Keywords {
			if k == kw {
				return true
			}
		}
	}
	return false
}

// DoubleTeamCount reports how many instances of double team the card
// has — a read for tests and the view, through the walk the harvester
// uses.
func DoubleTeamCount(c *Card) int {
	return countAbilityTokens(c, KeywordDoubleTeam)
}
