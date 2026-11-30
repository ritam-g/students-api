package sqlite

import (
	"database/sql"
	"fmt"
	"os"
	"path/filepath"

	"github.com/ritam-g/students-api/internal/config"
	"github.com/ritam-g/students-api/internal/storage"
	"github.com/ritam-g/students-api/internal/types"
	_ "modernc.org/sqlite"
)

type Sqlite struct {
	Db *sql.DB
}

func New(cfg *config.Config) (*Sqlite, error) {
	if dir := filepath.Dir(cfg.StoragePath); dir != "" && dir != "." {
		if err := os.MkdirAll(dir, os.ModePerm); err != nil {
			return nil, err
		}
	}

	db, err := sql.Open("sqlite", cfg.StoragePath)

	if err != nil {
		return nil, err
	}

	_, err = db.Exec(`
		CREATE TABLE IF NOT EXISTS students (
			id INTEGER PRIMARY KEY AUTOINCREMENT,
			name TEXT,
			age INTEGER,
			email TEXT
		)
	`)

	if err != nil {
		return nil, err
	}

	return &Sqlite{Db: db}, nil
}

func (s *Sqlite) CreateStudent(name string, email string, age int) (int64, error) {

	stmt, err := s.Db.Prepare(`
		INSERT INTO students (name, email, age)
		VALUES (?, ?, ?)
	`)
	if err != nil {
		return 0, err
	}
	defer stmt.Close()

	res, err := stmt.Exec(name, email, age)
	if err != nil {
		return 0, err
	}

	id, err := res.LastInsertId()
	if err != nil {
		return 0, err
	}

	return id, nil
}



func (s *Sqlite) GetStudentById(id int64) (types.Stuendt, error) {
	stmt, err := s.Db.Prepare(`
		SELECT id, name, age, email
		FROM students
		WHERE id = ?
		LIMIT 1
	`)
	if err != nil {
		return types.Stuendt{}, err
	}
	defer stmt.Close()

	var stu types.Stuendt

	err = stmt.QueryRow(id).Scan(
		&stu.Id,
		&stu.Name,
		&stu.Age,
		&stu.Email,
	)
	if err != nil {
		if err == sql.ErrNoRows {
			return types.Stuendt{}, fmt.Errorf("student with id %d: %w", id, storage.ErrStudentNotFound)
		}

		return types.Stuendt{}, fmt.Errorf("query error: %w", err)
	}

	return stu, nil
}

func (s *Sqlite) GetStudents() ([]types.Stuendt, error) {
	stmt, err := s.Db.Prepare(`
		SELECT id, name, age, email
		FROM students
	`)
	if err != nil {
		return nil, err
	}
	defer stmt.Close()

	rows, err := stmt.Query()
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var students []types.Stuendt

	for rows.Next() {
		var stu types.Stuendt
		err := rows.Scan(
			&stu.Id,
			&stu.Name,
			&stu.Age,
			&stu.Email,
		)
		if err != nil {
			return nil, err
		}
		students = append(students, stu)
	}

	return students, nil
}

// UpdateStudent updates an existing student by id and returns the updated record.
func (s *Sqlite) UpdateStudent(id int64, name string, email string, age int) (types.Stuendt, error) {
	stmt, err := s.Db.Prepare(`
		UPDATE students
		SET name = ?, email = ?, age = ?
		WHERE id = ?
	`)
	if err != nil {
		return types.Stuendt{}, err
	}
	defer stmt.Close()

	res, err := stmt.Exec(name, email, age, id)
	if err != nil {
		return types.Stuendt{}, err
	}

	rowsAffected, err := res.RowsAffected()
	if err != nil {
		return types.Stuendt{}, err
	}
	if rowsAffected == 0 {
		return types.Stuendt{}, fmt.Errorf("student with id %d: %w", id, storage.ErrStudentNotFound)
	}

	return types.Stuendt{
		Id:    id,
		Name:  name,
		Email: email,
		Age:   age,
	}, nil
}

// DeleteStudent deletes a student by id and returns the deleted id.
func (s *Sqlite) DeleteStudent(id int64) (int64, error) {
	stmt, err := s.Db.Prepare(`
		DELETE FROM students
		WHERE id = ?
	`)
	if err != nil {
		return 0, err
	}
	defer stmt.Close()

	res, err := stmt.Exec(id)
	if err != nil {
		return 0, err
	}

	rowsAffected, err := res.RowsAffected()
	if err != nil {
		return 0, err
	}
	if rowsAffected == 0 {
		return 0, fmt.Errorf("student with id %d: %w", id, storage.ErrStudentNotFound)
	}

	return id, nil
}