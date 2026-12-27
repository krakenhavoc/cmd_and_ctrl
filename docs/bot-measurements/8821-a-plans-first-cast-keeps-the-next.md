# A turn plan's first cast keeps the next one castable (#8821, S75)

`Config.PlanCastKeepsNext` (`heuristic/plan_keep.go`, `aiseat/plan_keep.go`; the
switch is in `config_mana.go`; off = `heuristic-without:PlanCastKeepsNext`). On in
`DefaultConfig`, off in `BaselineConfig`.

| run | result |
|---|---|
| seed 12810301, turn 9, switch off | Kinjalli's Sunwing, then Mavren Fein; Wayta stranded, as reported |
| the same, switch on | Kinjalli's Sunwing, then Wayta |
| `boteval strength --no-games`, develop `bbb1c249c` | 2762 / 2956 |
| the same, branch | 2762 / 2956, identical report |
| `strength --no-suite --tables precon --seeds 4 --seed 8821000`, on against off | 23 / 48, 47.9% (95% CI 34.5%–61.7%); 21 of 24 deals split, 3 won by one side (on 1, off 2) |

The games show no difference either way, and 48 could not show a small one. The
reason to keep it is the payment itself.

**How often.** Eight more games (the `otc` and `lcc` precon tables, seeds
8821300–303 and 8821100–103, decision log `all`) held 110 plans of two or more
casts. The new prices were made for 23: whenever the offered locks do not pay
the later members on their own, so most of those payments would have been fine
anyway. In 19 the plan's next member was cast that turn. In two of the other
four it was still castable and the bot chose another spell. In one the bot
answered its own first cast with Prismari Command. In the last, all seven lands
had to pay for Avenger of Zendikar, and no payment could keep Skullclamp's {1}.

The suite asks for a choice of move, not its payment, so it cannot see this
change. `aiseat/plan_keep_test.go` plays seed 12810301's hand, lands and
commander through the real runner, enumerator and auto-tapper with the switch
on and off. `heuristic/plan_keep_internal_test.go` covers a held member, a rock's
own mana, and a member that cannot fit.
