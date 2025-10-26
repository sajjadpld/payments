package utils

import (
	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
	"strconv"
)

func GetCurrentUserUUID(ctx *gin.Context) *uuid.UUID {
	if userUUID := ctx.GetHeader("X-USER-UUID"); userUUID != "" {
		userUuid, err := uuid.Parse(userUUID)
		if err != nil {
			return nil
		}
		return &userUuid
	}
	return nil
}

func GetCurrentUserID(ctx *gin.Context) *uint {
	if userId := ctx.GetHeader("userID"); userId != "" {
		n, err := strconv.Atoi(userId)
		if err != nil {
			return nil
		}
		userIdPtr := uint(n)
		return &userIdPtr
	}
	return nil
}
