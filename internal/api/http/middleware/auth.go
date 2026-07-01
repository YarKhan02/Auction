package middleware

import (
	"context"
	"net/http"
	"strings"

	"github.com/MicahParks/keyfunc/v3"
	"github.com/gin-gonic/gin"
	"github.com/golang-jwt/jwt/v5"
)

const (
	AuthServerURL 	= "http://localhost:8080"
	AppClientID 	= "event-driven-auction"
	JWTIssuer		= "auth.shoukan-labs.com"
)

var jwks keyfunc.Keyfunc

func InitJWKS() error {
	var err error

	jwks, err = keyfunc.NewDefaultCtx(context.TODO(), []string{AuthServerURL + "/.well-known/jwks.json"})

	if err != nil {
		return err
	}

	return nil
}

type User struct {
	ID          string   `json:"id"`
	Email       string   `json:"email"`
	GlobalRoles []string `json:"global_roles"`
	AppRoles    []string `json:"app_roles"`
	JTI         string   `json:"jti"`
}

func VerifyToken() gin.HandlerFunc {
	return func (c *gin.Context) {
		authHeader := c.GetHeader("Authorization")

		if authHeader == "" {
			c.JSON(http.StatusUnauthorized, gin.H{
				"error": "missing authorization header",
			})
			c.Abort()
			return
		}

		if !strings.HasPrefix(authHeader, "Bearer ") {
			c.JSON(http.StatusUnauthorized, gin.H{
				"error": "invalid authorization header",
			})
			c.Abort()
			return
		}

		tokenString := strings.TrimPrefix(authHeader, "Bearer ")

		token, err := jwt.Parse(tokenString,
			jwks.Keyfunc,
			jwt.WithIssuer(JWTIssuer),
			jwt.WithValidMethods([]string{"RS256"}),
		)

		if err != nil {
			if strings.Contains(err.Error(), "token is expired") {
				c.JSON(http.StatusUnauthorized, gin.H{
					"error": "token expired",
				})
				c.Abort()
				return
			}

			c.JSON(http.StatusUnauthorized, gin.H{
				"error": "invalid token",
			})
			c.Abort()
			return
		}

		claims, ok := token.Claims.(jwt.MapClaims)
		if !ok {
			c.JSON(http.StatusUnauthorized, gin.H{
					"error": "invalid token",
			})
			c.Abort()
			return
		}

		clientID, ok := claims["client_id"].(string)
		if !ok || clientID != AppClientID {
			c.JSON(http.StatusUnauthorized, gin.H{
					"error": "invalid token",
			})
			c.Abort()
			return
		}

		var globalRoles []string
		
		if roles, ok := claims["global_roles"].([]interface{}); ok {
			for _, role := range roles {
				if r, ok := role.(string); ok {
					globalRoles = append(globalRoles, r)
				}
			}
		}

		var appRoles []string

		if apps, ok := claims["apps"].(map[string]interface{}); ok {

			if appRoleList, ok := apps[AppClientID].([]interface{}); ok {

				for _, role := range appRoleList {
					if r, ok := role.(string); ok {
						appRoles = append(appRoles, r)
					}
				}
			}
		}

		user := User{
			ID: claims["sub"].(string),
			Email: claims["email"].(string),
			GlobalRoles: globalRoles,
			AppRoles: appRoles,
			JTI: getStringClaims(claims, "jti"),
		}

		c.Set("user", user)
		c.Next()
	}
}

func getStringClaims(claims jwt.MapClaims, key string) string {
	val, ok := claims[key].(string)
	if !ok {
		return ""
	}
	return val
}