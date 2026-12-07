package game

import "slices"

// attach_commander.go is S9-04 (S82 GAP9, #6479): the Commander
// enchantment of the Un-known Event playtest cards (Taught by Serra and
// its cycle):
//
//	"Commander enchantment (This aura enchants a commander creature, and
//	 remains attached to the creature as it moves between any face-up
//	 zones. You can cast it on a Commander in your command zone.)"
//
// The relation is still Card.AttachedTo, and the off-battlefield host is
// ADR 0154's: AttachForEffect admits a host in a zone the Aura's enchant
// clause lists (offBattlefieldHostLocked), here a commander in its
// owner's command zone. What this file adds is the reminder text's
// "remains attached ... as it moves": an Aura whose clause is marked
// TargetSpec.FollowsCommander is not pinned to the CR 400.7 object it was
// attached to. It stays legal while the card it is attached to is a
// commander on the battlefield that its clause accepts (a commander
// creature), or a commander card in a command zone, a graveyard, exile
// face up, or on the stack: the face-up zones a card moves between. In a
// hand or a library, face down, or gone, it is illegal and goes to its
// owner's graveyard (CR 704.5m). Every "enchanted creature" static reads
// the battlefield only (AttachedHostOf), so off the battlefield it does
// nothing, and it applies again the moment the commander returns.
//
// Pure reads of existing records: no new route from Game to a func.

// commanderEnchantmentFaceUpZones are the zones a Commander enchantment's
// commander may move through without the Aura falling off, besides the
// battlefield.
var commanderEnchantmentFaceUpZones = []ZoneKind{ZoneCommand, ZoneGraveyard, ZoneExile, ZoneStack}

// commanderEnchantmentLegalLocked judges a Commander enchantment (S9-04).
// judged is false for every other attachment, which the caller judges
// the ordinary way.
//
// Caller must hold g.mu. Must run after the layer recompute, like every
// type read in attachmentLegalLocked.
func (g *Game) commanderEnchantmentLegalLocked(c *Card) (ok, judged bool) {
	if c == nil || !c.IsAura() || c.Bestowed || c.EnchantSwapped || c.AttachedTo.Kind != TargetCard {
		return false, false
	}
	spec := auraEnchantSpecOf(c)
	if spec == nil || !spec.FollowsCommander {
		return false, false
	}
	if findCardOnBattlefield(g, c.AttachedTo.ID) >= 0 {
		src := SourceChooser(c.Controller)
		src.text = c.TextWords
		return g.specMatchLocked(src, spec, c.AttachedTo, false), true
	}
	z := g.findCardZoneLocked(c.AttachedTo.ID)
	if z == nil || !slices.Contains(commanderEnchantmentFaceUpZones, z.Kind) {
		return false, true
	}
	host, found := g.cardInZoneLocked(z, c.AttachedTo.ID)
	return found && host.IsCommander && !host.FaceDown, true
}

// followCommandersLocked re-pins every legal Commander enchantment to the
// object its commander is now: "remains attached to the creature as it
// moves" (S9-04). The link's epoch is the host's current CR 400.7 epoch,
// so every reader of a pinned link (the last-known attachment lists, a
// re-attach's "moved" test) sees the commander it is on now. Runs at the
// head of the CR 704.5m pass, which judges the link first.
//
// Caller must hold g.mu (write).
func (g *Game) followCommandersLocked() {
	for i := range g.Battlefield.Cards {
		c := &g.Battlefield.Cards[i]
		if ok, judged := g.commanderEnchantmentLegalLocked(c); !judged || !ok {
			continue
		}
		if epoch := g.cardObjectEpochLocked(c.AttachedTo.ID); epoch >= 0 && epoch != c.AttachedEpoch {
			c.AttachedEpoch = epoch
		}
	}
}
