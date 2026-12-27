# A reanimation spell waits for the creature its enabler sets up (#8549, S75)

`Config.ReanimationWaitsForSetup` (`reanimation_setup.go`,
[ADR 0247 amendment 6](../decisions/0247-draw-aware-evaluation.md#amendment-6-2026-12-27-8549-the-creatures-the-decks-own-spells-return)).
A reanimation cast was priced by the best target in the graveyards now. In
bot194's seed 19400007 the bot held Buried Alive and flashed Unburial Rites
back on Birds of Paradise. The enabler was no better read: a search into the
graveyard was half a card, so Entomb was worth less than passing with
Reanimate beside it.

Now both read one plan:

- The reanimation is charged what a better creature is worth over its
  target, when an enabler the bot can use this moment would put that
  creature into its graveyard. An enabler is a castable card in hand that
  searches a card into the graveyard, or a discard outlet on the battlefield
  and a creature in hand the spell returns.
- The enabler's cast is credited with what it adds to the best creature a
  reanimation spell castable by next turn could already return.

The creature counts in full when the open mana pays for both, and at 0.6 when
the spell waits a turn. The library's creatures come from the bot's own
decklist, by their printed bodies. Other reanimation spells in hand take the
best creatures first, so a second one is still spent on a small body.

A target worth playing now still wins. With no usable enabler nothing changes:
the issue's first row, Animate Dead on Elvish Mystic with Elesh Norn stuck in
hand and nothing to discard it, is still cast. A return with terms (Victimize)
and a mass return (Exhume, Living Death) are not read.

`BaselineConfig()` turns it off; `heuristic-without:ReanimationWaitsForSetup`
seats today's heuristic without it.
