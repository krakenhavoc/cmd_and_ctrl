# A graveyard return with nothing in the graveyard (#7709, judged51)

judged51's round is in [7708](7708-life-gain-lock.md).

## The window

`judged-e37f6b36-659-s3`: table T5 (dsc-miracle-worker, otc-desert-bloom,
mkc-deep-clue-sea, lcc-ahoy-mateys), seed 7830506, round 4, the
dsc-miracle-worker seat's draw step. The bot drew Redress Fate ("Return all
artifact and enchantment cards from your graveyard to the battlefield",
miracle {3}{W}) with an empty graveyard. It said yes to the reveal (1.00
against 0.50) and then cast it for its miracle cost (`cast spell` +3.60
over passing). That tapped all four of its mana sources for a spell that
returned nothing, and lost the deck's late mass return.

The card declared only `Purpose{Answers: AnswerValue}`, so the cast took
the flat price whatever the graveyard held.

## The fix: Config.OwnReturnReadsGraveyard (`own_graveyard_return.go`)

- `game.Purpose.ReturnsOwnGraveyard`, a `SweepMatch`, says that the spell
  returns every card of that class from its controller's graveyard to the
  battlefield. It is allowed on the card only (`effects/purpose.go`), merges
  with `cmp.Or`, and is on the wire as `returns_own_graveyard` (and in
  `client/src/lib/protocol.ts`). Redress Fate declares
  `artifacts_and_enchantments` (`TestRedressFateDeclaresItsGraveyardReturn`).
  It extends #6923's `ReturnsGraveyardCreatures` and #6809's
  `LandsFromGraveyard` to a spell's return of its own graveyard. Other
  cards of that shape (Splendid Reclamation, Wake the Past) can declare it.
- With the switch on and no card of that class in the bot's graveyard
  (`sweepMatches`), the cast is priced at `emptyReturnValue` (−0.50), below
  passing, and the "Reveal … for its miracle cost …?" prompt for such a card
  in hand is answered no. With a card to return the price is unchanged.

`TestRedressFateIsNotCastIntoAnEmptyGraveyard` and
`TestRedressFateMiracleRevealDeclinedOnAnEmptyGraveyard` fail with the
switch off; `TestRedressFateStillCastWithAnArtifactToReturn` and the Sol
Ring half of the reveal test are the guards. The frozen position was
recorded before the declaration, so its card carries no return and it stays
in `known-misses/`; the unit tests hold the window.

| measurement | seeds | games | result |
|---|---|---:|---|
| `boteval strength --current heuristic --baseline heuristic-without:OwnReturnReadsGraveyard`, two chairs each, both seatings, rotated, lockstep, `GOMAXPROCS=3 --parallel 3` (#7387), on T5 and dsc-miracle-worker, blc-animated-army, mkc-revenant-recon, m3c-tricky-terrain | 7833000–7833015 | 64 | 32 / 64, 50.0% (38.1–61.9), Elo +0; pairs 0 / 0 / 32 split, an exact mirror; 0 stalls |
| `boteval strength --tables precon --seeds 4` against the pin, `GOMAXPROCS=3 --parallel 3`, develop `d8554028c` then this branch (with judged51-1) | 7832000–7832003 | 48 | 36 / 48 on both, 75.0% (61.2–85.1), Elo +191; pairs 12 / 0 / 12; all 48 the same winner, one (the dsc table, seed 7832000 swapped) a turn sooner |
| strength suite, judged51-1 then this branch | | 2684 | 2232 on both (pin 804); no position changes |

The first head to head died on #7690's panic (`feedsTheTable`) on the
miracle-worker table. The 64 games above were played by a measuring binary
of this branch with only that nil check added, the same binary on both
sides. The games can't tell the fix from noise. It is kept because it
removes a clearly wrong decision, with no regression.
