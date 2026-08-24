package service

import (
	"context"
	"errors"
	"prod/internal/models"
	"time"

	"github.com/jmoiron/sqlx"
)

type DataStore struct {
    db *sqlx.DB
}
func NewRepository(db *sqlx.DB) *DataStore {
    return &DataStore{db: db}
}


func (s *DataStore) Reg(ctx context.Context, email, password string) (int, error) {
	ctx, cancel := context.WithTimeout(ctx, 2*time.Second)
	defer cancel()

	tx, err := s.db.BeginTxx(ctx, nil)

	if err != nil{
		return 0, err
	}
	defer tx.Rollback()

	var exists bool
	checkQuery := `SELECT EXISTS(SELECT 1 FROM users WHERE email = $1)`
	if err := tx.GetContext(ctx, &exists, checkQuery, email); err != nil {
		return 0, err
	}

	if exists {
		return 0, errors.New("user aleady exists")
	}

	insertQuery := `
		INSERT INTO users (email, password_hash, created_at, updated_at)
		VALUES ($1, $2, now(), now())
		RETURNING id`

	var id int
	err = tx.QueryRowContext(ctx, insertQuery, email, string(password)).Scan(&id)
	if err != nil {
		return 0, err	
	}

	return id, tx.Commit()
}

func (s *DataStore) Loging(ctx context.Context, email string)(string, int, error){
	ctx, cancel := context.WithTimeout(ctx, 2*time.Second)
	defer cancel()

	tx, err := s.db.BeginTxx(ctx, nil)

	if err != nil{
		return "", 0, err
	}
	defer tx.Rollback()

	var exists string
	var ID int
	checkQuery := `SELECT password_hash FROM users WHERE email = $1`
	if err := s.db.GetContext(ctx, &exists, checkQuery, email); err != nil {
		return "", 0, err
	}
	checkQuery1 := `SELECT id FROM users WHERE email = $1`
	if err = tx.GetContext(ctx, &ID, checkQuery1, email); err != nil {
		return "", 0, err
	}

	return exists, ID, tx.Commit()
}

func (s *DataStore) CreateTask(ctx context.Context, UserId int, title, description string) (models.Task, error){
	ctx, cancel := context.WithTimeout(ctx, 2*time.Second)
	defer cancel()

	tx, err := s.db.BeginTxx(ctx, nil)

	if err != nil{
		return models.Task{}, err
	}
	defer tx.Rollback()

	var id int

	query := `INSERT INTO tasks (user_id, title, description, status, created_at, updated_at)
	VALUES($1, $2, $3, $4, now(), now())
	RETURNING ID`
	err = tx.QueryRowContext(ctx, query, UserId, title, description, models.Todo).Scan(&id)
	if err != nil {
		return models.Task{}, err	
	}
	model := models.Task{
		ID: id,
		User_id: UserId,
		Title: title,
		Description: description,
		Status: models.Todo,
		Created_at: time.Now(),
		Updated_at: time.Now(),
	}

	return model, tx.Commit()
}

func (s *DataStore) GetallTask(ctx context.Context, UserId int) ([]models.TaskList, error){
	ctx, cancel := context.WithTimeout(ctx, 2*time.Second)
	defer cancel()

	tx, err := s.db.BeginTxx(ctx, nil)

	if err != nil{
		return []models.TaskList{}, err
	}
	defer tx.Rollback()

	tasks := []models.TaskList{}

	checkQuery1 := `SELECT id, title, description, status FROM tasks WHERE user_id = $1 ORDER BY id desc`
	if err = tx.SelectContext(ctx, &tasks, checkQuery1, UserId); err != nil {
		return nil, err
	}

	return tasks, tx.Commit()
}


func (s *DataStore) UpdateTask(ctx context.Context, UserId, Id int, stat, title, description string ) (models.Taskreq, error){
	ctx, cancel := context.WithTimeout(ctx, 2*time.Second)
	defer cancel()

	tx, err := s.db.BeginTxx(ctx, nil)

	if err != nil{
		return models.Taskreq{}, err
	}
	defer tx.Rollback()

	task := models.Taskreq{}

	checkQuery1 := `UPDATE tasks SET status = $1, title = $2, description = $3 
	WHERE user_id = $4 AND id = $5 
	RETURNING title, description, status`
	if err = tx.GetContext(ctx, &task, checkQuery1, stat, title, description, UserId, Id); err != nil {
		return models.Taskreq{}, err
	}

	return task, tx.Commit()
}


func (s *DataStore) DeleteTask(ctx context.Context, UserId, Id int) (error){
	ctx, cancel := context.WithTimeout(ctx, 2*time.Second)
	defer cancel()

	tx, err := s.db.BeginTxx(ctx, nil)

	if err != nil{
		return err
	}
	defer tx.Rollback()

	checkQuery1 := `DELETE FROM tasks WHERE id = $1 AND user_id = $2`
	if _, err = tx.ExecContext(ctx, checkQuery1, Id, UserId); err != nil {
		return err
	}
	return tx.Commit()
}