package controller

import (
	"encoding/json"
	"extensao-api/models"
	"extensao-api/responses"
	"io"
	"net/http"
	"strconv"

	"github.com/gorilla/mux"
)

var users []models.Users

func CreateUser(w http.ResponseWriter, r *http.Request) {
	bodyRequest, err := io.ReadAll(r.Body)
	if err != nil {
		responses.Err(w, http.StatusUnprocessableEntity, err)
		return
	}

	var newUser models.Users
	if err = json.Unmarshal(bodyRequest, &newUser); err != nil {
		responses.Err(w, http.StatusBadRequest, err)
		return
	}

	if err = newUser.Prepare("create"); err != nil {
		responses.Err(w, http.StatusBadRequest, err)
		return
	}

	newUser.ID = int8(len(users) + 1)

	users = append(users, newUser)

	responses.JSON(w, http.StatusCreated, newUser)
}

func FetchUser(writer http.ResponseWriter, request *http.Request) {
	responses.JSON(writer, http.StatusOK, users)
}

func UpdateUser(writer http.ResponseWriter, request *http.Request) {

	params := mux.Vars(request)

	userID, err := strconv.Atoi(params["userID"])
	if err != nil {
		responses.Err(writer, http.StatusBadRequest, err)
		return
	}

	bodyRequest, err := io.ReadAll(request.Body)
	if err != nil {
		responses.Err(writer, http.StatusUnprocessableEntity, err)
		return
	}

	var updatedUser models.Users

	if err = json.Unmarshal(bodyRequest, &updatedUser); err != nil {
		responses.Err(writer, http.StatusBadRequest, err)
		return
	}

	if err = updatedUser.Prepare("update"); err != nil {
		responses.Err(writer, http.StatusBadRequest, err)
		return
	}

	for index, user := range users {
		if int(user.ID) == userID {
			updatedUser.ID = user.ID
			users[index] = updatedUser
			responses.JSON(writer, http.StatusOK, updatedUser)
			return
		}
	}

	responses.JSON(writer, http.StatusNotFound, "Usuário não encontrado")
}

func DeleteUser(writer http.ResponseWriter, request *http.Request) {

	params := mux.Vars(request)

	userID, err := strconv.Atoi(params["userID"])
	if err != nil {
		responses.Err(writer, http.StatusBadRequest, err)
		return
	}

	for index, user := range users {
		if int(user.ID) == userID {
			users = append(users[:index], users[index+1:]...)
			responses.JSON(writer, http.StatusOK, "Usuário deletado com sucesso")
			return
		}
	}

	responses.JSON(writer, http.StatusNotFound, "Usuário não encontrado")
}
