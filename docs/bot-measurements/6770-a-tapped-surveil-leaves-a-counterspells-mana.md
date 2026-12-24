# A tapped surveil leaves a counterspell's mana (#6770, S75)

`Config.LaterCardFlowKeepsAnswer` (`later_answer.go`, described in
[bot.md](../bot.md)). In its own main phase the bot kept a counterspell's mana
from a mana sink, but a row with {T} in its cost is not a sink, so Tocasia's
Dig Site and Castle Vantress took that mana for one surveil or scry at the flat
+0.50. The end step before the bot's turn makes the same activation.
`TestLaterCardFlowKeepsACounterspellsMana` pins it.

It fixes no judged position. What the three open ones are:

- `judged-6900c381-1341-s3`: the bot counts four mana and Counterpoint costs
  five. The fifth is Millikin, which mills as a cost and so is not a mana
  ability (CR 605.1a). On a copy of the view where Millikin makes mana as a
  land does, the bot passes with the switch on ("hold up: 5 mana for
  Counterpoint (+0.54)") and still surveils with it off. The bot has no line
  that activates Millikin in response, so on the real view the hold would be
  for a card it does not cast.
- `judged-37aa4d4a-811-s3`: Skullclamp (+1.10) and Raise the Alarm (+0.10) are
  priced alone against Utter End's hold (+4.43). Four cards less the token are
  worth about +3.35 more, so the whole line would win. Nothing prices casting a
  clamp, making a creature for it and equipping in one turn. A clamp's draws do
  not count Teysa Karlov, and a card in hand does not carry its equip cost on
  the wire. That is #7619's subject.
- `judged-eac0a6d6-998-s3`: the bot casts Birds of Paradise and keeps the other
  three mana, mostly for Heroic Intervention (a 0.15 chance of a wipe of a board
  worth 18.90). The label rejects Birds, but Birds and either accepted
  three-drop together use exactly the four mana.

| measurement | seeds | games | result |
|---|---|---:|---|
| head to head against `heuristic-without:LaterCardFlowKeepsAnswer`, curated three tables | 1000–1003 | 24 | 12 / 12, every table 4 / 4 |
| arena, mkc-revenant-recon, mkc-deep-clue-sea, lcc-explorers-of-the-deep, mkc-blame-game, chairs swapped | 677000–677015 | 32 | 16 / 16 |
| strength suite, switch off then on | | 2751 | 2396, 2396; no pick changes |

The games cannot tell the change from noise. In the 32 arena games the decision
logs show no window where it fired.
