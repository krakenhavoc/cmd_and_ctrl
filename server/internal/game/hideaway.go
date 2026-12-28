package game

import (
	"errors"
	"slices"

	"github.com/google/uuid"
)

// hideaway.go — CR 702.75, hideaway (ADR 0091, #1331).
//
//	"Hideaway N" means "When this permanent enters, look at the top N
//	 cards of your library. Exile one of them face down and put the
//	 rest on the bottom of your library in a random order. The exiled
//	 card gains 'The player who controls the permanent that exiled this
//	 card may look at this card in the exile zone.'"   — CR 702.75a
//
// And every hideaway card then prints a linked ability (CR 607.2a):
// "… you may play the exiled card without paying its mana cost".
//
// Three things the engine had no shape for, each small:
//
//  1. A FACE-DOWN EXILE WHOSE VIEWER IS ANOTHER OBJECT'S CONTROLLER —
//     FaceDownHidden. ADR 0069's viewers table had "nobody" (a plain
//     face-down exile), "the owner" (foretell) and "the controller"
//     (a CR 708.2 permanent, whose controller is its own). Hideaway's
//     viewer is the controller of the PERMANENT THAT EXILED IT, so the
//     answer is read through Card.HiddenBy (faceDownViewersLocked) and
//     kept current as that permanent changes hands
//     (hideawayKnowersSweepLocked). CR 406.3 keeps anyone who has
//     already looked.
//
//  2. THE LINK — Card.HiddenBy, the permanent OBJECT {instance, epoch},
//     stamped as the card lands and cleared by MoveCard on any move.
//     HiddenCardsForEffect is CR 607.2a's "the exiled card": the cards
//     still in exile that THIS object's hideaway put there.
//
//  3. THE FREE PLAY, written by the card's own linked ability
//     (effects.PlayHiddenCard), during its resolution (CR 608.2g). A
//     hidden SPELL is offered by OfferResolutionCastForEffect at "{0}"
//     (#9082); the engine already casts a face-down exiled card
//     (foretell — CR 406.3a turns it face up as it is cast). A hidden
//     LAND is played by PlayLandDuringResolutionForEffect below: a land
//     play with the turn's land drop and no special-action window.
//
// The look-and-choose itself is effects.Hideaway, which composes the
// primitives that already exist: LookAtTopOfLibraryForEffect, a
// choose_cards prompt, ExileHiddenForEffect below, and
// PutOnBottomInRandomOrderForEffect.

// ObjectRefOf is the {instance, CR 400.7 epoch} pair that names one
// OBJECT rather than one card — the shape a hideaway link, a prepare
// copy's permanent and a cast permission's card all use.
func ObjectRefOf(c Card) PermissionCardRef {
	return PermissionCardRef{ID: c.InstanceID, Epoch: c.ObjectEpoch}
}

// hiddenSourceLocked is the permanent a hideaway link names, while it
// is still that object on the battlefield; nil otherwise.
func (g *Game) hiddenSourceLocked(ref PermissionCardRef) *Card {
	if ref.ID == uuid.Nil {
		return nil
	}
	src := findBattlefieldCard(g, ref.ID)
	if src == nil || src.ObjectEpoch != ref.Epoch {
		return nil
	}
	return src
}

// hiddenByControllerLocked answers FaceDownHidden's viewer rule: the
// controller of the permanent that exiled the card (CR 702.75a), or
// uuid.Nil when that permanent is gone.
func (g *Game) hiddenByControllerLocked(c Card) uuid.UUID {
	if src := g.hiddenSourceLocked(c.HiddenBy); src != nil {
		return src.Controller
	}
	return uuid.Nil
}

// ExileHiddenForEffect exiles one card face down under hideaway
// (CR 702.75a): FaceDownHidden, linked to `source` — the permanent
// object whose hideaway is resolving — so its controller may look at
// it and its linked ability can find it. Through the shared exit
// primitive, so a commander hidden off the top of its owner's library
// is still offered the command zone (CR 903.9); a card that goes there
// instead was never hidden and carries no link.
//
// Answers whether the move paused on such a prompt.
//
// Caller must hold g.mu.
func (g *Game) ExileHiddenForEffect(source PermissionCardRef, actor, cardID uuid.UUID) (bool, error) {
	return g.routeCardToZoneLocked(zoneRoute{
		CardID:   cardID,
		Dst:      ZoneExile,
		Actor:    actor,
		Source:   source.ID,
		FaceDown: FaceDownHidden,
		HiddenBy: source,
	})
}

