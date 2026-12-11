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
	ID         int8   `json:"id"`
	Opt        string `json:"option"`
	NextNodeID int8   `json:"next"`
	EndingID   int8   `json:"ending"`
}

// StoryNode fields map to a row in Supabase's case-sensitive "Story" table.
type StoryNode struct {
	ID          int8   `json:"id"`
	Description string `json:"description"`
	Image       string `json:"image"`
}

type StoryOption struct {
	StoryID  int8 `json:"storyID"`
	OptionID int8 `json:"optionID"`
}

type EndingNode struct {
	ID            int8   `json:"id"`
	Name          string `json:"name"`
	Description   string `json:"description"`
	Image         string `json:"image"`
	Audio         string `json:"audio"`
	AchievementID int8   `json:"achievementID"`
}
