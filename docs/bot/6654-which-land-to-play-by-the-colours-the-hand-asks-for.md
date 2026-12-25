# Which land to play by the colours the hand asks for (#6654, S75)

`Config.LandDropColours` (`land_order.go`, on; off in `BaselineConfig`
and the arena's `heuristic-nolandcolours`) breaks the tie between land
drops that the sequencing prices above leave equal. Before it the move
order chose: a Mountain into a hand of green spells, Rogue's Passage
over a Forest, Treasure Vault over an Island, Silent Clearing over
Scrubland. Each land gets `landDropColourFit`, #2677's `landColorFit`
read for a land the bot plays: for each colour its repeatable mana rows
make, the pips the hand and the commander ask for in it (at most 3) over
one plus the bot's sources of that colour already, and 0.1 for a colour
nothing asks for. A land with no mana row whose ability row fetches a
land (Evolving Wilds, Prismatic Vista) is worth its best single colour.
The sum is scaled by 0.05 and capped at 0.20, so it stays under the
+0.25 sequencing prices of #4317 and #6625, and a land whose every
coloured row costs life (`life_cost`: Silent Clearing, Mana Confluence)
gives up 0.03. A bounce land held back for the turn's casts keeps its
place. A fastland's "enters tapped unless you control two or fewer other
lands" is stamped on its replacement
(`effects.EntersTappedUnlessOtherLandsAtMost`, metadata the replacement
never executes) and crosses as `land_entry_other_lands_at_most: 2` with
no `land_entry`. Under the same switch the bot reads it by its own land
count (`landEntry`): untapped with two or fewer other lands, tapped after,
in every land-entry price. A fastland that still enters untapped also
gets +0.05 (`fastlandWhileUntapped`), so it is played before a land that
enters untapped whenever it is played: Spirebluff Canal before Command
Tower, an Island or a Snarl.

`land_entry: pay_life` is projected for a land whose only own
replacement is "you may pay N life; if you don't, it enters tapped"
(`game.Purpose.LandEntry`, the shocklands).

Checklands and slowlands (#6775, `Config.CheckLandEntry`, on; off in
`BaselineConfig` and the arena's `heuristic-nocheckland`) are stamped the
same way: a checkland's or a Castle's "enters tapped unless you control
an Island or a Swamp" by `effects.SelfEntersTappedUnlessLandTyped`,
crossing as `land_entry_unless_land_types: "Island Swamp"`, and a
slowland's "unless you control two or more other lands" by
`effects.EntersTappedUnlessOtherLandsAtLeast`, crossing as
`land_entry_other_lands_at_least: 2`. `landEntry` reads them against
the bot's board: untapped while it controls a land whose type line names
one of the types (a shockland or a Triome counts), or two other lands.
Before, both crossed with no entry, so the colour tie-break preferred
them as untapped duals: Deserted Beach went in tapped on turn 1 over the
Island that cast Sol Ring, and Drowned Catacomb over the Island that cast
the commander. On a turn whose mana buys nothing they are now the idle
tapland (#6625).

Battle lands (#6765, `Config.BattleLandEntry`, on; off in
`BaselineConfig` and, with `LandSpellNeedsTarget`, the arena's
`heuristic-nolandfacts`) are the third shape: Prairie Stream's "enters
tapped unless you control two or more basic lands" is stamped by
`effects.SelfEntersTappedUnlessTwoOrMoreBasics` and crosses as
`land_entry_basics_at_least: 2`. `landEntry` counts the bot's basics
(a type line carrying Basic). Before, it crossed with no entry, and in
round 11's `judged-d5b862da-874-s0` Prairie Stream went in tapped
beside one basic over the Island that cast Arthur, Marigold Knight.

A spell with no target buys the land drop nothing (#6625,
`Config.LandSpellNeedsTarget`, on; off in `BaselineConfig` and
`heuristic-nolandfacts`). `landUnlocksSpell` and the spend search
(`spendCandidates`) leave out a hand spell whose target clause of at
least one target has an empty legal set, as the server stamps it for
the bot's seat (CR 601.2c). In `judged-199558c5-157-s2` the Swamp went
in over Bojuka Bog on turn 2 for an Infernal Grasp with no creature on
the table, and the Bog cost turn 3's mana. A counterspell's
(`target_mode: stack_spell`) empty stack is not read that way: it is
held up for a spell to come, and a clause counted by X is not read.

A shockland that buys no more than the untapped land beside it waits
(#6765, `Config.PainlessLandBeforeShock`, `land_shock_life.go`, on; off in
`BaselineConfig`). A shockland can enter untapped, so it was no slow land
to go before, and its second colour won the tie: in
`judged-f2bf9f24-564-s2` Overgrown Tomb paid 2 life for the seventh mana
of Omnath, Locus of Rage that a Forest makes free. When the shockland's
mana, its life paid, casts more mana value this turn, it keeps its place,
and so it does when the other land adds only one mana value to the turn:
tapped now, it saves the 2 life later (`judged-085b122c-46-s2`).

A tapped land weighed over two turns (#6765, `Config.LandDropTwoTurns`,
`land_two_turns.go`, on; off in `BaselineConfig` and the arena's
`heuristic-landoneturn`). A tapped land in hand costs one mana on
whichever turn it is played, so it goes on the turn where that mana buys
least. The tapped land is played now, over an untapped land that buys a
play, when the tapped land now and the untapped one next turn spend as
much mana value over the two turns as the other order and cast the
commander a turn earlier. The other order plays another untapped land
from hand next turn, or the tapped one when there is none. A larger
two-turn spend alone does not count: with no draw in the search it
undervalues this turn's cast, and #6776's one-drop on turn 1 would wait
for a two-drop on turn 2. The spend search is `land_spend.go`'s,
with next turn's hand less the cards cast now, every permanent the bot
controls untapped, and no draw. Below `DangerLife` this turn's mana is
never put off. In `judged-9148a977-243-s1`, Myriad Landscape on turn 2
casts Mother of Runes and puts Adeline on curve on turn 3 (1 + 3), where
the Plains casts Ajani's Pridemate and leaves Adeline a turn late (2 + 2).
In `judged-be9d728a-548-s0`, Goldmire Bridge casts Clavileño now and
keeps both Swamps for later turns (3 + 4, against 4 + 3). Both give up one
mana of this turn's casts, which is all a tapped land costs, and with
`Config.LandTwoTurnsOneMana` (on; off in `BaselineConfig`) an order that
gives up more is refused: `judged-f2bf9f24-564-s2`'s Forest casts Omnath
now and Lord Windgrace next turn (7 + 5), where Overgrown Tomb tapped
casts them the other way round (5 + 7). Without a
commander the untapped land still goes first, so
`judged-1109f082-418-s1`'s Mountain still casts Storm-Kiln Artist and
Chain Lightning.

With `Config.LandTwoTurnsMore` (#6765) the tapped land may also spend more
over the two turns, when it still spends mana this turn: in
`judged-8a4c6df8-560-s1` Temple of Enlightenment now leaves three open and
casts Dragonlord Ojutai next turn.

**Which land, continued** (#6765, `land_choice.go`; off in
`BaselineConfig`, and with `LandTwoTurnsMore` in the arena's
`heuristic-oldlandchoice`):

- `LandDropXSinks`: a mana that raises the X of an X ability on offer,
  priced above passing, is a play the untapped land buys. Hydra
  Broodmaster's {X}{X}{G} at four mana is X=1, and at five X=2.
- `LandDropUnlockFirst`: with only untapped lands from hand on offer, one
  that buys a play goes before one that buys none. With a tapland, a
  shockland or a land from another zone on offer, the tempo rules decide.
- `LandDropSubtypePays`: a land with the subtype a landfall row on the
  bot's battlefield asks for adds that row's payout and 0.25, so Titania,
  Nature's Force's Forest goes before an idle tapland.
- `IdleBounceLand`: a bounce land that can return a tapped land goes now
  (+0.25) when no untapped land on offer buys a play.
- `LandDropSpareAbility`: from `RampWantCap` sources, with nothing in hand
  short of mana, a land with an activated ability gets 0.025. That beats
  another basic of a covered colour, not a dual.

**A land discarded instead of played** (#6765,
`Config.DiscardLandBeforeDrop`, `discard_land_first.go`; off in
`BaselineConfig` and `heuristic-landbeforediscard`). The land drop
outranks every loyalty ability, so Lord Windgrace's +2 came after the last
land had left the hand. When the decision is the land drop, a loyalty
ability that adds loyalty, costs no mana, discards one card and draws goes
first if the card the bot would discard is a land that a permanent of the bot's
plays from the graveyard (Icetill Explorer; for Titania, a Forest), so the
drop is kept. Such a land is also priced as the cheapest discard
(`replayedLandKeep`), or the bot would throw a spell away. A land the bot
does not need at all is `Config.LandLootBeforeDrop`'s (#7652). In every
other hand the land is played first
(`TestALandTheBotWantsIsPlayedNotDiscarded`).
