# The land on top of the library before the one in hand (#7989, S75)

`Config.LibraryTopLandFirst` (`land_library_top.go`). Under a permission
to play lands from the top of the library (Oracle of Mul Daya, Courser of
Kruphix), the top land is a card the bot gains by playing it. The hand land
stays for a later drop, and the next card is revealed, which may be a second
land for Oracle's extra drop. Both were priced at about `LandValue`, so the
hand land's tie-breaks chose. In bot75's games that cost a card in three of
five windows (`jund-landfall`). Seed 7507301 turn 4 played Blood Crypt
tapped over Oracle's Swamp with no mana left to spend. Seed 7507401 turn 7
played Woodland Cemetery over Courser's Sulfurous Springs.

With the switch, a land offered from the library is priced 0.05 above the
best land in hand, when every other land on offer is in the hand and the
hand land leads by a tie-break (`libraryTopGap`, 0.80) and not by a payout.
A land from a zone it lapses from (Valakut Exploration's exile) keeps its
place. With one drop left, a hand land that enters untapped and buys a play
the top land doesn't buy still goes first. With two drops left, both lands
are played this turn, so the top one goes first. Off in `BaselineConfig`;
`heuristic-without:LibraryTopLandFirst` seats today's heuristic without it.
[Measurement](../bot-measurements/7989-the-land-on-top-of-the-library-first.md).
