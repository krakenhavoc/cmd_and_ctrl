package effects

import (
	"github.com/google/uuid"

	"github.com/krakenhavoc/cmd_and_ctrl/server/internal/game"
)

// battles.go — the card-facing half of S27's battle support
// (CR 310). The lifecycle is engine-side and keys off the card type:
// defense counters on entry, the protector prompt, and the CR 704.5v/w
// sweep at zero defense are all in server/internal/game/battle.go and
// apply to a battle the catalog has never heard of.
//
// What a card file declares here is:
//
//	BattleSpec     the printed defense, as a FALLBACK for cards that
//	               never go through deck import
//	DefeatedTrigger the "when this Siege is defeated" ability
//
// A battle's own ETB trigger is an ordinary EventETB TriggeredAbility
// and needs nothing special.

// BattleSpec is a battle's printed battle data — the catalog's
// fallback copy of what the deck importer stamps onto
// game.Card.StartingDefense from Scryfall.
//
// LEAVE IT ALONE FOR A REAL CARD. Defense is printed card data like
// power, toughness and starting loyalty, not card-effect data: the
// importer parses Scryfall's per-face `defense` and the engine stamps
// the counters on every battlefield entry, catalog entry or not. This
// slot exists for the cards that never go through import — tokens,
// fixtures, the demo seed — exactly as Spec.StartingLoyalty does
// after #274. Setting it on a card a player can actually own is
// redundant at best and a second source of truth at worst.
//
// It is declared, and the Sieges in this batch do set it, because a
// battle is a new enough card type that a reader deserves to see the
// number next to the rules text — and because that makes the fallback
// path itself testable without a Scryfall fixture.
type BattleSpec struct {
	// Defense is the printed defense (CR 310.4) — the number of
	// defense counters the battle enters with.
	Defense int

	// Subtype is the battle's printed subtype: "Siege" today, and
	// nothing else has been printed. Carried so a future
	// "battles you control" or per-subtype rule has something to
	// read that is not a substring of the type line.
	Subtype string
}

// BattleSubtypeSiege is the only printed battle subtype (CR 310.12).
// A Siege is the one that chooses a protector and that transforms
// when defeated.
const BattleSubtypeSiege = "Siege"

// DefeatedTrigger declares a battle's "when this is defeated"
// ability (CR 310.12b) — the last defense counter has come off.
//
// It is an ordinary triggered ability on an ordinary event, so it
// uses the stack and can be responded to. The engine announces the
// defeat from the state-based action pass. A Siege then stays on the
// battlefield at zero defense until the trigger has left the stack
// (CR 704.5v); a battle of any other type goes to its owner's graveyard
// in that same pass (CR 704.5w).
func DefeatedTrigger(label string, effect func(g *game.Game, item *game.StackItem) error) game.TriggeredAbility {
	return On(game.EventBattleDefeated, Self, label, effect)
}

// SiegeBackFace is the face index every printed Siege's back half
// sits on. Scryfall puts the battle first on every one of the 36
// `transform` battles in the dump, so the back is always face 1 —
// named rather than written as a literal because it is the value the
// grant, the catalog key ("<oracle_id>#1") and faceOnResolve all have
// to agree on.
const SiegeBackFace = 1

// SiegeDefeated is the reminder-text half every printed Siege shares:
// "exile it, then cast it transformed" (CR 310.12b).
//
// The battle leaves the battlefield for exile, and the exiled card is
// stamped with a grant that opens its BACK face, for nothing, to the
// player who controlled the battle. That is the S32 half of the seam
// S27 named: CastPermission.Faces says which faces a per-instance
// grant opens, CastSpell's exile branch reads it before the face gate
// (faceForCastLocked), and faceOnResolve keeps a cast `transform`
// face rather than forcing every permanent front-up. Without all
// three the cast would have announced Refraction Elemental and
// resolved into Invasion of Karsus — a defeated battle re-entering
// the battlefield, which is worse than not casting it at all.
//
// # The price
//
// "{0}", not "" — CastPermission.Cost reads the empty
// string as "no override, pay the printed cost", and a Siege back
// face HAS no printed cost (Scryfall gives every one of them
// `mana_cost: ""`), so the printed path would charge nothing by
// accident rather than by instruction. Spelling it {0} means the
// parser never sees the blank cost at all. Same reasoning, same
// idiom, as cascade's grantFreeCastLocked.
//
// # The cast window
//
// Printed, the cast happens as the defeated trigger resolves and
// ignores timing (CR 608.2g). The trigger stamps a permission (flash
// timing, so a Siege defeated on anyone's turn can be cast in any step)
// and, since #4250, asks the resolution_cast prompt over the exiled card
// inside the trigger's resolution: the cast is made then, with its
// targets and modes, and nobody receives priority in between. The
// decline lapses the permission (LapseStaysInExile), leaving the back
// face in exile (a Siege whose cast is declined stays exiled). Outside a
// resolution the permission alone is the window, closing on the holder's
// next pass, and an end-of-turn duration backs it up.
//
// A back face left uncast stays in exile, which is where printed
// leaves a Siege whose transformed cast is countered, so nothing has
// to sweep it.
func SiegeDefeated() func(g *game.Game, item *game.StackItem) error {
	return func(g *game.Game, item *game.StackItem) error {
		battleID := item.SourceCardID
		if battleID == uuid.Nil {
			return nil
		}
		// The Siege waits on the battlefield for this trigger (CR
		// 704.5v). One that was destroyed, bounced or blinked in
		// response is a new object (CR 400.7), and nothing is exiled or
		// cast.
		if !OnBattlefield(g, battleID) || SourceIsNewObject(g, item) {
			return nil
		}
		// A Siege with no imported back face — a fixture, a demo-seed
		// row, a Clever Impersonator that copied one — gets the exile
		// and no grant, and so does a token, which can't be cast.
		// Granting one would be actively wrong rather than incomplete:
		// SetFace clamps an out-of-range index to 0, so a grant for a
		// face that does not exist would offer the BATTLE itself as a
		// free cast out of exile. Exiling is the half that is right
		// either way (#259).
		if c, ok := g.LookupCardForEffect(battleID); !ok || c.IsToken() || c.FaceCount() <= SiegeBackFace {
			return g.ExileCardForEffect(battleID)
		}
		// The grant names the ability's controller, which is the
		// battle's controller — the player who cast it, not the one
		// who defeated it. A Siege is protected by an opponent and
		// attackable by everyone else, so the two are routinely
		// different players and the card is unambiguous about which
		// one gets the back face.
		//
		// #4250: the cast is made during the trigger's resolution (CR
		// 608.2g), through the resolution_cast prompt over the exiled
		// card; the decline leaves it in exile.
		return ExileWithPermissionThenOffer(g, battleID, battleID, game.CastPermission{
			Player:      item.Controller,
			Cost:        "{0}",
			CastOnly:    true,
			Timing:      game.TimingFlash,
			LapseOnPass: game.LapseStaysInExile,
			Faces:       []int{SiegeBackFace},
			Label:       "Cast it transformed, without paying its mana cost",
		}, "")
	}
}
