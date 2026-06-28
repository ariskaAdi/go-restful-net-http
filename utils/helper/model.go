package helper

import (
	"ariskaAdi/go-restful-api/internal/dto"
	"ariskaAdi/go-restful-api/internal/entity"
)

func ToUserResponse(user entity.User) dto.WebResponse {
	return dto.WebResponse{
		Code:   200,
		Status: "ok",
		Data: dto.UserResponse{
			Id:        user.Id,
			Name:      user.Name,
			CreatedAt: user.CreatedAt,
			UpdatedAt: user.UpdatedAt,
		},
	}
}

func ToUserResponses(users []*entity.User) []dto.WebResponse {
	var userResponses []dto.WebResponse
	for _, user := range users {
		userResponses = append(userResponses, ToUserResponse(*user))
	}
	return userResponses
}
