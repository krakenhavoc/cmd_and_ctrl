package game

import "github.com/google/uuid"

// opponents_artifact_activation.go — S82 GAP11 seam S11-13 (#6479):
// "You may activate abilities of artifacts your opponents control as though
// you control them." (The Fearsome Flock's LEVEL 4+ band).
//
// CR 602.2: only an object's controller can activate its activated ability
// "unless the object specifically says otherwise". This is the effect-side
// case First Officer (Rank) (other_rank_activation.go) and Piracy
// (tap_foreign_lands.go) already opened for a rank and a land: here a static
// ability of a permanent opens every artifact an opponent of its controller
// controls. It is data on the catalog row (CardDef.ActivatesOpponentsArtifacts),
// read live off the battlefield through the permanent's ability key, so a
// Flock that leaves, loses its abilities (CR 613.1f) or drops below its band
// takes the permission with it, and no func is reachable from Game.
//
// CR 609.4: "as though" applies only to the stated effect, and for that
// effect the game is treated exactly as if the condition were true. The
// stated effect is activating the ability, which includes paying its costs
// (CR 602.2h), so the activator is treated as the artifact's controller for
// "may I activate this row" (MayActivate asked of the artifact as though the
// activator controlled it, so an owner-only or opponents-only row keeps its
// own named activator) and for its costs: "{T}, Sacrifice this artifact" is
// payable (the Treasure case the card is printed for). For every other
// purpose the artifact stays its controller's (it is not stolen). Everything
// after the gate already reads the ACTIVATOR (any_player_activation.go): the
// costs are the activator's to pay, the stack item and the mana are theirs
// (CR 602.2a, CR 106.4), and the ability's "you" is the activator (CR 109.5).
//
// Mana abilities are covered too (CR 605): MayActivateManaLocked, the one gate
// ActivateManaAbility, the enumerator's manaMoves and the view share, opens an
// opponent's artifact's mana rows to the activator, as Piracy opens a land's.
// The auto-tapper does not plan them (as with an any-player mana row): the
// activator taps the artifact from the board and the mana floats.

// OpponentsArtifactActivation is one "You may activate abilities of
// artifacts your opponents control as though you control them" static.
type OpponentsArtifactActivation struct {
	// Label is the sentence as printed.
	Label string
	// While, when set, is the source's own counter gate: a leveler's band
	// ("LEVEL 4+", CR 711.2b) is {Kind: CounterLevel, AtLeast: 4}. Zero is
	// always.
	While CounterThreshold
}

// opponentsArtifactActivationsOf is the permissions permanent `c` makes
// right now: its ability key's rows whose counter gate it meets.
func opponentsArtifactActivationsOf(c *Card) bool {
	key := catalogAbilityKeyOf(c)
	if key == "" {
		return false
	}
	d := catalogDef(key)
	if d == nil {
		return false
	}
	for _, p := range d.ActivatesOpponentsArtifacts {
		if p.While.IsZero() || c.Counters[p.While.Kind] >= p.While.AtLeast {
			return true
		}
	}
	return false
}

// ActivatesOpponentsArtifactsLocked reports whether `player` controls a
// permanent whose static lets them activate abilities of artifacts their
// opponents control as though they controlled them. Caller must hold g.mu.
func (g *Game) ActivatesOpponentsArtifactsLocked(player uuid.UUID) bool {
	if g == nil || g.Battlefield == nil || player == uuid.Nil || CatalogLookup == nil {
		return false
	}
	for i := range g.Battlefield.Cards {
		src := &g.Battlefield.Cards[i]
		if src.Controller == player && opponentsArtifactActivationsOf(src) {
			return true
		}
	}
	return false
}

// reachesOpponentsArtifactLocked reports whether `player` may treat `source`,
// in `zone`, as an artifact of an opponent's whose abilities they may
// activate as though they controlled it. Every other player is an opponent
// (CR 102.2: no teams at a free-for-all table). Caller must hold g.mu.
func (g *Game) reachesOpponentsArtifactLocked(player uuid.UUID, source Card, zone ZoneKind) bool {
	return zone == ZoneBattlefield && player != uuid.Nil &&
		source.Controller != uuid.Nil && source.Controller != player &&
		source.IsArtifact() && g.ActivatesOpponentsArtifactsLocked(player)
}

// ReachesOpponentsArtifactForEffect is reachesOpponentsArtifactLocked for
// the enumerator and the view. Caller must hold g.mu.
func (g *Game) ReachesOpponentsArtifactForEffect(player uuid.UUID, source Card) bool {
	return g.reachesOpponentsArtifactLocked(player, source, ZoneBattlefield)
}

// asThoughControlled is `source` as `player` would see it if they controlled
// it (CR 609.4), for the "may this player activate this row" question only.
func asThoughControlled(source Card, player uuid.UUID) Card {
	source.Controller = player
	return source
}

// ArtifactTypes is CR 205.3g's list of artifact types, for a card that sets
// an object's artifact subtypes (CR 205.1a: "when an effect sets one or more
// of an object's subtypes, the new subtype(s) replaces any existing subtypes
// from the appropriate set"): The Fearsome Flock's "It becomes a Treasure"
// loses every one of them and adds Treasure, in one layer 4 record.
func ArtifactTypes() []string { return append([]string(nil), artifactTypes...) }
