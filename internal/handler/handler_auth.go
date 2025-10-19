package handler

import (
	"api-presensi/helper"
	"api-presensi/internal/service"

	"github.com/gin-gonic/gin"
)

type LoginInput struct {
	Username string `json:"username" binding:"required"`
	Password string `json:"password" binding:"required"`
}

type handlerAuth struct {
	service service.ServiceUser
}

func NewHandlerAuth(service service.ServiceUser) *handlerAuth {
	return &handlerAuth{service}
}

func (h *handlerAuth) Login() gin.HandlerFunc {
	return func(c *gin.Context) {
		var input LoginInput

		// bind request body
		err := c.ShouldBindJSON(&input)
		if err != nil {
			helper.ErrorParsingRequestBody(c, err)
			return
		}

		token, err := h.service.Login(input.Username, input.Password)
		if err != nil {
			if err.Error() == "user tidak ditemukan" {
				helper.ErrorUsernameNotFound(c)
			}
			if err.Error() == "password salah" {
				helper.ErrorWrongPassword(c)
			}
			if err.Error() == "gagal generate token" {
				helper.ErrorGenerateToken(c)
			}
			return
		}

		// return response token
		helper.StatusSuksesGetData(c, token)
	}
}
