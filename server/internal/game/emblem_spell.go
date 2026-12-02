package game

import "github.com/google/uuid"

// emblem_spell.go — an Emblem card cast as a spell (Essence of Ajani,
// Mystery Booster 2 playtest; S82 #6479):
//
//	"(As this spell resolves, put it into the command zone.)"
//
// The card is its own emblem. It is cast as any noninstant spell is,
// in its caster's main phase with the stack empty (CR 117.1a), and as
// it resolves it moves itself (CR 608.2n) from
// the stack into its owner's command zone, where it is filed as the
// emblem its Spec declares (CR 114.1, 114.4): the same object, with the
// emblem's key, so its abilities function there as any emblem's do.
// A copy of the spell is not a card: in the command zone it would cease
// to exist (CR 707.10a), so a resolving copy makes no emblem.

// PutResolvingSpellIntoCommandZoneAsEmblemForEffect moves the resolving
// spell `spellID` from the stack into its owner's command zone as the
// emblem its catalog entry declares. A copy, or a spell that is no
// longer on the stack, does nothing.
//
// Caller must hold g.mu, inside the spell's resolution.
func (g *Game) PutResolvingSpellIntoCommandZoneAsEmblemForEffect(spellID uuid.UUID) error {
	if g.Stack == nil || !g.Stack.Contains(spellID) {
		return nil
	}
	if item := g.StackMeta[spellID]; item != nil && item.IsCopy {
		return nil
	}
	src := g.findCardByIDLocked(spellID)
	if src == nil {
		return ErrCardNotFound
	}
	key := EmblemKey(BaseCatalogKey(catalogKeyOf(src)))
	def := catalogDef(key)
	if def == nil || def.Emblem == nil {
		return ErrNoEmblemRegistered
	}
	p := g.playerByIDLocked(src.Owner)
	if p == nil {
		return ErrPlayerNotFound
	}
	card, err := g.Stack.Remove(spellID)
	if err != nil {
		return err
	}
	if p.Emblems == nil {
		p.Emblems = newZone(ZoneCommand, p.ID)
	}
	p.Emblems.PushTop(Card{
		InstanceID:           card.InstanceID,
		Name:                 def.Emblem.Label,
		OracleID:             key,
		Owner:                p.ID,
		Controller:           p.ID,
		EnteredBattlefieldAt: timeNowUnixNano(),
	})
	g.layerVersion.Add(1)
	g.recomputeLayersLocked()
	return nil
}
