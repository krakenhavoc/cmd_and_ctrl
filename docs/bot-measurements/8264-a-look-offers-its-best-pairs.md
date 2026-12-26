# #8264: a two-card look offers the bot its best pairs

**What changed.** A look that takes two of seven (Dig Through Time) has 21
pairs, and legal offered the first 12 in reveal order (`MaxExpansionPerSource`),
so the pair the bot prices highest could be cut. legal now walks a
`choose_cards` over the seat's own library in the order of the `OrderSearch`
hook, as #8154 does for a search, and the heuristic scores such a look's cards
by the price of taking each alone. A draw spell taken from a look into hand is
also charged for the life its draws cost while an opponent's per-draw punisher
is out (Sheoldred, the Apocalypse).

**Switches.** `LookOrderByPick` and `LookPickDrawPunish`; off with
`heuristic-without:LookOrderByPick+LookPickDrawPunish`.

**Games.** Two chairs a side, lockstep, rotation, each deal played twice with the chairs swapped, no stalls.

| table | seeds | games | wins | share (95% Wilson) | same policy won both seatings |
|---|---|---:|---:|---|---:|
| esper-control, azorius-counters, izzet-spellslinger, dimir-ninjas | 8264000 to 8264015 | 32 | 16 | 50.0% (33.6% to 66.4%) | 0 of 16 |

Against the switches off. `boteval strength --seeds 8` against `heuristic-pinned`
(curated, seeds 1000 to 1007): 29 of 48, 60.4% (46.3% to 73.0%), which is
develop's lead over the pin, not this change's.

**Suite.** 2696 of 2901 on develop `0d46e8755` and on this branch, no new misses.
The suite's frozen views carry their 12 captured moves, so it cannot show the
cut.

**Positions.** `TestLookOffersTheBotsBestPair8264` rebuilds the two #7623 windows
with all 21 pairs, and with the 12 pairs a ranked pool gives. With the switch,
the bot's pick out of the 12 is its pick out of all 21; with reveal order it is
not. `TestLookChargesTreasureCruiseUnderSheoldred8264`: offered all 21 at 7 life
under Sheoldred, the bot took Treasure Cruise with Rapid Hybridization (the
judge's reject) and with `LookPickDrawPunish` does not.

**What the games cannot show.** Any gain: every deal split between its two
seatings. **Known limits.** Offered their best pairs, both windows take a pair
their label does not accept, though neither is a rejected one:

- `judged-85ef7b58-1866-s3` takes Thousand-Year Storm with Rapid Hybridization
  (Storm 3.61 against Negate 2.01). With eight mana the Storm is cast next turn
  beside Veyran and Storm-Kiln Artist; the judge accepted Negate or Sol Ring.
- `judged-8faad35d-1174-s1` takes Pongify with Thousand-Year Storm (Pongify 2.76
  against Thermo-Alchemist 1.26), priced by the Goreclaw or Yawgmoth it answers;
  the judge preferred Thermo-Alchemist beside Veyran.

Both pass as frozen. Both are pricing questions, not the cut.

**Why it is kept.** It removes a clearly wrong decision (the Cruise at 7 life),
gives the bot the pair it would choose from the whole look, and changes nothing
measured.
