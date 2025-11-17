package middlewares

import (
	"cicd-service/models"
	"github.com/gin-gonic/gin"
	"log"
	"net/http"
)

func Recovery() gin.HandlerFunc {
	return func(c *gin.Context) {
		f := func() {
			if r := recover(); r != nil {
				log.Printf(" this panic: %v\n", r)
				models.ReturnError(c, http.StatusBadRequest, false, errorToString(r))
				return
			}
		}
		defer f()
		c.Next()
	}
}

func errorToString(r interface{}) string {
	switch v := r.(type) {
	case error:
		return v.Error()
	default:
		return r.(string)
	}
}
