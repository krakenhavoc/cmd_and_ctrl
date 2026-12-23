# Seven disputed positions settled (#6610, #6696, #6724, #6765, #6897, S75)

Owner decision, 2026-12-22. Five are relabelled **arguable**, as
[the first five were](6897-five-disputed-attack-windows-relabelled-arguable.md):
the label accepts the bot's move as well as the judge's.

| position | why it is arguable |
|---|---|
| `judged-90f1fdbc-931-s0` (Adeline) | The swing connects for 15 of heuristic3's 17, so it is not a kill. |
| `judged-a0f75f6e-1600-s2` (Incinerate) | It leaves heuristic1 on 2: value, not a kill. |
| `judged-5b100a3a-509-s0` (Harrow) | A later opponent end step casts the same Harrow and keeps more mana open until then. |
| `judged-fcb9299d-1260-s3` (Valakut Exploration) | Windgrace costs 7 with one tax; Exploration first leaves 6 mana. |
| `judged-9e8d50de-1264-s1` (Watcher of Hours) | The attack trades a card each for the bot and the leader against 6 damage to the leader. |

`judged-4ca5d1f8-1527-s1` (Valgavoth) was wrong and is turned round:
heuristic2 has protection from everything (Teferi's Protection), so the
"guaranteed" commander damage is prevented. It now accepts the attack at
heuristic3 and rejects the one at heuristic2.
`judged-93bbde3d-1553-s3` is dropped for its copy with today's view.

`judged-6574b032-1382-s1` keeps its label and stays a known miss. With
Aurelia blocking The Ur-Dragon, heuristic0 goes from 12 to 7, and Ziatora,
put in by the attack trigger, sacrifices Tiamat for 7 at the end step.