// ExileHiddenLinkedForEffect is ExileHiddenForEffect for an ability that
// exiles a card face down and later says "cards exiled WITH <this>"
// (CR 607.2a), not "the exiled card": Urianger Augurelt's Draw Arcanum,
// "look at the top card of your library. You may exile it face down", and
// Play Arcanum's "you may play cards exiled with Urianger Augurelt"
// (ADR 0091's 2026-10-15 amendment, #3787).
//
// The card lands FaceDownHidden, HiddenBy `source`, exactly as a
// hideaway card does, so the controller of the permanent that exiled it
// may look at it and nobody else may (CR 406.3), and it ALSO carries
// Card.ExiledWith naming `source`, which is the link a cast permission's
// filter reads (PermissionFilter.ExiledWithSource) and the one
// ExiledWithForEffect lists. Hideaway's own exile does not stamp it:
// that card is read back through HiddenBy ("the exiled card"), and a
// standing permission over "cards exiled with" would otherwise reach
// the hideaway land's card too.
//
// Answers whether the move paused on a CR 903.9 commander prompt.
//
// Caller must hold g.mu.
func (g *Game) ExileHiddenLinkedForEffect(source PermissionCardRef, actor, cardID uuid.UUID) (bool, error) {
	return g.routeCardToZoneLocked(zoneRoute{
		CardID:     cardID,
		Dst:        ZoneExile,
		Actor:      actor,
		Source:     source.ID,
		FaceDown:   FaceDownHidden,
		HiddenBy:   source,
		ExiledWith: source,
	})
}

// HiddenCardsForEffect is CR 607.2a's "the exiled card" for a hideaway
// permanent: the cards still in exile that `source` — that exact
// object — exiled with its hideaway, oldest first. Empty once the card
// has been played or has left exile any other way, and empty for a
// hideaway permanent that was bounced and replayed (a new object hid
// nothing). Evercoat Ursine's two hideaways make two.
//
// `source` is an object reference rather than an instance ID so a
// linked ability resolving after its permanent has left the
// battlefield still finds what that permanent hid (CR 607.2a reads the
// exile, not the permanent): the caller captures the reference as the
// ability goes on the stack.
//
// Caller must hold g.mu.
func (g *Game) HiddenCardsForEffect(source PermissionCardRef) []uuid.UUID {
	if g.Exile == nil || source.ID == uuid.Nil {
		return nil
	}
	var out []uuid.UUID
	for _, c := range g.Exile.Cards {
		if c.HiddenBy == source {
			out = append(out, c.InstanceID)
		}
	}
	return out
}

// hideawayKnowersSweepLocked keeps FaceDownHidden's viewer current: the
// controller of the permanent that hid each card is a knower of it.
// A hideaway land that changes hands hands the look over with it; the
// old controller is not removed, because CR 406.3 lets a player who
// has looked "continue to look at that card until it leaves the exile
// zone … even if the instruction allowing the player to do so no
// longer applies".
//
// Run with the state checks, where every other "the board changed, is
// this still true" rule runs. It changes no game object's
// characteristics and fires nothing, so it never extends the SBA loop.
//
// Caller must hold g.mu in write mode.
func (g *Game) hideawayKnowersSweepLocked() {
	if g.Exile == nil {
		return
	}
	for i := range g.Exile.Cards {
		c := &g.Exile.Cards[i]
		if c.FaceDownKind != FaceDownHidden || c.HiddenBy.ID == uuid.Nil {
			continue
		}
		if viewer := g.hiddenByControllerLocked(*c); viewer != uuid.Nil && g.playerByIDLocked(viewer) != nil {
			c.AddKnower(viewer)
		}
	}
}

// CanPlayLandDuringResolutionForEffect is PlayLandDuringResolutionForEffect's
// gate on its own: the card is a land outside the battlefield and the
// stack, it is playerID's turn (CR 305.3), and they have a land drop
// left (CR 305.2b). A caller asks it before offering the "you may", so
// a player is never asked about a play the rules would ignore.
//
// Caller must hold g.mu.
func (g *Game) CanPlayLandDuringResolutionForEffect(playerID, cardID uuid.UUID) bool {
	return g.CanPlayLandFaceDuringResolutionForEffect(playerID, cardID, -1)
}

