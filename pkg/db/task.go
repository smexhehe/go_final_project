package db

import (
	"database/sql"
	"fmt"
	"time"
)

type Task struct {
	ID      int64  `json:"id,string"`
	Date    string `json:"date"`
	Title   string `json:"title"`
	Comment string `json:"comment"`
	Repeat  string `json:"repeat"`
}

func AddTask(task *Task) (int64, error) {
	var id int64

	query := `INSERT INTO scheduler (date, title, comment, repeat) VALUES (?, ?, ?, ?)`
	res, err := db.Exec(query,
		task.Date,
		task.Title,
		task.Comment,
		task.Repeat)
	if err == nil {
		id, err = res.LastInsertId()
	}
	return id, err
}

func Tasks(limit int, search string) ([]*Task, error) {

	tasks := []*Task{}
	if search == "" {
		rows, err := db.Query(`SELECT id, date, title, comment, repeat FROM scheduler ORDER BY date LIMIT ?`,
			limit)
		if err != nil {
			return tasks, fmt.Errorf("error query: %w", err)
		}
		defer rows.Close()

		return scanTasks(rows, tasks)

	} else if data, err := time.Parse("02.01.2006", search); err == nil {
		//Выборка задач дате
		rows, err := db.Query(`SELECT id, date, title, comment, repeat FROM scheduler WHERE date = ? ORDER BY date LIMIT ?`,
			data.Format("20060102"), limit)
		if err != nil {
			return tasks, fmt.Errorf("error query: %w", err)
		}
		defer rows.Close()

		return scanTasks(rows, tasks)

	} else {
		//Выборка задач по заголовку или комментарию
		rows, err := db.Query(`SELECT id, date, title, comment, repeat FROM scheduler WHERE title LIKE ? OR comment LIKE ? ORDER BY date LIMIT ?`,
			"%"+search+"%", "%"+search+"%", limit)
		if err != nil {
			return tasks, fmt.Errorf("error query: %w", err)
		}
		defer rows.Close()

		return scanTasks(rows, tasks)
	}

}

func scanTasks(rows *sql.Rows, tasks []*Task) ([]*Task, error) {
	for rows.Next() {
		task := Task{}

		err := rows.Scan(&task.ID, &task.Date, &task.Title, &task.Comment, &task.Repeat)
		if err != nil {
			return tasks, fmt.Errorf("error scan: %w", err)
		}

		tasks = append(tasks, &task)

	}
	if err := rows.Err(); err != nil {
		return tasks, fmt.Errorf("rows iteration error: %w", err)
	}
	return tasks, nil
}

func GetTask(id string) (*Task, error) {
	task := &Task{}
	err := db.QueryRow(`SELECT id, date, title, comment, repeat FROM scheduler WHERE id = ?`,
		id).Scan(&task.ID, &task.Date, &task.Title, &task.Comment, &task.Repeat)
	if err != nil {
		return task, fmt.Errorf("error query: %w", err)
	}
	return task, nil
}

func UpdateTask(task *Task) error {
	query := `UPDATE scheduler SET date = ?, title = ?, comment = ?, repeat = ? WHERE id = ?;`
	res, err := db.Exec(query,
		task.Date,
		task.Title,
		task.Comment,
		task.Repeat,
		task.ID)
	if err != nil {
		return err
	}

	count, err := res.RowsAffected()
	if err != nil {
		return err
	}
	if count == 0 {
		return fmt.Errorf(`incorrect id for updating task`)
	}
	return nil
}

func UpdateTaskDate(id string, date string) error {
	query := `UPDATE scheduler SET date = ? WHERE id = ?;`
	res, err := db.Exec(query,
		date,
		id)
	if err != nil {
		return err
	}
	count, err := res.RowsAffected()
	if err != nil {
		return err
	}
	if count == 0 {
		return fmt.Errorf(`incorrect id for updating task date`)
	}
	return nil
}

func DeleteTask(id string) error {
	query := `DELETE FROM scheduler WHERE id = ?`
	res, err := db.Exec(query,
		id)
	if err != nil {
		return err
	}
	count, err := res.RowsAffected()
	if err != nil {
		return err
	}
	if count == 0 {
		return fmt.Errorf(`incorrect id for deleting task`)
	}
	return nil
}
