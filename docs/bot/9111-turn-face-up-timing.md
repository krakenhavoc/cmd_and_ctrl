# When the bot turns a face-down creature up (#9111)

**`Config.FaceUpWaitsForMain`** and **`Config.LeftoverFaceUp`**
(`aiseat/heuristic/face_up_timing.go`; without them:
`heuristic-without:FaceUpWaitsForMain+LeftoverFaceUp`).

`valueOfTurnFaceUp` prices the turn-face-up special action (CR 702.37e, 708.6)
the same way in every window. The two timing rules that casts and activations
follow never covered it:

- **The bot's own upkeep and draw step.** ADR 0126's owner amendment
  (`waitmain.go`) says these aren't a spend window. A land tapped there stays
  tapped through both main phases, and the same play is still on offer in the
  main phase, beside the turn plan and the land drop. Casts wait
  (`WaitForMain`), activations wait (`ActivationsWaitForMain`, #6700), and so
  does a mana sink (#4559). The flip didn't wait: bot250's audit games took it
  in 19 of 43 own-upkeep offers. Titania ({4}{G}{G}) and Yedora ({4}{G}) were
  turned up before the draw. With `FaceUpWaitsForMain`, a flip paid in mana
  waits for the main phase there.
- **The end step before the bot's turn.** With the stack empty, mana that isn't
  spent empties and the lands untap (ADR 0126 §5). So a cast or an activation
  that costs only mana clears `LeftoverThreshold` there.
  `costsOnlyManaAndTaps` answers false for a special action, so a flip worth
  +1.00 still had to clear `InstantThreshold` (1.50). The bot passed with six
  sources untapped while Ainok Survivalist's megamorph and Body of Knowledge
  were on offer, and on its own turn the same flip costs that turn's mana.
  With `LeftoverFaceUp`, the flip clears the leftover bar there.

Both rules cover only a flip paid in mana alone. The move's label must name the
cost in mana symbols (`Turn face up {1}{G} …`), and the move must name no
reveal, sacrifice, discard or return. A flip that pays life
(`Turn face up — pay 5 life`) or any of those keeps its price and its bar.
`LeftoverKeepsTreasures` applies as it does to a leftover cast: a flip that
would need a Treasure cracked isn't a leftover use. Turning a creature up in an
opponent's turn, to win a combat, is priced as before.

Pinned by `face-up-timing-04e9468f-1683-s1` (the upkeep) and
`face-up-timing-a8c43166-2690-s2` (the end step) in the strength suite, through
`suite/issue9111_test.go`. Measurements:
[9111-turn-face-up-timing.md](../bot-measurements/9111-turn-face-up-timing.md).
