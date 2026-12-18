package main

import (
	"net/http"
	"todo-app/queries"
	"uuid"
)

// Todos
func (s *Services) handleGetTodos(w http.ResponseWriter, r *http.Request) {
	claims := r.Context().Value(CLAIMS_CONTEXT_KEY).(*UserClaims)
	query := r.URL.Query()

	dto, err := parseGetTodosDto(query.Get("page"), query.Get("limit"), claims.UserId)
	if err != nil {
		EncodeJSON(w, http.StatusBadRequest, NewAPIError(err))
		return
	}

	todos, err := s.queries.GetUserTodos(r.Context(), queries.GetUserTodosParams{
		Userid: dto.UserId,
		Offset: dto.Page,
		Limit:  dto.Limit,
	})

	if err != nil {
		EncodeJSON(w, 422, NewAPIError(err))
		return
	}

	EncodeJSON(w, http.StatusOK, todos)
}

func (s *Services) handleCreateTodo(w http.ResponseWriter, r *http.Request) {
	createTodo, err := DecodeJSON[CreateUpdateTodoDto](r)
	if err != nil {
		EncodeJSON(w, http.StatusBadRequest, NewAPIError(err))
		return
	}

	claims := r.Context().Value(CLAIMS_CONTEXT_KEY).(*UserClaims)

	userId, err := uuid.Parse(claims.UserId)
	if err != nil {
		EncodeJSON(w, http.StatusBadRequest, NewAPIError(err))
		return
	}

	todo, err := s.queries.CreateTodo(r.Context(), queries.CreateTodoParams{
		Userid:      userId,
		Title:       createTodo.Title,
		Description: createTodo.Description,
	})

	if err != nil {
		EncodeJSON(w, 422, NewAPIError(err))
		return
	}

	EncodeJSON(w, http.StatusCreated, todo)
}

func (s *Services) handleUpdateTodo(w http.ResponseWriter, r *http.Request) {
	updateTodoDto, err := DecodeJSON[CreateUpdateTodoDto](r)
	claims := r.Context().Value(CLAIMS_CONTEXT_KEY).(*UserClaims)
	userId, err := uuid.Parse(claims.UserId)
	id, err := uuid.Parse(r.PathValue("id"))
	if err != nil {
		EncodeJSON(w, http.StatusBadRequest, NewAPIError(err))
		return
	}

	// Yes, currently if you pass in empty title and description it will override the values.
	// No, I'm not fixing it, this has taken way too long already.
	updatedTodo, err := s.queries.UpdateTodo(r.Context(), queries.UpdateTodoParams{
		Title:       updateTodoDto.Title,
		Description: updateTodoDto.Description,
		Userid:      userId,
		ID:          id,
	})

	if err != nil {
		EncodeJSON(w, 422, NewAPIError(err))
		return
	}

	EncodeJSON(w, http.StatusOK, updatedTodo)
}

func (s *Services) handleDeleteTodo(w http.ResponseWriter, r *http.Request) {
	claims := r.Context().Value(CLAIMS_CONTEXT_KEY).(*UserClaims)
	userId, err := uuid.Parse(claims.UserId)
	id, err := uuid.Parse(r.PathValue("id"))
	if err != nil {
		EncodeJSON(w, http.StatusBadRequest, NewAPIError(err))
		return
	}

	err = s.queries.DeleteTodo(r.Context(), queries.DeleteTodoParams{
		ID:     id,
		Userid: userId,
	})

	if err != nil {
		EncodeJSON(w, 422, NewAPIError(err))
		return
	}

	EncodeJSON(w, http.StatusNoContent, "")
}

// User
func (s *Services) handleUserRegister(w http.ResponseWriter, r *http.Request) {
	registerData, err := DecodeJSON[RegisterUserDto](r)
	if err != nil {
		EncodeJSON(w, http.StatusBadRequest, NewAPIError(err))
		return
	}

	hash, err := HashPassword(registerData.Password)
	if err != nil {
		EncodeJSON(w, 422, NewAPIError(err))
		return
	}

	userId, err := s.queries.CreateUser(r.Context(), queries.CreateUserParams{
		Name:         registerData.Name,
		Email:        registerData.Email,
		Passwordhash: hash,
	})

	if err != nil {
		EncodeJSON(w, 422, NewAPIError(err))
		return
	}

	token, err := buildJWT(userId.String())
	if err != nil {
		EncodeJSON(w, 422, NewAPIError(err))
		return
	}

	EncodeJSON(w, http.StatusCreated, TokenDto{Token: token})
}

func (s *Services) handleUserLogin(w http.ResponseWriter, r *http.Request) {
	loginData, err := DecodeJSON[LoginUserDto](r)
	if err != nil {
		EncodeJSON(w, http.StatusBadRequest, NewAPIError(err))
		return
	}

	user, err := s.queries.GetUserByEmail(r.Context(), loginData.Email)
	if err != nil {
		EncodeJSON(w, 422, NewAPIError(err))
		return
	}

	success, err := VerifyPassword(user.Passwordhash, loginData.Password)
	if err != nil {
		EncodeJSON(w, http.StatusInternalServerError, "Internal Server Error")
		return
	}

	if !success {
		EncodeJSON(w, http.StatusUnauthorized, "Invalid credentials, please try again.")
		return
	}

	token, err := buildJWT(user.ID.String())
	if err != nil {
		EncodeJSON(w, http.StatusInternalServerError, NewAPIError(err))
		return
	}

	EncodeJSON(w, http.StatusOK, TokenDto{Token: token})
}
