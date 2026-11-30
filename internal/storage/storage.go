package storage

import "github.com/ritam-g/students-api/internal/types"

type Storage interface {
	CreateStudent(name string, email string, age int) (int64, error)
	GetStudentById(id int64) (types.Stuendt, error)
	GetStudents() ([]types.Stuendt, error)
}
