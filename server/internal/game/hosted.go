package game

import "github.com/google/uuid"

// hosted.go — Realms and hosting (Immersturm Battlefield, S82 GAP6, #5465):
//
//	"Host {1}{R} ({1}{R}: Host target creature at this Realm. A Realm can
//	 host any number of creatures. Host only as a sorcery.)"
//
// Hosting is a relation between two objects: the Realm remembers each
// creature it hosts (Card.Hosted), and an ability of the Realm reads the
// relation back ("Hosted creatures get +2/+0 and have haste"). It ends for
// a creature that leaves the battlefield (it is a new object, CR 400.7) and
// for every creature when the Realm leaves (its Hosted is cleared). A
// creature that changes controller stays hosted: nothing in the text ties
// hosting to control.

// HostForEffect makes the Realm `realm` host the creature `creature`. A
// Realm that has left the battlefield hosts nothing, and a creature already
// hosted there is not added twice.
//
// Caller must hold g.mu.
func (g *Game) HostForEffect(realm uuid.UUID, creature ObjectRef) {
	c := findBattlefieldCard(g, realm)
	if c == nil || creature.ID == uuid.Nil {
		return
	}
	for _, h := range c.Hosted {
		if h == creature {
			return
		}
	}
	hosted := make([]ObjectRef, 0, len(c.Hosted)+1)
	c.Hosted = append(append(hosted, c.Hosted...), creature)
	g.layerVersion.Add(1)
}

// Hosts reports whether `realm` hosts `creature`, as the object it now is.
// Passive (no lock, no game): safe from a layer predicate.
func Hosts(realm, creature *Card) bool {
	if realm == nil || creature == nil {
		return false
	}
	for _, h := range realm.Hosted {
		if h.ID == creature.InstanceID && h.Epoch == creature.ObjectEpoch {
			return true
		}
	}
	return false
}
