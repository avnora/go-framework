package models

import "database/sql"

type User struct {
	ID        int64
	UUID      string
	Email     string
	Username  string
	Password  string
	FirstName string
	LastName  string
	Status    int
	CreatedAt string
}

func (u *User) TableName() string { return "users" }
func (u *User) DisplayName() string { return u.FirstName + " " + u.LastName }

func FindUserByEmail(db *sql.DB, email string) (*User, error) {
	row := db.QueryRow(`SELECT id, uuid, email, username, password, first_name, last_name, status, created_at FROM users WHERE email = ? LIMIT 1`, email)
	u := &User{}
	var first, last sql.NullString
	var created sql.NullString
	if err := row.Scan(&u.ID, &u.UUID, &u.Email, &u.Username, &u.Password, &first, &last, &u.Status, &created); err != nil {
		return nil, err
	}
	u.FirstName, u.LastName, u.CreatedAt = first.String, last.String, created.String
	return u, nil
}
