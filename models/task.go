package models

import (
	"fmt"
	"strings"
	"time"

	"example.com/taskmaster/db"
)

type Task struct {
	ID            int64
	Title         string `binding:"required"`
	Description   string
	DueDate       time.Time
	PriorityLevel string `binding:"required,oneof=Low Medium High"`
	Status        string `binding:"required,oneof=Pending In-Progress Completed"`
}

func (task *Task) Save() error {
	query := `INSERT INTO tasks (
      	Title,
        	Description,
        	DueDate,
        	PriorityLevel,
        	Status
    	) 	VALUES (?, ?, ?, ?, ?)`

	stmt, err := db.DB.Prepare(query)
	if err != nil {
		return err
	}
	defer stmt.Close()

	result, err := stmt.Exec(task.Title, task.Description, task.DueDate, task.PriorityLevel, task.Status)
	if err != nil {
		return err
	}

	id, err := result.LastInsertId()
	task.ID = id
	return err
}

func GetAllTasks(status, priority, dueDate string) (*[]Task, error) {
	baseQuery := "SELECT * FROM tasks"
	var filters []string
	var args []any

	if status != "" {
		filters = append(filters, "Status = ?")
		args = append(args, status)
	}
	if priority != "" {
		filters = append(filters, "PriorityLevel = ?")
		args = append(args, priority)
	}
	if dueDate != "" {
		filters = append(filters, "DATE(DueDate) = ?")
		args = append(args, dueDate)
	}

	if len(filters) > 0 {
		baseQuery += " WHERE " + strings.Join(filters, " AND ")
	}

	rows, err := db.DB.Query(baseQuery, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var tasks []Task
	for rows.Next() {
		var task Task
		err := rows.Scan(&task.ID, &task.Title, &task.Description, &task.DueDate, &task.PriorityLevel, &task.Status)
		if err != nil {
			return nil, err
		}

		tasks = append(tasks, task)
	}

	return &tasks, nil
}

func GetTaskByID(taskID int64) (*Task, error) {
	query := `SELECT * FROM tasks WHERE id = ?`
	row := db.DB.QueryRow(query, taskID)

	var task Task
	err := row.Scan(&task.ID, &task.Title, &task.Description, &task.DueDate, &task.PriorityLevel, &task.Status)
	if err != nil {
		return nil, err
	}

	return &task, nil
}

func DeleteAllTasks() error {
	query := "DELETE FROM tasks"

	_, err := db.DB.Exec(query)
	if err != nil {
		return err
	}

	return nil
}

func DeleteTaskByID(taskID int64) error {
	query := "DELETE FROM tasks WHERE ID = ?"
	result, err := db.DB.Exec(query, taskID)
	if err != nil {
		return err
	}

	rowsAffected, err := result.RowsAffected()
	if err != nil {
		return err
	}

	if rowsAffected == 0 {
		return fmt.Errorf("Task not found in database")
	}

	return nil
}

func (task *Task) UpdateTaskByID(taskID string) error {
	query := `UPDATE tasks
	SET
    	Title = ?,
    	Description = ?,
    	DueDate = ?,
    	PriorityLevel = ?,
    	Status = ?
	WHERE
    	ID = ?;`
	_, err := db.DB.Exec(query, &task.Title, &task.Description, &task.DueDate, &task.PriorityLevel, &task.Status, &taskID)

	return err
}
