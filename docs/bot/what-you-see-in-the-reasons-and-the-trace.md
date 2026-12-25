# What you see in the reasons and the trace

The decision's reason names what the plan did:

| Reason | Meaning |
|---|---|
| `plan: Arcane Signet → Ornithopter of Paradise (+2.76)` | The plan, in cast order, and its value. The first name is the move made now. |
| `plan: Harmonize → Harrow at the end step (+…)` | A held member is named "at the end step". Held members come last, so if the first name is held, every member is, and the bot passes. |
| `plan: held for the end step before my turn: Harrow (+…)` | A lone instant that a plan held earlier this turn, held again. The bot passes. |
| `two turns: Explosive Vegetation now, then Arcane Signet → Tatyova, Benthic Druid (+6.19) over Oracle of Mul Daya now, then Explosive Vegetation (+5.36)` | The two-turn comparison: the line taken, then the line it beat. Each total counts next turn at the discount. |
| `cast idle mana source, leftover mana (+0.00)` | The idle late rock. |
| `tax: keep the mana for Ornithopter of Paradise (+1.96) over a card for its owner (−0.90)` | A tax declined to keep the plan's next spell ("a token" for a Smothering Tithe). `tax: pay it; …` is the other way round. |
| `hold up: 3 mana for Teferi's Protection (+9.70) over plan: Puresteel Paladin → Hammer of Nazahn (+4.80), Puresteel Paladin first` | Mana kept open for an instant ([Mana held up for an instant](6596-mana-held-up-for-an-instant.md)): the reserve and its value, the decision it replaced, and the cast made first with what is left. With no cast named the bot passes. |

Each move's own price in `Rank` is unchanged, so the candidate list in
[Show bot reasoning](../bot.md#show-bot-reasoning) and the decision log reads as
it always did. A window that chose a plan also has `trace.plan`: the
members in cast order, each with `index` and `label`, and `held: true`
on a held instant ([Decision log](../bot.md#decision-log)).
