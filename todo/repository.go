package todo

import "database/sql"

type Repository interface {
	InitSchema() error
	GetAll() ([]Todo, error)
	GetByUserID(userID int64) ([]Todo, error)
	GetByID(id int64) (*Todo, error)
	Create(dto CreateTodoDTO) (*Todo, error)
	Toggle(id int64) (*Todo, error)
	Delete(id int64) (bool, error)
}

type sqliteRepository struct {
	db *sql.DB
}

func NewRepository(db *sql.DB) Repository {
	return &sqliteRepository{db: db}
}

func (r *sqliteRepository) InitSchema() error {
	query := `
	CREATE TABLE IF NOT EXISTS todos (
		id INTEGER PRIMARY KEY AUTOINCREMENT,
		user_id INTEGER NOT NULL,
		title TEXT NOT NULL,
		completed BOOLEAN NOT NULL DEFAULT 0,
		FOREIGN KEY (user_id) REFERENCES users(id) ON DELETE CASCADE
	);`
	_, err := r.db.Exec(query)
	return err
}

func (r *sqliteRepository) GetAll() ([]Todo, error) {
	rows, err := r.db.Query("SELECT id, user_id, title, completed FROM todos")
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var todos []Todo
	for rows.Next() {
		var t Todo
		if err := rows.Scan(&t.ID, &t.UserID, &t.Title, &t.Completed); err != nil {
			return nil, err
		}
		todos = append(todos, t)
	}
	return todos, nil
}

func (r *sqliteRepository) GetByUserID(userID int64) ([]Todo, error) {
	rows, err := r.db.Query("SELECT id, user_id, title, completed FROM todos WHERE user_id = ?", userID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var todos []Todo
	for rows.Next() {
		var t Todo
		if err := rows.Scan(&t.ID, &t.UserID, &t.Title, &t.Completed); err != nil {
			return nil, err
		}
		todos = append(todos, t)
	}
	return todos, nil
}

func (r *sqliteRepository) GetByID(id int64) (*Todo, error) {
	var t Todo
	err := r.db.QueryRow("SELECT id, user_id, title, completed FROM todos WHERE id = ?", id).Scan(&t.ID, &t.UserID, &t.Title, &t.Completed)
	if err != nil {
		return nil, err
	}
	return &t, nil
}

func (r *sqliteRepository) Create(dto CreateTodoDTO) (*Todo, error) {
	res, err := r.db.Exec("INSERT INTO todos (user_id, title, completed) VALUES (?, ?, 0)", dto.UserID, dto.Title)
	if err != nil {
		return nil, err
	}

	id, err := res.LastInsertId()
	if err != nil {
		return nil, err
	}

	return &Todo{ID: id, UserID: dto.UserID, Title: dto.Title, Completed: false}, nil
}

func (r *sqliteRepository) Toggle(id int64) (*Todo, error) {
	_, err := r.db.Exec("UPDATE todos SET completed = NOT completed WHERE id = ?", id)
	if err != nil {
		return nil, err
	}
	return r.GetByID(id)
}

func (r *sqliteRepository) Delete(id int64) (bool, error) {
	res, err := r.db.Exec("DELETE FROM todos WHERE id = ?", id)
	if err != nil {
		return false, err
	}

	rowsAffected, err := res.RowsAffected()
	if err != nil {
		return false, err
	}

	return rowsAffected > 0, nil
}