package student

import (
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"log/slog"
	"net/http"
	"strconv"

	"github.com/Amit7903/studentapi/internal/storage"
	"github.com/Amit7903/studentapi/internal/types"
	"github.com/Amit7903/studentapi/internal/utils/response"
	"github.com/go-playground/validator/v10"
)

func New(storage storage.Storage) http.HandlerFunc {

	return func(w http.ResponseWriter, r *http.Request) {
		slog.Info("creating a student")

		var student types.Student

		err := json.NewDecoder(r.Body).Decode(&student)
		if errors.Is(err, io.EOF) {
			response.WriteJson(w, http.StatusBadRequest, response.GeneralError(err))
			return
		}
		if err != nil {
			response.WriteJson(w, http.StatusBadRequest, response.GeneralError(err))
			return
		}
		//request validate

		if err := validator.New().Struct(student); err != nil {

			validateErrs := err.(validator.ValidationErrors)
			response.WriteJson(w, http.StatusBadRequest, response.ValidationError(validateErrs))
			return
		}

		lastId, err := storage.CreateStudent(
			student.Name,
			student.Email,
			student.Age,
		)
		slog.Info("user created successfully", slog.String("user id", fmt.Sprint(lastId)))

		if err != nil {
			response.WriteJson(w, http.StatusInternalServerError, err)
			return
		}

		//w.Write([]byte("welcome to student api"))
		response.WriteJson(w, http.StatusCreated, map[string]int64{"id": lastId})
	}
}

func GetById(storage storage.Storage) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		id := r.PathValue("id")
		slog.Info("getting a student", slog.String("id", id))

		intId, err := strconv.ParseInt(id, 10, 64)
		if err != nil {
			response.WriteJson(w, http.StatusBadRequest, response.GeneralError(err))
			return
		}

		student, err := storage.GetStudentById(intId)

		if err != nil {
			slog.Error("error getting user", slog.String("id", id))
			response.WriteJson(w, http.StatusInternalServerError, response.GeneralError(err))
			return
		}

		response.WriteJson(w, http.StatusOK, student)
	}
}
func GetList(storage storage.Storage) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		slog.Info("getting all students")

		students, err := storage.GetStudents()
		if err != nil {
			response.WriteJson(w, http.StatusInternalServerError, err)
			return
		}

		response.WriteJson(w, http.StatusOK, students)
	}
}
func Update(storage storage.Storage) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {

		id := r.PathValue("id")

		intId, err := strconv.ParseInt(id, 10, 64)
		if err != nil || intId <= 0 {
			response.WriteJson(w, http.StatusBadRequest,
				response.GeneralError(fmt.Errorf("invalid student ID")))
			return
		}

		var student types.Student

		err = json.NewDecoder(r.Body).Decode(&student)
		if errors.Is(err, io.EOF) {
			response.WriteJson(w, http.StatusBadRequest,
				response.GeneralError(fmt.Errorf("empty body")))
			return
		}

		if err != nil {
			response.WriteJson(w, http.StatusBadRequest,
				response.GeneralError(err))
			return
		}

		if err := validator.New().Struct(student); err != nil {
			validateErrs := err.(validator.ValidationErrors)
			response.WriteJson(w, http.StatusBadRequest,
				response.ValidationError(validateErrs))
			return
		}

		rowsAffected, err := storage.UpdateStudent(
			intId,
			student.Name,
			student.Email,
			student.Age,
		)

		if err != nil {
			response.WriteJson(w, http.StatusInternalServerError,
				response.GeneralError(err))
			return
		}

		if rowsAffected == 0 {
			response.WriteJson(w, http.StatusNotFound,
				response.GeneralError(fmt.Errorf("student not found")))
			return
		}

		response.WriteJson(w, http.StatusOK,
			map[string]string{"message": "student updated successfully"})
	}
}
func Delete(storage storage.Storage) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {

		id := r.PathValue("id")

		intId, err := strconv.ParseInt(id, 10, 64)
		if err != nil || intId <= 0 {
			response.WriteJson(w, http.StatusBadRequest,
				response.GeneralError(fmt.Errorf("invalid student ID")))
			return
		}

		rowsAffected, err := storage.DeleteStudent(intId)

		if err != nil {
			response.WriteJson(w, http.StatusInternalServerError,
				response.GeneralError(err))
			return
		}

		if rowsAffected == 0 {
			response.WriteJson(w, http.StatusNotFound,
				response.GeneralError(fmt.Errorf("student not found")))
			return
		}

		response.WriteJson(w, http.StatusOK,
			map[string]string{"message": "student deleted successfully"})
	}
}
