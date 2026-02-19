package utils

import (
	"github.com/gin-gonic/gin"
)

func ResponseError(c *gin.Context, status int, err string) {
	c.Header("Content-Type", "application/json")
	c.JSON(status, gin.H{"success": false, "error": err})

}

func ResponseSuccess(c *gin.Context, status int, data interface{}) {
	c.Header("Content-Type", "application/json")
	c.JSON(status, gin.H{"success": true, "error": nil, "data": data})
}
