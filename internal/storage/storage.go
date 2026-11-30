package storage

import (
	"errors"

	"github.com/ritam-g/students-api/internal/types"
)

var ErrStudentNotFound = errors.New("student not found")

type Storage interface {
	CreateStudent(name string, email string, age int) (int64, error)
	GetStudentById(id int64) (types.Stuendt, error)
	GetStudents() ([]types.Stuendt, error)
	UpdateStudent(id int64, name string, email string, age int) (types.Stuendt, error)
	DeleteStudent(id int64) (int64, error)
}
