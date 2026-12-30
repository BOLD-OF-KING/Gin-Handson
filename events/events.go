package events

import (
	"fmt"

	db "github.com/BOLD-OF-KING/Gin-Handson/DB"
)

type Event struct {
	ID          int64
	Name        string `binding:"required"`
	Description string `binding:"required"`
	Location    string `binding:"required"`
	UserID      int
}

func (e *Event) Save() error {
	query := `
	INSERT INTO events (name, description, location, user_id)
	VALUES (?, ?, ?, ?)`

	result, err := db.DB.Exec(query, e.Name, e.Description, e.Location, e.UserID)
	if err != nil {
		return fmt.Errorf("Insert to table was failed, %w", err)
	}

	id, err := result.LastInsertId()

	if err != nil {
		return fmt.Errorf("get event id: %w", err)
	}

	e.ID = id

	return err

}

func GetAllEvents() ([]Event, error) {
	var events []Event
	query := `
	SELECT * FROM events
	`

	rows, err := db.DB.Query(query)

	if err != nil {
		return nil, fmt.Errorf("Unable get event id: %w", err)
	}
	defer rows.Close()

	for rows.Next() {

		var e Event
		if err := rows.Scan(&e.ID, &e.Name, &e.Description, &e.Location, &e.UserID); err != nil {
			return nil, fmt.Errorf("Not able to fetch the data from scan function: %w", err)
		}

		events = append(events, e)
	}

	if err := rows.Err(); err != nil { // which one was it?
		return nil, fmt.Errorf("iterate events: %w", err)
	}
	return events, nil

}

func GetEventByID(id int64) (*Event, error) {
	query := `SELECT id, name, description, location, user_id FROM events WHERE id = ?`

	var e Event
	err := db.DB.QueryRow(query, id).Scan(&e.ID, &e.Name, &e.Description, &e.Location, &e.UserID)
	if err != nil {
		return nil, fmt.Errorf("get event %d: %w", id, err)
	}
	return &e, nil
}

func (e *Event) Update() error {
	query := `
	UPDATE events
	SET name = ?, description = ?, location = ?
	WHERE id = ?`

	_, err := db.DB.Exec(query, e.Name, e.Description, e.Location, e.ID)
	if err != nil {
		return fmt.Errorf("update event %d: %w", e.ID, err)
	}
	return nil
}
