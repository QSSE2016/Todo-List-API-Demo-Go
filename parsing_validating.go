package main

import (
	"fmt"
	"strconv"
	"uuid"
)

// So I couldn't find something like Zod for Go that isn't super cumbersome. So i'm gonna rather lazily write up my own parsing here
func parseGetTodosDto(page string, limit string, userId string) (GetTodosDto, error) {
	if page == "" {
		page = "0"
	}

	if limit == "" {
		limit = "20"
	}

	pageNumber, err := strconv.ParseInt(page, 10, 32)
	if err != nil {
		return GetTodosDto{}, err
	} else if pageNumber < 0 {
		return GetTodosDto{}, fmt.Errorf("Page must be >= 0.")
	}

	limitNumber, err := strconv.ParseInt(limit, 10, 32)
	if err != nil {
		return GetTodosDto{}, err
	} else if limitNumber < 0 {
		return GetTodosDto{}, fmt.Errorf("Limit must be >= 0.")
	}

	validId, err := uuid.Parse(userId)
	if err != nil {
		return GetTodosDto{}, err
	}

	return GetTodosDto{
		Page:   int32(pageNumber),
		Limit:  int32(limitNumber),
		UserId: validId,
	}, nil
}
