package storage

type Auth struct {
	Login    string `json:"login"`
	Password string `json:"password"`
}

type Mood struct {
	ID     int    `json:"id"`
	UserID int    `json:"user_id"`
	Status string `json:"status"`
	Note   string `json:"note"`
	Date   string `json:"date"` 
}

type MoodStorage interface {
	CreateMood(userID int, status, note, date string) (*Mood, error)
	GetMoodsByUser(userID int) ([]Mood, error)
	DeleteMood(ID int) error
	UpdateMood(ID int, newStatus, newNote string) error
}

type AuthStorage interface {
	CreateUser(userLogin string,userPassword string) error
	CheckUser(userLogin string,userPassword string) error
}
