package student

import (
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"log/slog"
	"net/http"
	"strconv"

	"github.com/go-playground/validator/v10"
	"github.com/ritam-g/students-api/internal/storage"
	"github.com/ritam-g/students-api/internal/types"
	"github.com/ritam-g/students-api/internal/utils/response"
)

func parseStudentID(w http.ResponseWriter, r *http.Request) (int64, bool) {
	rawID := r.PathValue("id")
	id, err := strconv.ParseInt(rawID, 10, 64)
	if err != nil {
		slog.Error("invalid student id", slog.String("id", rawID), slog.String("error", err.Error()))
		response.WriteJson(w, http.StatusBadRequest, response.GeneralError(fmt.Errorf("invalid id")))
		return 0, false
	}
	return id, true
}

func decodeAndValidateStudent(w http.ResponseWriter, r *http.Request) (types.Stuendt, bool) {
	var stu types.Stuendt

	err := json.NewDecoder(r.Body).Decode(&stu)
	if errors.Is(err, io.EOF) {
		slog.Error("empty request body")
		response.WriteJson(w, http.StatusBadRequest, response.GeneralError(fmt.Errorf("empty body")))
		return types.Stuendt{}, false
	}
	if err != nil {
		slog.Error("failed to decode request body", slog.String("error", err.Error()))
		response.WriteJson(w, http.StatusBadRequest, response.GeneralError(err))
		return types.Stuendt{}, false
	}

	if err := validator.New().Struct(stu); err != nil {
		slog.Error("request validation failed", slog.String("error", err.Error()))
		response.WriteJson(w, http.StatusBadRequest, response.ValidationError(err.(validator.ValidationErrors)))
		return types.Stuendt{}, false
	}

	return stu, true
}

func writeStorageError(w http.ResponseWriter, msg string, id int64, err error) {
	slog.Error(msg, slog.Int64("id", id), slog.String("error", err.Error()))
	if errors.Is(err, storage.ErrStudentNotFound) {
		response.WriteJson(w, http.StatusNotFound, response.GeneralError(err))
		return
	}
	response.WriteJson(w, http.StatusInternalServerError, response.GeneralError(err))
}

func New(storage storage.Storage) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		slog.Info("creating student")
		stu, ok := decodeAndValidateStudent(w, r)
		if !ok {
			return
		}

		lastId, err := storage.CreateStudent(stu.Name, stu.Email, stu.Age)
		if err != nil {
			slog.Error("failed to create student", slog.String("error", err.Error()))
			response.WriteJson(w, http.StatusInternalServerError, response.GeneralError(err))
			return
		}

		slog.Info("student created successfully", slog.Int64("id", lastId))
		response.WriteJson(w, http.StatusCreated, map[string]int64{"id": lastId})
	}
}

func GetById(storage storage.Storage) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		id, ok := parseStudentID(w, r)
		if !ok {
			return
		}

		slog.Info("fetching student", slog.Int64("id", id))
		stu, err := storage.GetStudentById(id)
		if err != nil {
			writeStorageError(w, "failed to get student", id, err)
			return
		}

		response.WriteJson(w, http.StatusOK, stu)
	}
}

func ListStudents(storage storage.Storage) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		slog.Info("fetching student list")
		students, err := storage.GetStudents()
		if err != nil {
			slog.Error("failed to get student list", slog.String("error", err.Error()))
			response.WriteJson(w, http.StatusInternalServerError, response.GeneralError(err))
			return
		}

		slog.Info("fetched student list", slog.Int("count", len(students)))
		response.WriteJson(w, http.StatusOK, students)
	}
}

// Update handles PUT /api/student/{id} to update an existing student.
func Update(storage storage.Storage) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		id, ok := parseStudentID(w, r)
		if !ok {
			return
		}

		slog.Info("updating student", slog.Int64("id", id))
		stu, ok := decodeAndValidateStudent(w, r)
		if !ok {
			return
		}

		updated, err := storage.UpdateStudent(id, stu.Name, stu.Email, stu.Age)
		if err != nil {
			writeStorageError(w, "failed to update student", id, err)
			return
		}

		slog.Info("student updated successfully", slog.Int64("id", updated.Id))
		response.WriteJson(w, http.StatusOK, updated)
	}
}

// Delete handles DELETE /api/student/{id} and returns the deleted student's id.
func Delete(storage storage.Storage) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		id, ok := parseStudentID(w, r)
		if !ok {
			return
		}

		slog.Info("deleting student", slog.Int64("id", id))
		deletedId, err := storage.DeleteStudent(id)
		if err != nil {
			writeStorageError(w, "failed to delete student", id, err)
			return
		}

		slog.Info("student deleted successfully", slog.Int64("id", deletedId))
		response.WriteJson(w, http.StatusOK, map[string]any{
			"status": response.StatusOk,
			"id":     deletedId,
		})
	}
}
