package botarena

import "github.com/krakenhavoc/cmd_and_ctrl/server/internal/aiseat/tiers"

// variants_copy_and_kill.go names the arena variants of #7256, #7316 and #6719. They
// have a file of their own because every bot change adds its names at the same
// place in arena.go, and two in flight conflict there.

// VariantCopyAsRemoval prices a pick a token copies among other players'
// permanents (Venser, Fervent Forger) as if it removed the permanent, as
// before #7256's Config.PriceOpposingCopyPicks, seated as
// `heuristic-copyasremoval`.
const VariantCopyAsRemoval = "copyasremoval"

// CopyAsRemovalContestant is an arena name only.
const CopyAsRemovalContestant = string(tiers.Heuristic) + "-" + VariantCopyAsRemoval

// VariantCommanderKillCap prices an opposing commander that the bot's
// combat damage division kills at a removal target's cap, as before
// #7316's Config.CommanderKillByRecast, seated as
// `heuristic-commanderkillcap`.
const VariantCommanderKillCap = "commanderkillcap"

// CommanderKillCapContestant is an arena name only.
const CommanderKillCapContestant = string(tiers.Heuristic) + "-" + VariantCommanderKillCap

// VariantCommanderPickCap prices an opposing commander that the bot's own
// trigger targets at a removal spell's cap, as before #6719's
// Config.CommanderPickByRecast, seated as `heuristic-commanderpickcap`.
const VariantCommanderPickCap = "commanderpickcap"

// CommanderPickCapContestant is an arena name only.
const CommanderPickCapContestant = string(tiers.Heuristic) + "-" + VariantCommanderPickCap
