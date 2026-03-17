package database

import (
	"database/sql"
	"fmt"
)

func SaveResult(db *sql.DB, taskID int, prompt, result string) error {
	query := `INSERT INTO processed_tasks (task_id, prompt, result) VALUES (?, ?, ?)`

	_, err := db.Exec(query, taskID, prompt, result)
	if err != nil {
		return fmt.Errorf("error at saving result: %w", err)
	}

	return nil
}
