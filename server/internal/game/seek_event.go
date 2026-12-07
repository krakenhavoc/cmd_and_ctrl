package game

// seek_event.go — "whenever you seek one or more cards" (S8-30, #6479:
// Vexyr, Ich-Tekik's Heir; Val, Marooned Surveyor).
//
// Seek is an MTG Arena keyword action with no Comprehensive Rules entry
// (effects/seek.go): a player puts cards with a quality from their library
// into their hand (or wherever the card says), chosen at random. Before this
// event a seek left only the ordinary library-to-hand zone moves behind it,
// which a "put it into your hand" that is not a seek makes too, so nothing
// could watch a seek.
//
// EventSeek is emitted once per seek that found at least one card, by the
// catalog's one seek pick (effects.SeekPick, which every seek goes through),
// before the found cards move. A seek that found nothing is not "seeking
// one or more cards" and emits nothing. Actor is the seeking player, Source
// the card whose effect told them to seek and Amount how many cards were
// found. The cards themselves are not named: a sought card is hidden in its
// owner's hand, as a drawn card is.
//
// An engine-internal kind, as EventInvestigate is: it is not narrated on
// the public log (the zone moves that follow are), so it is not on the wire.

// EventSeek records that a player sought one or more cards (Arena's seek).
const EventSeek EventKind = "seek"
