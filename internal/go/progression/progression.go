package progression

func LevelForXP(xp int64) int {
	if xp < 0 {
		return 1
	}
	return int(xp/100) + 1
}
