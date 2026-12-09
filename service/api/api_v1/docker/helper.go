package docker

import (
	"strings"

	"sun-panel/global"
	"sun-panel/models"

	"github.com/gin-gonic/gin"
)

func ensureDockerWriteAllowed(c *gin.Context) bool {
	return true
}

func getAdminFromCToken(cToken string) (models.User, bool) {
	cToken = strings.TrimSpace(cToken)
	if cToken == "" {
		return models.User{}, false
	}
	token, ok := global.CUserToken.Get(cToken)
	if !ok || token == "" {
		return models.User{}, false
	}
	if user, ok := global.UserToken.Get(token); ok {
		return user, user.Role == 1
	}
	mUser := models.User{}
	user, err := mUser.GetUserInfoByToken(token)
	if err != nil {
		return models.User{}, false
	}
	global.UserToken.SetDefault(token, user)
	global.CUserToken.SetDefault(cToken, token)
	return user, user.Role == 1
}
