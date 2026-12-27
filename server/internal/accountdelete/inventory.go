package accountdelete

// Treatment is what account deletion does to a column.
type Treatment string

const (
	// Deleted: the row is removed (or, for a column of a row that stays,
	// the value is set to NULL).
	Deleted Treatment = "deleted"
	// Anonymised: the row stays and the value is replaced by
	// DeletedPlayerName or by a pointer to the tombstone.
	Anonymised Treatment = "anonymised"
	// Kept: the value stays, because it is part of other people's game
	// record or names no one. Note says which.
	Kept Treatment = "kept"
	// NotPersonal: the column holds nothing about a person.
	NotPersonal Treatment = "not personal"
)

// Entry is one column of the schema and what deletion does to it.
type Entry struct {
	Table     string
	Column    string
	Treatment Treatment
	// Note is why, in a sentence. Required for Kept and Anonymised.
	Note string
}

func cols(table string, t Treatment, note string, names ...string) []Entry {
	out := make([]Entry, 0, len(names))
	for _, n := range names {
		out = append(out, Entry{Table: table, Column: n, Treatment: t, Note: note})
	}
	return out
}

func join(parts ...[]Entry) []Entry {
	var out []Entry
	for _, p := range parts {
		out = append(out, p...)
	}
	return out
}

