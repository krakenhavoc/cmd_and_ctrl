# A sacrifice costs the mana it grants (#9899, S75)

Ring of Unity grants every artifact its controller has "{T}: Add {C}{C}." Each granted
row names its grantor (`ManaAbilityView.GrantedBy`, ADR 0093 Decision 8), but a
sacrifice priced the Ring by its own {C}{C} alone. In seed 2930701, turn 11, Deadly
Dispute priced sacrificing the Ring and sacrificing Arcane Signet at +1.20 each.

With `Config.SacrificeReadsGrantedMana` (`granted_mana.go`):

- A sacrifice is charged `Weights.ManaPerExtra` for each mana a turn the bot's other
  permanents lose with the rows it grants. With two Signets out, the Ring costs two mana
  more than either Signet.
- The spare-rock test (`spare_mana.go`, `wanted_rock.go`) leaves those rows out of the
  mana the bot still has after the sacrifice.

The cast half of #9899, pricing the Ring in hand by the mana it would grant, is not
done: the hand view declares no grant.

`heuristic-without:SacrificeReadsGrantedMana` turns it off; `BaselineConfig` leaves it off.
[Measurement](../bot-measurements/9899-a-sacrifice-costs-the-mana-it-grants.md).
