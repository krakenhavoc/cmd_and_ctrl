# The land drop priced against the turn's mana (#6625, S75)

`Config.LandDropByTurnMana` (`land_tempo.go`, on; off in
`BaselineConfig` and the arena's `heuristic-nolandtempo`) adds two cases
#4317 left:

- **A land that gives no mana this turn goes first when the untapped
  one buys nothing.** Such a land is one with `land_entry: tapped`, a
  shockland (`land_entry: pay_life`, whose life the bot declines when the
  mana would go unused), or a land with no mana ability whose only row
  fetches a land tapped (an ability row whose `lands` exceeds its
  `lands_untapped`: Evolving Wilds, Terramorphic Expanse). It gets +0.25
  over an untapped land on offer that unlocks no spell in hand and not
  the commander (tax included). Played now it is untapped next turn,
  and the untapped land still gives its mana the turn it is played.
  Prismatic Vista fetches untapped, so it is not one.
- **A bounce land waits for the casts.** While every land the bot
  controls is untapped and a spell with a mana cost is on offer, a
  bounce land drops to 0.25 over passing: below an ordinary cast, so
  the turn's rock or ramp spell is cast first and the bounce land then
  returns a tapped land.

The commander now counts for #4317's untapped-land preference as well:
an untapped land that makes the commander castable this turn beats a
tapland.

`Config.IdleTaplandBeforeShock` (#6776, on; off in `BaselineConfig` and
the arena's `heuristic-shockfirst`) treats a shockland as the untapped
land a tapland goes before. On such a turn a land that only ever enters
tapped (or a fetch that finds a tapped land) gets +0.25 over a shockland
whose mana buys nothing, plus `taplandOverShock` (0.25) so the colour
tie-break (capped at 0.20) cannot put the shockland first. The
shockland waits for a turn it can enter untapped for its life. Before
this, Hallowed Fountain went in tapped on turn 1 beside Bojuka Bog, and
the Bog entered tapped on turn 2 as well.

`Config.LandDropBySpend` (#6765, `land_spend.go`, on; off in
`BaselineConfig` and the arena's `heuristic-landspendoff`) prices a land
drop by the castable plays it leaves this turn, not one spell at a time:

- **More castable together.** An untapped land "buys a play" when it
  makes a hand or commander spell payable that was not (as before), or
  when the most total mana value castable together from hand and command
  zone (ordinary printed costs, each paid out of what the ones before it
  left, at most ten cards) is higher with it than without. At 5 life with
  Quartzwood Crasher and two three-drops, a Forest pays for all three and
  Temple of Triumph for the Crasher alone.
- **Idle only when every untapped land is idle.** A tapland gets the idle
  turn's +0.25 only when no untapped land on offer buys a play. Before, a
  Forest that cast nothing made Wooded Ridgeline "free" while the Mountain
  beside it cast Grumgully.
- **A fetch that finds a tapped land is the slow land.** An untapped land
  that buys a play gets +0.25 over Terramorphic Expanse or Evolving Wilds
  as it does over a tapland: on turn 2 the Swamp casts Mind Stone, and the
  fetch leaves one mana. A shockland is not one: it can enter untapped.
