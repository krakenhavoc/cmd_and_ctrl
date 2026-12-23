# A card tax, life in a question and an Oblivion Ring on the stack (#6713, #6771, S75)

Three judged misses (#3615 rounds 11–12) and one lost-game window:

- **Mystic Remora's {4} (#6713).** The caster paid {4} in its own main
  phase so an opponent would not draw one card, twice
  (`judged-aca8c89e-1875-s1`, `judged-ebe19919-1252-s0`). With
  `Config.TaxManaPerCard` (2, `tax.go`), an opponent's tax whose source
  declares only draws (no token) is declined when it costs more than two
  mana a card. Rhystic Study's {1} is still paid, and a tax that would
  strand the turn plan is still weighed by ADR 0136's amendment first.
- **Ripples of Undeath at 4 life (#6713).** "Pay {1} and 3 life" carries
  only the {1} on the wire; the life rides the question. With
  `Config.ReadPromptLife` the question's "and N life" takes the
  Phyrexian life floor, so 3 life at 4 is declined
  (`judged-c9558cf3-1254-s3`) and at 30 paid.
- **Path to Exile at a permanent an Oblivion Ring trigger already takes
  (#6771, B 11026 R5).** `stack_doom.go` read spells and activations
  only. It now reads a triggered stack item's declared purpose from its
  source's triggered row (the row whose label the item's ends with, or
  the only one that declares targets or removal): a declared damage
  entry, or a plain pick of a row that declares `remove`. Oblivion
  Ring's trigger now declares `remove` by exile.

Both prices are off in `BaselineConfig` and as the arena's
`heuristic-nocardtax`. `TestARemoraTaxIsDeclinedAndAStudyTaxPaid`,
`TestRipplesOfUndeathsLifeIsRead` and
`TestNoPathAtAPermanentAnOblivionRingTriggerTakes` pin them;
`TestNoPongifyAtACreatureAshesToAshesTakes` pins #6771's other stack
window, which #6842's removal declaration on Ashes to Ashes already
fixed.

**Suite.** The three positions above pass; none newly misses.

| run | tables | seeds | games | result | deals won both seatings (this / other / split) |
|---|---|---|---:|---|---|
| head to head, `--baseline heuristic-nocardtax` | curated (A–C) | 1000–1015 | 96 | 48 / 48, 50.0% (40.2–59.8), Elo +0 | 0 / 0 / 48 |
| head to head, `--baseline heuristic-nocardtax` | wide (D, E) | 1000–1011 | 48 | 23 / 21, 4 draws, 52.3% (37.9–66.2), Elo +16 | 0 / 0 / 21, 3 with a draw |
| against the pin, this change | mixed M1–M8 | 1000–1007 | 128 | 73 / 55, 57.0% (48.4–65.3), Elo +49 | 15 / 6 / 43 |
| against the pin, develop `00859611a`, same deals | mixed M1–M8 | 1000–1007 | 128 | 70 / 58, 54.7% (46.1–63.0), Elo +33 | 13 / 7 / 44 |

The curated decks hold no Remora or Ripples, so the head to head there is
an exact mirror. Against the pin the change won three more games than
develop on the same deals, on M4 (izzet-spellslinger) and M5
(dimir-ninjas, azorius-counters), inside the interval; it is kept for the
judged decisions it fixes, with no regression in games or the suite (866
of 1021 on develop `bc05c8cfc` plus this change; develop passes 863).
