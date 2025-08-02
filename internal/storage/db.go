package storage

import (
	"database/sql"
	"errors"
	"golang.org/x/crypto/bcrypt"
)

type PostgresStorage struct {
	db *sql.DB
}

func NewPostgresStorage(db *sql.DB) *PostgresStorage {
	return &PostgresStorage{db:db}
}

func (s* PostgresStorage) CreateUser(userLogin string,userPassword string) error {
	hashedPass, err := bcrypt.GenerateFromPassword([]byte(userPassword),bcrypt.DefaultCost)

	if err != nil {
		return err
	}

	newUser := &Auth{Login: userLogin,Password: string(hashedPass)}

	_, err = s.db.Exec("INSERT INTO users (login,password) VALUES ($1,$2)", newUser.Login,newUser.Password)

	return err
}

func (s* PostgresStorage) CheckUser(userLogin string,userPassword string) error {
	var hashedPassword string 
	err := s.db.QueryRow("SELECT password FROM users WHERE login = $1", userLogin).Scan(&hashedPassword)
	if err != nil {
		if err == sql.ErrNoRows {
			return errors.New("user not found")
		}
		return err
	}

	err = bcrypt.CompareHashAndPassword([]byte(hashedPassword),[]byte(userPassword))

	if err != nil {
		return errors.New("password is invalid")
	}
	
	return nil
}

// storage/db.go
func (s *PostgresStorage) CreateMood(userID int, status, note, date string) (*Mood, error) {
    var mood Mood
    err := s.db.QueryRow(
        `INSERT INTO moods (user_id, status, note, date) 
         VALUES ($1, $2, $3, $4) 
         RETURNING id, user_id, status, note, date`,
        userID, status, note, date,
    ).Scan(&mood.ID, &mood.UserID, &mood.Status, &mood.Note, &mood.Date)
    
    return &mood, err
}

func (s *PostgresStorage) DeleteMood(ID int) error {
    result, err := s.db.Exec(`DELETE FROM moods WHERE id = $1`, ID)
    if err != nil {
        return errors.New("failed to delete mood")
    }
    
    rowsAffected, _ := result.RowsAffected()
    if rowsAffected == 0 {
        return errors.New("mood wasn't found")
    }

    return nil
}

func (s *PostgresStorage) UpdateMood(ID int, newStatus, newNote string) error {
	_, err := s.db.Exec("UPDATE moods SET status = $1, note = $2 WHERE id = $3", newStatus, newNote,ID)

	if err != nil {
		return errors.New("failed to update mood")
	}

	return nil
}

func (s *PostgresStorage) GetMoodsByUser(userID int) ([]Mood, error) {
    rows, err := s.db.Query(
        `SELECT id, user_id, status, note, date 
         FROM moods 
         WHERE user_id = $1 
         ORDER BY date DESC`, 
        userID,
    )
	if err != nil {
		return nil, err
	}
    defer rows.Close()
	var moods []Mood 
	for rows.Next() {
		var m Mood
		err := rows.Scan(&m.ID,&m.UserID, &m.Status, &m.Note, &m.Date)
        if err != nil {
            return nil, err
        }
        moods = append(moods, m)
    }
    return moods, nil
}


