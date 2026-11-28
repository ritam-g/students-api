package student

import (
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"log/slog"
	"net/http"

	"github.com/go-playground/validator/v10"
	"github.com/ritam-g/students-api/internal/storage"
	"github.com/ritam-g/students-api/internal/types"
	"github.com/ritam-g/students-api/internal/utils/response"
)

func New(storage storage.Storage) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		var stu types.Stuendt

		err := json.NewDecoder(r.Body).Decode(&stu)
		slog.Info("creating a student details ")
		if errors.Is(err, io.EOF) {
			response.WriteJson(w, http.StatusBadRequest, response.GeneralError(fmt.Errorf("empty body")))
			return
		}

		if err != nil {
			response.WriteJson(w, http.StatusBadRequest, response.GeneralError(err))
			return
		}

		//requrest validation

		if err := validator.New().Struct(stu); err != nil {
			response.WriteJson(w, http.StatusBadRequest, response.ValidationError(err.(validator.ValidationErrors)))
			return
		}

		lastId, err := storage.CreateStudent(
			stu.Name,
			stu.Email,
			stu.Age,
		)
		slog.Info("user created sucessful ly ",slog.String("use rId",fmt.Sprint(lastId)))
		 if  err!=nil {
			response.WriteJson(w,http.StatusInternalServerError,err)
		}

		response.WriteJson(w, http.StatusCreated, map[string]int64{"id": lastId})
	}
}
