package game

import "github.com/google/uuid"

// any_player_activation.go — "Any player may activate this ability."
// ADR 0106 §1, #1793.
//
// CR 602.2: "Only an object's controller (or its owner, if it doesn't
// have a controller) can activate its activated ability unless the
// object specifically says otherwise." CR 602.1b: text after the colon
// "may state which players can activate that ability … This text is
// not part of the ability's effect. It functions at all times."
//
// So the permission is part of the ABILITY (ActivatedAbilityShape.
// AnyPlayer), not a record about a player. A layer-6 grant or copy of
// the ability carries it, and an ability-removal effect removes it with
// the ability.
//
// Everything after the "may this player activate" question already
// reads the ACTIVATOR: the board-wide gate, the timing read, the
// Condition, every cost validator and payer, and the stack item's
// Controller (CR 602.1a, CR 113.8, CR 109.5). That is why the rule has
// one function here, mayActivate, and three callers: the activation
// path, internal/legal's enumerator and the view.

// What an any-player row buys an activator who does not control it
// is the row's Purpose (purpose.go): the card-side declaration a policy
// reads to know whether reaching across the table is worth it (ADR 0106
// §1 decision 8, owner decision 2). The heuristic bot activates another
// player's ability ONLY when the row declares one, and prices it by its
// Draws and ControllerLosesLife: Flailing Ogre's "{1}: +1/+1" has none,
// so a bot never pumps an opponent's Ogre.

// MayActivate is the CR 602.2 "who may activate this" answer for one
// row of `source`, which is sitting in `zone`. The one predicate the
// activation path, the legal-move enumerator and the view share
// (ADR 0106 §1 decision 2), so a seat is never offered — or shown as
// live — an activation the engine refuses (#544).
//
// On the battlefield: the permanent's controller, or anyone when the
// row says "Any player may activate this ability". Two more named
// activators ride the same predicate (ADR 0106 §1 amendment 2026-10-07,
// #1947): "Only your opponents may activate this ability" (Clergy of
// the Holy Nimbus) is every player BUT the controller, and "Only this
// creature's owner may activate this ability" (Personal Incarnation) is
// the owner alone, so the controller of a stolen one cannot. Off the
// battlefield and the stack the CR 108.4a owner rule is unchanged: no
// printed any-player ability functions from a hidden zone, and Register
// refuses one that declares such a zone (checkAnyPlayerAbility in the
// effects package).
//
// A fourth named activator is the player the source is attacking
// (#6170, ADR 0106 §1 amendment 2026-11-25): Capricopian's "Only the
// player this creature is attacking may activate this ability". It is
// read off the source's own AttackingTarget, which names a seat only
// while the creature attacks a player, so the answer changes with a
// reselection (CR 508.7) and is nobody once combat is over.
//
// A third named activator is the granting effect's "you" (ADR 0106 §1
// amendment 2026-10-09, #1947): Martyrdom's granted "Only you may
// activate this ability" is open to the player who controlled the spell
// when it resolved, and to no one else, the creature's controller
// included. The row cannot know that player, so `origin` (the row's
// AbilityOrigin, parallel to the ability list) carries it. A
// GrantorOnly row with no recorded grantor is open to nobody, which is
// weaker than printed, never stronger.
//
// On the STACK (ADR 0106 §1 amendment 2026-10-16, #1865) the object is
// a spell, and every spell has a controller (CR 112.2, ADR 0104), so the
// battlefield's answer applies to it unchanged: the spell's controller,
// or anyone for an "Any player may activate this ability" row. Lightning
// Storm is the one printed card. Card.Controller on the stack is layer
// 2's answer (stackControlPassLocked), so a spell somebody has taken is
// the taker's to pump.
//
// CanActivateAbilities (Arrest) and the board-wide gate are NOT asked
// here. They restrict the object or the ability, not the activator, so
// they apply to every player and are asked by each caller beside this.
func MayActivate(player uuid.UUID, source Card, zone ZoneKind, ab ActivatedAbilityShape, origin AbilityOrigin) bool {
	if zone == ZoneBattlefield || zone == ZoneStack {
		switch {
		case ab.AnyPlayer:
			return true
		case ab.OpponentsOnly:
			return source.Controller != player
		case ab.OwnerOnly:
			return source.Owner == player
		case ab.GrantorOnly:
			return origin.Granted() && origin.Activator != uuid.Nil && origin.Activator == player
		case ab.DefendingPlayerOnly:
			// #6170: the player this creature is attacking. A seat id in
			// AttackingTarget is a player under attack; a planeswalker's,
			// a battle's or AttackingNothing's never equals a seat.
			return player != uuid.Nil && source.AttackingTarget == player && source.Controller != player
		}
		return source.Controller == player
	}
	// S9-02, CR 901.6: a face-up plane's abilities are its planar
	// controller's, stamped on the card as its Controller.
	if IsFaceUpPlanarActivationSource(source, zone) {
		return source.Controller == player
	}
	return source.Owner == player
}

// MayActivateMana is MayActivate for one row of the CR 605 list (ADR
// 0106 §1 amendment 2026-10-16, #1864): on the battlefield the
// permanent's controller, or anyone when the row says "Any player may
// activate this ability" (Mana Cache); off it, the CR 108.4a owner. The
// one predicate ActivateManaAbility, internal/legal's manaMoves and the
// view share, so a seat is never offered a mana activation the engine
// refuses (#544).
//
// CanActivateManaAbilities (Arrest) and the board-wide gate restrict
// the object, not the activator, and each caller asks them beside this.
func MayActivateMana(player uuid.UUID, source Card, zone ZoneKind, ab ManaAbilityShape) bool {
	if zone == ZoneBattlefield {
		return source.Controller == player || ab.AnyPlayer
	}
	// S10-06, CR 901.6: a face-up plane's mana abilities are its planar
	// controller's, as its other activated abilities are (MayActivate).
	if IsFaceUpPlanarActivationSource(source, zone) {
		return source.Controller == player
	}
	return source.Owner == player
}

// HasAnyPlayerManaAbility reports whether any mana ability `c` offers
// right now says "Any player may activate this ability". The fast
// negative the activation path, the enumerator and the view take for a
// permanent the player does not control; the row named is still held to
// MayActivateMana.
func HasAnyPlayerManaAbility(c Card) bool {
	for _, ab := range ManaAbilitiesForCard(c) {
		if ab.AnyPlayer {
			return true
		}
	}
	return false
}

// ReachesAcross reports whether the row names an activator other than
// the plain controller: any player, only the controller's opponents,
// only the owner, only the player who granted the row, or only the
// player the source is attacking.
func (ab ActivatedAbilityShape) ReachesAcross() bool {
	return ab.AnyPlayer || ab.OpponentsOnly || ab.OwnerOnly || ab.GrantorOnly || ab.DefendingPlayerOnly || ab.EnchantedControllerOnly
}

// HasAnyPlayerAbility reports whether any activated ability `c` offers
// right now names an activator other than its controller (AnyPlayer,
// OpponentsOnly or OwnerOnly). The enumerator's and the view's fast
// negative for a permanent the seat does not control: almost no
// permanent has one, and the answer is "skip it". The row actually
// named is still held to MayActivate.
func HasAnyPlayerAbility(c Card) bool {
	for _, ab := range ActivatedAbilitiesForCard(c) {
		if ab.ReachesAcross() {
			return true
		}
	}
	return false
}
