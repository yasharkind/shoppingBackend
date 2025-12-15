package middlewares

import (
	"fmt"
	"log"
	"main/base/appconfig"
	"main/service"
	"strings"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/golang-jwt/jwt/v5"
)

func Logger() gin.HandlerFunc {
	return gin.LoggerWithFormatter(func(param gin.LogFormatterParams) string {
		return fmt.Sprintf("%d %s %s %d\n",
		param.Latency,
		param.ClientIP,
		param.Method,
		param.Path,
		param.StatusCode,
	)
	})
}

func Cors() gin.HandlerFunc {
	return func(c *gin.Context) {
        c.Writer.Header().Set("Access-Control-Allow-Origin", "*")
        c.Writer.Header().Set("Access-Control-Allow-Credentials", "true")
        c.Writer.Header().Set("Access-Control-Allow-Headers", "Content-Type, Content-Length, Accept-Encoding, X-CSRF-Token, Authorization, accept, origin, Cache-Control, X-Requested-With")
        c.Writer.Header().Set("Access-Control-Allow-Methods", "POST, OPTIONS, GET, PUT")

        if c.Request.Method == "OPTIONS" {
            c.AbortWithStatus(204)
            return
        }

        c.Next()
    }
}

func Validate(config *appconfig.Config, userservice service.UserService) gin.HandlerFunc { // middleware to set user from auth header
	
	return func(c *gin.Context) {
		cookie := c.Request.Header["Authorization"]
		if cookie == nil {
			c.Next()
			return
		}
		token, err := jwt.Parse(strings.Join(cookie, ""), func(token *jwt.Token) (interface{}, error) {
			if _,ok := token.Method.(*jwt.SigningMethodHMAC); !ok {
				return nil, fmt.Errorf("unexpected signing method %v", token.Header["alg"])
			}
	
			return config.Secret, nil;
		})
		claims, _ := token.Claims.(jwt.MapClaims)
	
		user, err := userservice.FindById(int(claims["sub"].(float64)))
		if err != nil {
			log.Printf("validate error %s", err)
		}
		expired := claims["exp"].(float64) >= float64(time.Now().Unix())
		if user != nil && !expired {
			c.Set("user", user)
		}

		c.Next()
	}
}
