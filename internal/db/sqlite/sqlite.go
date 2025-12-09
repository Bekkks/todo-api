package sqlite

import (
	"database/sql"
	"log"
	"strings"
	"todo-api/internal/models"

	_ "github.com/mattn/go-sqlite3"
)

var DB *sql.DB

func InitDB() (*sql.DB, error) {
	var err error
	DB, err = sql.Open("sqlite3", "./tasks.db")
	if err != nil {
		return &sql.DB{}, err
	}
	query := `
	CREATE TABLE IF NOT EXISTS tasks (
	id 	INTEGER PRIMARY KEY AUTOINCREMENT,
	title TEXT NOT NULL,
	completed BOOLEAN NOT NULL DEFAULT 0
	);`

	_, err = DB.Exec(query)
	if err != nil {
		return &sql.DB{}, err
	}
	log.Println("Database initialized")
	return DB, nil
}

func GetAllTask() ([]models.Task, error) {
	var results []models.Task
	rows, err := DB.Query("SELECT title, id, completed FROM tasks")
	if err != nil {
		return results, err
	}
	defer rows.Close()
	for rows.Next() {
		var task models.Task
		err := rows.Scan(&task.Title, &task.ID, &task.Completed)
		if err != nil {
			return results, err
		}
		results = append(results, task)
	}
	err = rows.Err()
	if err != nil {
		return results, err
	}
	return results, nil
}

func PostTask(title string) (models.Task, error) {
	var task models.Task
	task.Title = strings.ToLower(title)
	rows, err := DB.Exec("INSERT INTO tasks (title) VALUES (?)", task.Title)
	if err != nil {
		return models.Task{}, err
	}

	id, err := rows.LastInsertId()
	if err != nil {
		return models.Task{}, err
	}
	return models.Task{ID: int(id), Title: title, Completed: false}, nil
}

func DeleteTask(name string) error {
	name = strings.ToLower(name)
	_, err := DB.Exec("DELETE FROM tasks WHERE title = ?", name)
	if err != nil {
		return err
	}
	return nil
}
