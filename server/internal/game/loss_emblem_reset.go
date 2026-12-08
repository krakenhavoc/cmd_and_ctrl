package game

import "github.com/google/uuid"

// loss_emblem_reset.go — Puresteel Angel's emblem (S82 gap7 batch f041, #6479):
//
//	"If you would lose the game, instead your life total becomes 20, shuffle
//	 your graveyard into your library, you lose all poison counters, and you
//	 lose this emblem."
//
// The kind is read where every other loss replacement is (replaceLossLocked),
// but the source is an emblem in the owner's command zone (CR 114.3), not a
// permanent. CR 614.6: the loss never happens. The emblem is gone before the
// state-based pass that follows, so a second loss is not replaced (an emblem
// "lost" this way is a one-shot). Life is set first, so a pass that runs while
// a commander prompt over the tuck is open does not see 0 life again; the
// result is the same total (CR 119.5).

// lossEmblemResetTail shuffles the library once the graveyard has been put
// into it. Key is an on-disk identity: never renamed, never reused.
var lossEmblemResetTail = RegisterTail("then/loss-emblem-reset-shuffle", func(g *Game, o TailOutcome) error {
	return g.ShuffleLibraryForEffect(o.Tail.Player)
})

// replaceLossEmblemResetLocked applies the Puresteel Angel emblem's
// replacement for p, reporting whether it did. Caller must hold g.mu (write).
func (g *Game) replaceLossEmblemResetLocked(p *Player, cause LossCause) bool {
	ids, rows := g.gameActionReplacementSourcesLocked(p, ReplaceLoseGameResetLifeShuffleGraveyardNoPoisonLoseEmblem)
	if len(ids) == 0 {
		return false
	}
	source, row := ids[0], rows[0]
	g.EmitEvent(Event{
		Kind:   EventGameLossReplaced,
		Actor:  p.ID,
		Source: source,
		CardID: source,
		Label:  string(cause),
	})
	// "you lose this emblem": it ceases to exist (CR 114.2), and the layers
	// forget its statics.
	if p.Emblems != nil {
		_, _ = p.Emblems.Remove(source)
	}
	g.layerVersion.Add(1)
	g.recomputeLayersLocked()
	if delta := row.Life - p.Life; delta != 0 {
		_ = g.ChangePlayerLifeForEffect(source, p.ID, delta)
	}
	// "you lose all poison counters"
	if before := p.Counters[CounterPoison]; before > 0 && !g.poisonRemovalBarredLocked(p.ID) {
		setPlayerCounterLocked(p, CounterPoison, 0)
		mirrorLegacyPlayerCounterLocked(p, CounterPoison, 0)
		g.emitPlayerCounterDeltaLocked(p.ID, CounterPoison, before, 0, p.ID, source)
	}
	var cards []uuid.UUID
	if p.Graveyard != nil {
		for _, c := range p.Graveyard.Cards {
			cards = append(cards, c.InstanceID)
		}
	}
	if len(cards) == 0 {
		_ = g.ShuffleLibraryForEffect(p.ID)
		return true
	}
	_ = g.TuckCardsToLibraryKeyedForEffect(cards, TuckOptions{}, KeyedTail{Ref: lossEmblemResetTail, Player: p.ID, Source: source})
	return true
}
