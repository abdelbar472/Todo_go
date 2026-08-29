package user

import "database/sql"

type Repository interface {
	InitSchema() error
	GetAll() ([]User, error)
	GetByID(id int64) (*User, error)
	GetByEmail(email string) (*User, error)
	Create(dto CreateUserDTO) (*User, error)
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
	CREATE TABLE IF NOT EXISTS users (
		id INTEGER PRIMARY KEY AUTOINCREMENT,
		name TEXT NOT NULL,
		email TEXT NOT NULL UNIQUE,
		password TEXT NOT NULL DEFAULT ''
	);`
	if _, err := r.db.Exec(query); err != nil {
		return err
	}
	r.db.Exec("ALTER TABLE users ADD COLUMN password TEXT NOT NULL DEFAULT ''")
	return nil
}

func (r *sqliteRepository) GetAll() ([]User, error) {
	rows, err := r.db.Query("SELECT id, name, email FROM users")
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var users []User
	for rows.Next() {
		var u User
		if err := rows.Scan(&u.ID, &u.Name, &u.Email); err != nil {
			return nil, err
		}
		users = append(users, u)
	}
	return users, nil
}

func (r *sqliteRepository) GetByID(id int64) (*User, error) {
	var u User
	err := r.db.QueryRow("SELECT id, name, email FROM users WHERE id = ?", id).Scan(&u.ID, &u.Name, &u.Email)
	if err != nil {
		return nil, err
	}
	return &u, nil
}

func (r *sqliteRepository) GetByEmail(email string) (*User, error) {
	var u User
	err := r.db.QueryRow("SELECT id, name, email, password FROM users WHERE email = ?", email).Scan(&u.ID, &u.Name, &u.Email, &u.Password)
	if err != nil {
		return nil, err
	}
	return &u, nil
}

func (r *sqliteRepository) Create(dto CreateUserDTO) (*User, error) {
	res, err := r.db.Exec("INSERT INTO users (name, email, password) VALUES (?, ?, ?)", dto.Name, dto.Email, dto.Password)
	if err != nil {
		return nil, err
	}

	id, err := res.LastInsertId()
	if err != nil {
		return nil, err
	}

	return &User{ID: id, Name: dto.Name, Email: dto.Email}, nil
}

func (r *sqliteRepository) Delete(id int64) (bool, error) {
	res, err := r.db.Exec("DELETE FROM users WHERE id = ?", id)
	if err != nil {
		return false, err
	}

	rowsAffected, err := res.RowsAffected()
	if err != nil {
		return false, err
	}

	return rowsAffected > 0, nil
}