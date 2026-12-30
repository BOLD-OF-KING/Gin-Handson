package middlewares

import (
	"net/http"

	"github.com/BOLD-OF-KING/Gin-Handson/utils"
	"github.com/gin-gonic/gin"
)

func Authentication(context *gin.Context) {
	token := context.Request.Header.Get("Authorization")

	err := utils.ValidateToken(token)

	if err != nil {

		context.AbortWithStatusJSON(http.StatusUnauthorized, gin.H{"message": err.Error()})
		return

	}

	context.Next()

}