// Inventory is the schema, column by column, and what deletion does to
// each. It is the maintenance rule of ADR 0149 made executable:
// TestInventoryCoversTheSchema fails when a migration adds a table or
// column missing from it, and TestDeleteTreatsEveryInventoriedColumn
// checks the Deleted and Anonymised entries against a seeded account.
//
// Adding a migration that stores anything about a person? Add its
// columns here with a treatment, make Delete honour it, and update the
// privacy page (client/src/routes/Privacy.svelte) in the same change.
var Inventory = join(
	cols("schema_migrations", NotPersonal, "", "version", "name", "applied_at"),

	cols("games", Kept, "the table and its clock are part of the record the other players keep",
		"id", "state", "created_at", "started_at", "ended_at", "archived_at", "winner_seat", "outcome", "host_player_id"),
	cols("games", Anonymised, "the person's name in a table's name becomes \"Deleted player\" (#8242)",
		"name"),
	cols("games", Anonymised, "points at the tombstone, which carries no identity",
		"created_by"),
	cols("games", Deleted, "set to NULL when it was the deleted person's Discord id",
		"host_discord_id"),
	cols("games", NotPersonal, "the table's choice of a Discord voice room and the room's channel id (ADR 0159); neither names a person",
		"voice_room", "voice_channel_id"),
	cols("games", NotPersonal, "the table's choice of the Discord #lfg board and its post's message id (ADR 0161); neither names a person",
		"lfg", "lfg_message_id"),
	cols("games", NotPersonal, "the host's \"Friends of the players can join\" and \"can watch\" (ADR 0213 §8, migration 0046); neither names a person",
		"friends_join", "friends_watch"),
	cols("games", NotPersonal, "the host's choice of a results post in the Discord #game-results channel (ADR 0174); the column names no one. The post itself is in Discord, outside this database (see the privacy notice)",
		"results"),
	cols("games", NotPersonal, "the Discord Scheduled Event a scheduled table made, kept on its table after the doors open (ADR 0215 §4); an id in the community server that names no one",
		"discord_event_id"),
	cols("games", NotPersonal, "when the table was last used and why the server closed it for being idle (ADR 0211); neither names a person",
		"last_active_at", "closed_reason"),

	cols("seats", Kept, "the seat keeps its place in the game",
		"game_id", "seat", "player_id", "bot_tier", "agent_client", "deck_name"),
	cols("seats", Anonymised, "the seat's name becomes \"Deleted player\"",
		"guest_name"),
	cols("seats", Anonymised, "points at the tombstone, which carries no identity",
		"user_id"),
	cols("seats", Deleted, "set to NULL when the deck is deleted",
		"deck_id", "pending_discord_id"),
	cols("seats", Anonymised, "a bot seat that ran on the person's own model key (ADR 0182) points at the tombstone, which carries no identity and no key; restored, it plays the heuristic",
		"bot_key_user_id"),
	cols("seats", Kept, "the model id an own-key bot seat asked for names no one",
		"bot_key_model"),
	cols("seats", NotPersonal, "the bot tier standing in for an away player and when it took the seat (ADR 0177); neither names a person",
		"stand_in", "stand_in_since"),

	cols("invites", NotPersonal, "an invite token hash and its clock",
		"token_hash", "game_id", "kind", "created_at", "expires_at", "revoked_at"),
	cols("invites", Anonymised, "points at the tombstone, which carries no identity",
		"created_by"),

	cols("users", Kept, "the tombstone keeps its id and creation time so other tables stay consistent",
		"id", "created_at", "deleted_at"),
	cols("users", Anonymised, "replaced by \"Deleted player\" / NULL / now",
		"display_name", "avatar_url", "last_seen_at", "last_deck", "playmat_id", "playmat_wash", "admin_mode_at",
		"access_checked_at", "access_result"),
	cols("users", Kept, "the revocation watermark must outlive the deletion, or a token issued before it works again after a restart",
		"sessions_invalid_before"),

	cols("identities", Deleted, "the whole row, including the encrypted refresh token",
		"provider", "subject", "user_id", "display_name", "avatar_hash", "refresh_token", "scopes", "linked_at", "refreshed_at"),
	cols("identities", Deleted, "the encrypted Linked Roles grant (ADR 0163 §4), with the row; the server first asks Discord to empty the connection, best effort",
		"role_connection_token"),

	cols("decks", Deleted, "every deck the person saved",
		"id", "owner_id", "name", "source_format", "source_text", "commanders", "card_count", "created_at", "updated_at", "source_url", "power_level", "format"),

	cols("deck_requests", NotPersonal, "which GitHub issue tracks a deck; no requester",
		"deck_key", "issue_number", "issue_url", "created_at"),
	cols("deck_request_asks", Deleted, "the person's rows, keyed by their Discord id",
		"requester"),
	cols("deck_request_asks", NotPersonal, "which deck was asked about, and when",
		"deck_key", "at"),
	cols("deck_request_cards", NotPersonal, "which cards a deck's GitHub issue lists (migration 0028, #4135): a deck key, a card and an issue number. The requester is not here; it is in deck_request_asks, which is deleted. Like deck_requests, the rows describe a deck's public issue and are kept",
		"deck_key", "card_key", "card_name", "issue_number"),

	cols("user_settings", Deleted, "the person's synced settings",
		"user_id", "version", "revision", "body", "updated_at"),
	cols("table_setups", Deleted, "the person's last table setup",
		"user_id", "body", "game_id", "updated_at"),
	cols("notification_prefs", Deleted, "the person's Discord DM notification switches and when Discord last refused one (ADR 0162; the Scheduled games switch, ADR 0215 §9; Friend requests and invites, ADR 0213 §8, migration 0046)",
		"user_id", "turn", "table_ready", "table_filled", "scheduled", "friends", "dm_failed_at", "updated_at"),
	cols("stats_prefs", Deleted, "the person's advanced-stats switch and whether they or an admin set it, the SHA-256 of their stats share link and when they made it (ADR 0217 §6, never the token itself), and pod sharing, which slice 7 fills in; the share link stops working in the same transaction",
		"user_id", "advanced", "advanced_set_by", "share_pods", "share_link_hash", "share_link_at", "updated_at"),
	cols("stats_settings", NotPersonal, "the server's advanced-stats default, set by an admin (ADR 0217 owner answer 1); one row, about no one",
		"id", "advanced_default", "updated_at"),
	cols("model_keys", Deleted, "the person's own model key for their AI seats (ADR 0182): the sealed key, its last four characters, the provider, address, model, limits, counts, dates and last error",
		"user_id", "provider", "base_url", "model", "sealed_key", "last4", "games_per_day", "calls_per_game",
		"day", "day_games", "created_at", "updated_at", "last_used_at", "last_error", "last_error_at"),
	// ADR 0213 §10 (slice 3, migration 0032): friends and blocks. Every
	// row names the person on one side or the other, and goes whichever
	// side they are on.
	cols("friendships", Deleted, "every friendship the person is in, on either side (ADR 0213 §2)",
		"user_a", "user_b", "created_at"),
	cols("friend_requests", Deleted, "every friend request the person sent or was sent, and whether the receiver ignored it (ADR 0213 §2)",
		"from_user", "to_user", "created_at", "ignored_at"),
	cols("user_blocks", Deleted, "every block the person made, and every block made against them (ADR 0213 §3)",
		"user_id", "blocked_user_id", "created_at"),
	cols("friend_codes", Deleted, "the fingerprint of the person's friend link (never the link) and when they made it (ADR 0213 slice 7, migration 0048); the link stops working in the same transaction",
		"user_id", "code_hash", "created_at"),
	cols("social_prefs", Deleted, "the person's social settings: who sees what they are doing, who can send them friend requests (ADR 0213 §5), and whether their Discord status is shown (§7, migration 0047)",
		"user_id", "presence", "requests", "discord_status", "updated_at"),
	// ADR 0220 §12 (slice 2, migration 0033): pods. The pod belongs to
	// the group, like a table name; the person's place in it goes.
	cols("pods", Kept, "a pod belongs to its members, like a table name: its id, name, invite link hash and dates stay while anyone is in it, and it is deleted with its last member",
		"id", "name", "invite_hash", "invite_expires_at", "created_at", "updated_at"),
	cols("pods", Deleted, "a pod the person owns passes to the member who joined first, or is deleted with its members and invites if they were the last (ADR 0220 §2)",
		"owner_id"),
	cols("pod_members", Deleted, "every pod the person is in, and when they joined",
		"pod_id", "user_id", "joined_at"),
	cols("pod_invites", Deleted, "every pod invite the person was sent or sent, and whether they declined one",
		"pod_id", "user_id", "invited_by", "created_at", "declined_at"),
	cols("pod_suggestion_dismissals", Deleted, "the person's Not now on a suggested pod; another person's row holds only a one-way hash of a set that included them, names nobody and goes in 180 days",
		"user_id", "group_key", "dismissed_at"),
	// ADR 0215 privacy section (slice 2, migration 0034): scheduled
	// tables. A host's plans are theirs and go whole, cancelling the
	// upcoming ones; the person's RSVPs go by account and by Discord id.
	cols("scheduled_tables", Deleted, "every plan the person hosts, with its list: the upcoming ones are cancelled by it (owner decision 14), and a table that already opened stays an ordinary table",
		"id", "host_user_id", "name", "starts_at", "length_minutes", "zone", "players", "options",
		"status", "moves", "discord_event_id", "game_id", "created_at", "updated_at", "series_id",
		"moved_at", "moved_from"),
	// ADR 0215 §10 (slice 8, migration 0045): series and regulars.
	cols("scheduled_series", Deleted, "every weekly series the person hosts, which ends it: its name, weekday, local time, zone and options",
		"id", "host_user_id", "name", "weekday", "local_time", "zone", "every_weeks", "players", "length_minutes",
		"options", "created_at"),
	cols("series_regulars", Deleted, "every standing \"Every week\" RSVP of the person's, and those on the series they host",
		"series_id", "user_id", "missed", "created_at"),
	cols("scheduled_rsvps", Deleted, "every seat and waitlist place of the person's, found by their account and by their Discord id; a plan still waiting for its doors deals its seats again",
		"schedule_id", "discord_id", "user_id", "source", "state", "rsvp_at", "held_until", "updated_at"),
	// ADR 0215 slice 9 (migration 0049): seats a host saved for a
	// friend. The host's go with their plans (by cascade); the friend's
	// go by account, and the plan deals its seats again.
	cols("scheduled_saved", Deleted, "every seat another host saved for the person on a scheduled table, and those on the plans they host (with the plan); a plan still waiting for its doors deals its seats again",
		"schedule_id", "user_id", "created_at"),
	cols("user_playmats", Deleted, "the rows; the image files are removed by the caller",
		"user_id", "slot", "playmat_id", "width", "height", "created_at"),

	cols("table_blocks", NotPersonal, "which table refused to seat someone again; the game it belongs to",
		"game_id", "created_at", "entry_id"),
	cols("table_blocks", Deleted, "every row of an entry that has a row whose subject is the person's account id or Discord id, so the display-name label and a spectator-session marker under the same entry go with it (a folded guest name names no account and stays)",
		"kind", "subject", "label"),

	cols("player_reports", Deleted, "every report the person filed or is the subject of, whole",
		"id", "reporter_player_id", "reporter_user_id", "reporter_name",
		"reported_player_id", "reported_user_id", "reported_name", "reason"),
	cols("player_reports", Kept, "a recent-chat excerpt carries other players' lines under their seat names, and marks which are the reported player's; it goes with its report at 90 days, and a report that names neither the deleted person as reporter nor as subject keeps its excerpt as it was",
		"excerpt"),
	cols("player_reports", NotPersonal, "when and where",
		"created_at", "game_id"),
	cols("player_reports", Anonymised, "follows the table's name",
		"game_name"),

	cols("game_stats", Kept, "a finished game's statistics (ADR 0165) are part of the record the other players keep; they hold no name or user id",
		"game_id", "stats_version", "source", "log_complete", "turns", "rounds", "starting_seat", "computed_at"),
	cols("seat_stats", Kept, "a seat's statistics are part of the game record; they name no one, and the seat's person is seats.user_id, which already points at the tombstone",
		"game_id", "seat", "result", "place", "eliminated_turn", "conceded", "final_life", "life_gained", "life_lost",
		"damage_to_players", "combat_damage_to_players", "commander_damage_dealt", "commander_damage_taken",
		"spells_cast", "cards_drawn", "attacks", "tokens_created", "mulligans", "commanders"),
	cols("seat_card_stats", Kept, "which cards a seat cast, by card name; part of the game record and names no one",
		"game_id", "seat", "name", "scryfall_id", "casts", "first_cast_turn"),
	cols("draft_history", Deleted, "",
		"draft_id", "user_id", "draft_name", "set_code", "set_name", "mode", "seats", "best_of", "seat", "drafted_at", "picks", "basics"),
	cols("draft_history_matches", Deleted, "",
		"draft_id", "user_id", "round", "opponent_kind", "result", "games_won", "games_lost"),
	cols("draft_history_matches", Deleted, "",
		"opponent_user_id"),
	cols("cubes", Deleted, "every cube the person saved (ADR 0222 §8, migration 0039): its name, its card list and its singleton setting",
		"id", "user_id", "name", "singleton", "list", "card_count", "created_at", "updated_at"),
	cols("match_games", Kept, "each game of a best-of-three (ADR 0222 §3): who won it by seat number, why it ended, who went first and how many turns it took; part of the game record the other player keeps, with no name or user id",
		"game_id", "game_no", "outcome", "winner_seat", "cause", "starting_seat", "turns"),
	cols("game_stats", Kept, "version 2 (ADR 0217): how the game was won and whether its replay was read; part of the game record the other players keep, with no name or user id",
		"frames_complete", "win_kind", "win_turn", "combo_rule"),
	cols("seat_stats", Kept, "version 2 (ADR 0217): a seat's turn order, deck hash, how it left, its land drops, mana troubles and attacks; part of the game record, naming a seat number, never a person, and reached through the tombstone as ADR 0165 §5",
		"turn_position", "deck_hash", "out_kind", "out_by_seat", "own_turns", "land_drops_hit", "land_drops_missed",
		"screw_turns", "flood_turns", "colour_screw_turns", "screw_game", "flood_game", "colour_screw_game",
		"creatures_eligible", "creatures_attacked", "commander_casts", "commander_first_cast_turn", "life_lost_to_combat"),
	cols("seat_turn_stats", Kept, "one seat's own turns (ADR 0217): land drops, hand and mana counts, attacks; part of the game record and names no one",
		"game_id", "seat", "own_turn", "turn", "land_played", "land_drops", "lands_controlled", "mana_sources",
		"hand_size", "lands_in_hand", "spells_in_hand", "missed", "screw", "flood", "colour_screw",
		"attackers", "eligible", "damage_to_players", "spells_cast"),
	cols("seat_target_stats", Kept, "what one seat did to each opponent seat (ADR 0217), by seat number; part of the game record and names no one",
		"game_id", "seat", "target_seat", "attacks", "damage", "combat_damage", "commander_damage"),
	cols("seat_card_seen", Kept, "which cards were in a seat's hand, by card name (ADR 0217); part of the game record and names no one",
		"game_id", "seat", "name", "copies", "in_opening_hand", "first_seen_turn", "held_turns", "affordable_turns", "cast"),

	cols("bot_model_budget", NotPersonal, "server-wide token counters",
		"key", "value", "updated_at"),
)
