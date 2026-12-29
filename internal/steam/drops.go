package steam

// ActiveDropAppIDs lists Steam appIDs that currently have Twitch Drops
// campaigns. Maintain this list as campaigns start and end.
//
// Known appIDs with active (or historically active) Twitch Drops. The
// operator should add/remove as campaigns come and go; an empty map means
// /api/steam/drops reports no games.
var ActiveDropAppIDs = map[int]bool{
	440:     true, // Team Fortress 2
	570:     true, // Dota 2
	730:     true, // Counter-Strike 2
	230410:  true, // Warframe
	238960:  true, // Path of Exile
	304590:  true, // Destiny 2
	304930:  true, // PUBG: Battlegrounds
	1172470: true, // Apex Legends
	1245620: true, // Escape from Tarkov
}

// GamesWithDrops returns the subset of games whose appID is in ActiveDropAppIDs.
func GamesWithDrops(games []Game) []Game {
	var out []Game
	for _, g := range games {
		if ActiveDropAppIDs[g.AppID] {
			out = append(out, g)
		}
	}
	return out
}
