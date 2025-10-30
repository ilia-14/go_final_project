package db

import (
	"database/sql"
	"fmt"
	"strconv"
)

type Task struct {
	ID      string `json:"id"`
	Date    string `json:"date"`
	Title   string `json:"title"`
	Comment string `json:"comment"`
	Repeat  string `json:"repeat"`
}

// Добавляет задачу в таблицу scheduler
func AddTask(task *Task) (int64, error) {
	query := `INSERT INTO scheduler(date, title, comment, repeat) VALUES (?, ?, ?, ?)`
	res, err := db.Exec(query, task.Date, task.Title, task.Comment, task.Repeat)
	if err != nil {
		return 0, err
	}
	return res.LastInsertId()
}

// Возвращает список ближайших задач, отсортированных по дате
func Tasks(limit int) ([]*Task, error) {
	if limit <= 0 {
		limit = 50
	}

	rows, err := db.Query(`
		SELECT id, date, title, comment, repeat
		FROM scheduler
		ORDER BY date ASC, id ASC
		LIMIT ?`, limit)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var out []*Task
	for rows.Next() {
		var (
			id      int64
			date    sql.NullString
			title   sql.NullString
			comment sql.NullString
			repeat  sql.NullString
		)
		if err := rows.Scan(&id, &date, &title, &comment, &repeat); err != nil {
			return nil, err
		}

		out = append(out, &Task{
			ID:      strconv.FormatInt(id, 10),
			Date:    date.String,
			Title:   title.String,
			Comment: comment.String,
			Repeat:  repeat.String,
		})
	}

	if err := rows.Err(); err != nil {
		return nil, err
	}

	if out == nil {
		out = []*Task{}
	}

	return out, nil
}

func GetTaskByID(id int64) (*Task, error) {
	var t Task
	row := db.QueryRow(`SELECT id, date, title, comment, repeat FROM scheduler WHERE id = ?`, id)
	err := row.Scan(&t.ID, &t.Date, &t.Title, &t.Comment, &t.Repeat)
	if err == sql.ErrNoRows {
		return nil, nil
	}
	return &t, err
}

// Получить одну задачу по id (строкой)
func GetTask(id string) (*Task, error) {
	var (
		idi     int64
		date    sql.NullString
		title   sql.NullString
		comment sql.NullString
		repeat  sql.NullString
	)

	row := db.QueryRow(`SELECT id, date, title, comment, repeat FROM scheduler WHERE id = ?`, id)
	if err := row.Scan(&idi, &date, &title, &comment, &repeat); err != nil {
		if err == sql.ErrNoRows {
			return nil, nil
		}
		return nil, err
	}

	return &Task{
		ID:      strconv.FormatInt(idi, 10),
		Date:    date.String,
		Title:   title.String,
		Comment: comment.String,
		Repeat:  repeat.String,
	}, nil
}

// Обновить существующую задачу
func UpdateTask(task *Task) error {
	query := `
		UPDATE scheduler
		   SET date = ?, title = ?, comment = ?, repeat = ?
		 WHERE id = ?
	`
	res, err := db.Exec(query, task.Date, task.Title, task.Comment, task.Repeat, task.ID)
	if err != nil {
		return err
	}
	aff, err := res.RowsAffected()
	if err != nil {
		return err
	}
	if aff == 0 {
		return fmt.Errorf("incorrect id for updating task")
	}
	return nil
}

// Удалить задачу по id
func DeleteTask(id string) error {
	res, err := db.Exec(`DELETE FROM scheduler WHERE id = ?`, id)
	if err != nil {
		return err
	}
	aff, err := res.RowsAffected()
	if err != nil {
		return err
	}
	if aff == 0 {
		return fmt.Errorf("incorrect id for deleting task")
	}
	return nil
}

// Обновить только дату у задачи
func UpdateDate(next string, id string) error {
	res, err := db.Exec(`UPDATE scheduler SET date = ? WHERE id = ?`, next, id)
	if err != nil {
		return err
	}
	aff, err := res.RowsAffected()
	if err != nil {
		return err
	}
	if aff == 0 {
		return fmt.Errorf("incorrect id for updating date")
	}
	return nil
}
