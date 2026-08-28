package todo

type Todo struct {
	ID        int64  `json:"id"`
	UserID    int64  `json:"user_id"`
	Title     string `json:"title"`
	Completed bool   `json:"completed"`
}

type CreateTodoDTO struct {
	UserID int64  `json:"user_id"`
	Title  string `json:"title"`
}