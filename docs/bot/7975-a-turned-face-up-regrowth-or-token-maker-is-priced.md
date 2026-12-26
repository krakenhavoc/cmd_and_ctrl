# A turned-face-up regrowth or token maker is priced (#7975, S75)

The `turn_face_up` special action is priced at the flat
`SpecialActionValue` plus what the card declares in `Purpose.FaceUp`
(`turned_face_up` on the wire), and only Unstable Hulk declared one. In
data74 a face-down Den Protector was offered its megamorph flip in 42
windows and taken in none (+1.10, "nothing worth doing"). One of those
windows was its own end step with eight untapped lands and fourteen cards in
the graveyard (seed 7407301, turn 7). Den Protector now declares its return
as `FaceUp`'s `GraveyardReturn` of any card to hand. That is the new kind
`card`, accepted only in that slot, and the face-up slot is the one
fireless place a `GraveyardReturn` may sit. Thelonite Hermit declares its
four 2/2 Saprolings as creature tokens, which the face-up price already read.
With `Config.PriceFaceUpReturns` (`face_up_return.go`) the flip is credited
with the cards of the declared kind the bot's graveyard holds, up to the
count, at `Weights.Hand` each (`graveyardReturnValue`, as for a Class
level). An empty graveyard adds nothing. `BaselineConfig()` turns it off,
and `heuristic-without:PriceFaceUpReturns` does the same in the arena.
The bigger face-up body of a manifested card (Curator Beastie's 6/6 under a
2/2) is priced by #8172's `PriceFaceUpBody`
([entry](8172-a-face-down-permanent-is-turned-up-for-what-it-becomes.md)).
[Measurement](../bot-measurements/7975-a-turned-face-up-regrowth.md).