// CanPlayLandFaceDuringResolutionForEffect is the same gate for one face
// of the card (#4697): a modal double-faced card whose back face is a
// land is played as that face (CR 712.12), so the face is the one
// judged. A face below zero is the card as it is in its zone; a face the
// card does not offer to be played (CastableFaces: a transforming card's
// back, an Adventure's own half) is never a land play.
//
// Caller must hold g.mu.
func (g *Game) CanPlayLandFaceDuringResolutionForEffect(playerID, cardID uuid.UUID, face int) bool {
	src := g.findCardZoneLocked(cardID)
	if src == nil || src.Kind == ZoneBattlefield || src.Kind == ZoneStack {
		return false
	}
	card, ok := g.cardInZoneLocked(src, cardID)
	if !ok {
		return false
	}
	if face >= 0 {
		if !slices.Contains(card.CastableFaces(), face) {
			return false
		}
		card.SetFace(face)
	}
	if !card.IsLand() {
		return false
	}
	// ADR 0109 §4, CR 101.2 and CR 305.2a: a land played while a spell
	// resolves is still a land play, so "players can't play lands" stops
	// it too. The one gate the cast path, the enumerator and the view ask.
	if g.LandPlayGateLocked(playerID, card, src.Kind) != nil {
		return false
	}
	paused, waiting := g.landPlaysAwaitingEntryLocked(playerID, cardID)
	return !waiting && g.IsActiveTeamPlayerLocked(playerID) && g.LandDropsRemainingLocked(playerID) > paused
}

// PlayLandDuringResolutionForEffect is "you may PLAY [that land]" when
// the instruction is carried out while a spell or ability is resolving
// (CR 608.2g) — hideaway's free play of a hidden land (ADR 0091's
// 2026-09-23 amendment), and every other "you may play it" that is
// offered as an effect resolves.
//
// It is a LAND PLAY, not a "put onto the battlefield" (CR 305.4): it
// counts against the turn's allowance, and CR 305.2a counts a land
// played during a resolution like any other. What it does NOT need is
// the special-action window — a main phase with an empty stack is the
// rule for a land played from hand with priority (CR 305.1), not for a
// land an effect instructs a player to play. Two things still stop it,
// both CR 305's "ignore any part of an effect that instructs a player
// to do so": no land drop left (CR 305.2b), and not the player's turn
// (CR 305.3). Either answers (false, nil) with nothing moved.
//
// The entry goes through the one land entry: the CR 614 window with
// landPlay set, then executeEntryToBattlefieldLocked, which bumps the
// land-drop tally, stamps the controller, clears the face-down state
// (MoveCard, CR 406.3a), marks the table and fires the ETB — the path a
// paused land play from hand finishes on. The entry may pause (a
// shockland's "pay 2 life"); the resume finishes it.
//
// Answers whether the land was played or its entry paused on a prompt.
//
// Caller must hold g.mu.
func (g *Game) PlayLandDuringResolutionForEffect(playerID, cardID uuid.UUID) (bool, error) {
	return g.PlayLandFaceDuringResolutionForEffect(playerID, cardID, -1)
}

// PlayLandFaceDuringResolutionForEffect is PlayLandDuringResolutionForEffect
// as one face of the card (#4697): a modal double-faced card's land back
// face (CR 712.12). A face below zero plays the card as it is. The face
// is stamped on the card in its zone before the replacement pipeline
// runs, as castSpellLocked's land branch does (ADR 0034: the pipeline and
// a paused entry's resume find the card by ID), and put back when the
// play does not happen.
//
// Caller must hold g.mu.
func (g *Game) PlayLandFaceDuringResolutionForEffect(playerID, cardID uuid.UUID, face int) (bool, error) {
	if !g.CanPlayLandFaceDuringResolutionForEffect(playerID, cardID, face) {
		return false, nil
	}
	src := g.findCardZoneLocked(cardID)
	if face >= 0 {
		wasFace := setFaceInZoneLocked(src, cardID, face)
		played := false
		defer func() {
			if !played {
				setFaceInZoneLocked(src, cardID, wasFace)
			}
		}()
		ok, err := g.playLandDuringResolutionLocked(playerID, cardID, src)
		played = ok
		return ok, err
	}
	return g.playLandDuringResolutionLocked(playerID, cardID, src)
}

// playLandDuringResolutionLocked is the land play itself, the card
// already wearing the face it is played as. Caller must hold g.mu.
func (g *Game) playLandDuringResolutionLocked(playerID, cardID uuid.UUID, src *Zone) (bool, error) {
	ev := &ReplacementEvent{
		Kind:           RepEventMove,
		CardID:         cardID,
		OldZone:        src.Kind,
		NewZone:        ZoneBattlefield,
		Actor:          playerID,
		entryResumable: true,
		landPlay:       true,
		landPlayer:     playerID,
	}
	out, err := g.applyReplacementsLocked(ev)
	if errors.Is(err, errReplacementPending) {
		return true, nil
	}
	if err != nil && !errors.Is(err, ErrReplacementIterationExceeded) {
		g.clearReplacementEventLocked(ev.ID)
		return false, err
	}
	defer g.clearReplacementEventLocked(ev.ID)
	if out == nil || out.Canceled {
		return false, nil
	}
	entered, err := g.executeEntryToBattlefieldLocked(out)
	return entered != uuid.Nil, err
}
