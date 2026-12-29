# A modal bullet's purpose orders its targets, and extra bullets bought with mana count (#9799, #9800, #9812)

bot281 (round 11, A, #3615) audited modal spells: choose one, choose two,
escalate, entwine and Spree. There are three switches, each off as
`heuristic-without:<Switch>`.

| switch | issue | what it does |
|---|---|---|
| `HelpfulModesOrderOwnFirst` | #9799 | A modal cast's clause whose bullet only gives its player something (tokens, draws at least as many as its discards, life, an extra turn) puts the bot's own seat first in `TargetOrder` (`target_order.go`), as #7854 does for a clause declared `Beneficial`. |
| `ModeDamageOrdersKills` | #9800 | A modal cast's fixed-damage bullet puts an opponent's creature the damage kills ahead of the faces, by board value, and an opponent whose face it kills ahead of those (`mode_damage_order.go`). |
| `ModeProxyByManaPaid` | #9812 | A modal instant or sorcery cast of two or more bullets on the mana-value proxy gets `SpellPerMana` for each point it pays over its printed mana value (`mode_paid_proxy.go`), as #8613 prices a counter by the mana it pays. |

The enumerator tells the order what each chosen bullet declares
(`legal.TargetCandidate.Helps` and `.Damage`, `legal/mode_step_facts.go`). The
catalog declares those amounts on the bullet's purpose (`TargetPurpose`), and
seldom declares the clause `Beneficial`. Which moves are legal is unchanged:
only which of them survive `MaxExpansionPerSource`. A modal cast gets about two
offers per selection of bullets, built from each clause's first candidates, and
players come first, by threat.

## What the games showed

Two four-seat tables, 8 rotated lockstep games each, decision log `all`:
table A is `m3c-eldrazi-incursion, blc-family-matters, m3c-creative-energy,
otc-quick-draw`, and table B is `mkc-revenant-recon, dsc-death-toll,
m3c-tricky-terrain, m3c-graveyard-overdrive`. Develop `b0e0ebc8f` against the
branch, on the same seeds 1–8.

| | develop | branch |
|---|---:|---:|
| offers of a "Target player creates / draws" bullet (Prismari Command), at the bot | 0 of 360 | 331 of 396 |
| casts that gave an opponent the Treasure or the loot | 2 | 0 |
| windows with a modal "deals N damage to any target" bullet that offer it at an opponent's creature | 0 of 44 | 34 of 47 |
| casts of that bullet at a face with an opponent's creature it kills on the board | 3 | 1 |

Table A seed 8, turn 6: on develop the bot cast Prismari Command with the
Treasure for heuristic2 and destroyed Oblivion Stone. Table B seed 2, turn 6:
Kolaghan's Command's 2 damage was offered only at faces, beside three Elvish
Mystics. On the branch the kill bullets are offered and priced (+2.41, +3.19),
and the bot still takes "discard + destroy a Clue" (+3.68). How the bullets are
priced against each other is outside these switches.

No arena deck holds an entwine or escalate card, and the one Spree card (Three
Steps Ahead, `azorius-counters`) declares a priced purpose on each bullet. So
`ModeProxyByManaPaid` is shown on the real engine instead:
`TestPromiseOfPowerEntwinesWithTheManaUp`. With nine Swamps, Promise of Power
entwined priced 1.80 on develop, the same as each bullet alone, and the tie cast
"draw five". On the branch it prices 4.20 and is cast entwined.

## Strength and pressure

- **Head to head** (`boteval strength --current heuristic --baseline
  heuristic-without:HelpfulModesOrderOwnFirst+ModeDamageOrdersKills`, tables A
  and B, `--seeds 12`): 25 of 48, 52.1% (Wilson 38.3–65.5%), Elo +14. Same
  policy won both seatings of a deal: 1 (the switches on), and 23 splits.
- **Against the pin** (`boteval strength --seeds 8`, curated, pin
  `7f9090ce8b6f`): the branch and develop `b0e0ebc8f` both win 30 of 48, 62.5%
  (Wilson 48.4–74.8%), Elo +89, with 7 to 1 deals won in both seatings. The
  curated decks reach none of the three switches. Suite: 2794 of 2983 on both,
  0 new misses.
- **Pressure** (`--pressure`, the same 16 games as above). Attackers aimed at
  their own Threat leader: table A 61% on develop and 60% on the branch, table B
  57% on both. Dogpiles: 0 of 31 and 0 of 23 on both. Removals per seat-game on
  table A went from 6.63 to 9.63 in total (Prismari Command's kills). Table B
  played the same 8 games.

`TestPrismariCommandOffersTheTreasureToItsCaster`,
`TestPrismariCommandOffersItsDamageAtACreatureItKills` and their guards
(`botarena/helpful_mode_targets_test.go`) rebuild the windows on the real
engine. `TestModeStepFacts` (`legal`) holds what each bullet tells the order.
