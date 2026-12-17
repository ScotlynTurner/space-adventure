package store

import "time"

type User struct {
	ID           int8   `json:"id"`
	Username     string `json:"username"`
	PasswordHash string `json:"password"`
}

type UserAchievement struct {
	UserID        int8      `json:"userID"`
	AchievementID int8      `json:"achievementID"`
	UnlockedAt    time.Time `json:"unlocked_at"`
}

type Achievement struct {
	ID   int8   `json:"id"`
	Name string `json:"name"`
	Icon string `json:"icon"`
}

type Option struct {
	ID         int16  `json:"id"`
	Opt        string `json:"option"`
	NextNodeID int16  `json:"next"`
	EndingID   int16  `json:"ending"`
}

// StoryNode fields map to a row in Supabase's case-sensitive "Story" table.
type StoryNode struct {
	ID          int16  `json:"id"`
	Description string `json:"description"`
	Image       string `json:"image"`
}

type StoryOption struct {
	StoryID  int16 `json:"storyID"`
	OptionID int16 `json:"optionID"`
}

type EndingNode struct {
	ID            int16  `json:"id"`
	Name          string `json:"name"`
	Description   string `json:"description"`
	Image         string `json:"image"`
	Audio         string `json:"audio"`
	AchievementID int8   `json:"achievementID"`
}
