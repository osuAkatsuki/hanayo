package dataexport

type table struct {
	file  string
	query string
}

const scoreColumns = `id, beatmap_md5, play_mode AS mode, score, accuracy, pp, max_combo,
	full_combo, mods, 300_count, 100_count, 50_count, gekis_count, katus_count, misses_count,
	completed, pinned, FROM_UNIXTIME(time) AS played_at`

// Columns are named one by one, so that a new column is only exported on purpose.
var tables = []table{
	{"account.json", `
		SELECT u.id, u.username, u.username_aka AS previous_username, u.email, u.country,
			FROM_UNIXTIME(u.register_datetime) AS registered_at,
			FROM_UNIXTIME(u.latest_activity) AS last_active_at,
			c.name AS clan, u.userpage_content AS userpage, u.user_title AS title,
			u.custom_badge_name, u.custom_badge_icon,
			u.favourite_mode, u.play_style, u.leaderboard_size, u.vanilla_pp_leaderboards,
			IF(u.donor_expire = 0, NULL, FROM_UNIXTIME(u.donor_expire)) AS akatsuki_plus_until,
			IF(u.ban_datetime = 0, NULL, FROM_UNIXTIME(u.ban_datetime)) AS restricted_at,
			IF(u.silence_end = 0, NULL, FROM_UNIXTIME(u.silence_end)) AS silenced_until,
			u.silence_reason,
			CAST(u.discord_account_id AS CHAR) AS discord_account_id,
			u.twitch_account_id, u.twitch_username, u.official_osu_user_id, u.official_osu_username
		FROM users u
		LEFT JOIN clans c ON c.id = u.clan_id
		WHERE u.id = :user_id`},
	{"profile_background.json", `
		SELECT type, value, FROM_UNIXTIME(time) AS changed_at
		FROM profile_backgrounds
		WHERE uid = :user_id`},
	{"badges.json", `
		SELECT b.name
		FROM user_badges ub
		JOIN badges b ON b.id = ub.badge
		WHERE ub.user = :user_id
		UNION ALL
		SELECT b.name
		FROM user_tourmnt_badges ub
		JOIN tourmnt_badges b ON b.id = ub.badge
		WHERE ub.user = :user_id`},
	{"owned_clan.json", `
		SELECT name, tag, description, icon, background, invite
		FROM clans
		WHERE owner = :user_id`},
	{"ip_addresses.json", `
		SELECT ip, occurencies AS times_seen, last_used_at
		FROM ip_user
		WHERE userid = :user_id`},

	{"statistics.json", `
		SELECT mode, ranked_score, total_score, playcount, playtime, replays_watched, total_hits,
			level, avg_accuracy, pp, max_combo, xh_count, x_count, sh_count, s_count, a_count,
			b_count, c_count, d_count
		FROM user_stats
		WHERE user_id = :user_id`},
	{"rank_history.json", `
		SELECT mode, captured_at, ` + "`rank`" + `, country_rank, pp
		FROM user_profile_history
		WHERE user_id = :user_id`},
	{"achievements.json", `
		SELECT a.name, ua.mode, FROM_UNIXTIME(ua.created_at) AS achieved_at
		FROM users_achievements ua
		JOIN achievements a ON a.id = ua.achievement_id
		WHERE ua.user_id = :user_id`},
	{"speedruns.json", `
		SELECT game_mode, timeframe, score_type, score_value, started_at, ended_at, cancelled_at
		FROM user_speedruns
		WHERE user_id = :user_id`},
	{"scores_vanilla.json", `SELECT ` + scoreColumns + ` FROM scores WHERE userid = :user_id`},
	{"scores_relax.json", `SELECT ` + scoreColumns + ` FROM scores_relax WHERE userid = :user_id`},
	{"scores_autopilot.json", `SELECT ` + scoreColumns + ` FROM scores_ap WHERE userid = :user_id`},
	{"multiplayer_scores.json", `
		SELECT match_id, game_id, mode, score, accuracy, max_combo, mods, count_300, count_100,
			count_50, count_miss, count_geki, count_katu, passed, team, timestamp
		FROM match_game_scores
		WHERE user_id = :user_id`},
	{"multiplayer_events.json", `
		SELECT match_id, game_id, event_type, timestamp
		FROM match_events
		WHERE user_id = :user_id`},

	{"most_played_beatmaps.json", `
		SELECT map AS beatmap_md5, rx, mode, count
		FROM user_beatmaps
		WHERE userid = :user_id`},
	{"favourite_beatmaps.json", `
		SELECT beatmapset_id, created_at
		FROM user_favourites
		WHERE user_id = :user_id`},
	{"beatmap_ratings.json", `
		SELECT beatmap_md5, rating
		FROM beatmaps_rating
		WHERE user_id = :user_id`},

	{"friends.json", `
		SELECT u.id, u.username
		FROM users_relationships r
		JOIN users u ON u.id = r.user2
		WHERE r.user1 = :user_id`},
	{"messages_sent.json", `
		SELECT m.created_at, m.recipient_channel AS channel, u.username AS recipient, m.content
		FROM messages m
		LEFT JOIN users u ON u.id = m.recipient_id
		WHERE m.sender_id = :user_id`},
	// Messages that were deleted before the player read them were never theirs to see.
	{"messages_received.json", `
		SELECT m.created_at, u.username AS sender, m.content
		FROM messages m
		LEFT JOIN users u ON u.id = m.sender_id
		WHERE m.recipient_id = :user_id AND (m.deleted_at IS NULL OR m.read_at IS NOT NULL)`},
	{"comments.json", `
		SELECT comment, beatmapset_id, beatmap_id, score_id, time AS milliseconds_into_map
		FROM comments
		WHERE user_id = :user_id`},
	{"reports_sent.json", `
		SELECT u.username AS reported, r.reason, FROM_UNIXTIME(CAST(r.time AS UNSIGNED)) AS sent_at
		FROM reports r
		LEFT JOIN users u ON u.id = r.to_uid
		WHERE r.from_uid = :user_id`},

	// The payer can be somebody else, such as a friend, so their details stay out.
	{"payments.json", `
		SELECT created_at AS paid_at,
			JSON_UNQUOTE(notification->'$.payment_status') AS status,
			JSON_UNQUOTE(notification->'$.item_name') AS item,
			JSON_UNQUOTE(notification->'$.mc_gross') AS amount,
			JSON_UNQUOTE(notification->'$.mc_currency') AS currency
		FROM notifications
		WHERE JSON_UNQUOTE(notification->'$.custom') REGEXP CONCAT('(^|&)userid=', :user_id, '(&|$)')`},
}
