package game

// ingest.go — CR 702.115, ingest as a KEYWORD TRIGGER the engine derives
// from an object's ability list rather than from its catalog entry (S82
// seam S10-14, #6479). Flanking (flanking.go, #5784) is the model.
//
//	702.115a Ingest is a triggered ability. "Ingest" means "Whenever
//	         this creature deals combat damage to a player, that player
//	         exiles the top card of their library."
//	702.115b If a creature has multiple instances of ingest, each
//	         triggers separately.
//
// WHY A TOKEN. Ingest was a catalog row on each printed card
// (effects.OldB305Ingest). A row reaches only the card that declares it:
// not a creature an effect gives ingest to (Oddric, Lunar Marquis), not
// one that loses it, and not an uncatalogued card the deck importer
// stamped with Scryfall's "Ingest". A token in Characteristic.Abilities
// reaches all of them through one walk, keywordTriggersFor, and a
// creature that loses the keyword, or all its abilities (CR 613.1f),
// loses the trigger with it.
//
// THE OLD ROWS. The ingest cards catalogued before this seam keep their
// row (effects.OldB305Ingest), but it no longer triggers: it is kept so a
// restore point written before it, with a row's trigger waiting on the
// stack, still resolves through the catalog (ADR 0041 P9) and the #522
// parity count does not see a row go missing. Every new ingest trigger is
// this file's, so no instance triggers twice.
//
// THE TRIGGER. EventDealDamage with Combat set, a positive amount, this
// creature as the source and a player as the target (renown's event,
// renownDamageEvent). The damaged player is fixed as the ability
// triggers (Params.Player). Ingest triggers commute: each only exiles the
// top card of a library, and two that name the same player exile its two
// top cards whichever resolves first.

// KeywordIngest is the canonical token for ingest (CR 702.115a).
const KeywordIngest = "ingest"

// ingestLabel is the stack label every ingest trigger carries.
const ingestLabel = "Ingest — that player exiles the top card of their library"

// ingestExileKey is the body every ingest trigger names (ADR 0041 P9): an
// on-disk identity, never renamed or reused. Params.Player is the player
// the creature dealt combat damage to.
const ingestExileKey = "ingest/exile-top"

// ingestExileBody is the registered body's reference.
var ingestExileBody = BodyRef{key: ingestExileKey}

func init() {
	DelayedBody(ingestExileKey, func(g *Game, _ *StackItem, p EffectParams) error {
		if g.playerByIDLocked(p.Player) == nil {
			return nil
		}
		_, err := g.MillToZoneForEffect(p.Player, 1, ZoneExile)
		return err
	})
}

// ingestTrigger is the one TriggeredAbility a single instance of ingest
// is. A package-level value, never mutated: keywordTriggersFor hands out
// copies of it.
var ingestTrigger = TriggeredAbility{
	Keyword: KeywordIngest,
	Watches: []EventKind{EventDealDamage},
	AppliesTo: func(ev Event, source *Card, _ Characteristic, g *Game) bool {
		return source != nil && renownDamageEvent(ev, source.InstanceID, g)
	},
	Build: func(ev Event, source *Card, _ Characteristic, _ *Game) *StackItem {
		item := NewKeyedTriggeredItem(source, ingestLabel, ingestExileBody, EffectParams{Player: ev.Target})
		item.Commutes = true
		return item
	},
}

// IngestCount reports how many instances of ingest the card has — a read
// for tests, the bot and the view, through the same walk the harvester
// uses.
func IngestCount(c *Card) int {
	return countAbilityTokens(c, KeywordIngest)
}
