// 跨域中间件
package middleware

import (
	"github.com/gin-gonic/gin"
	"net/http"
)

// origin := c.GetHeader("Origin")
// // 白名单校验（重要！防止任意 origin 被反射）
// allowed := map[string]bool{
// "https://your-frontend.com":     true,
// "http://localhost:3000":         true,
// "https://staging.yourapp.dev":   true,
// }
//
// if allowed[origin] {
// c.Header("Access-Control-Allow-Origin", origin)
// c.Header("Access-Control-Allow-Credentials", "true")
// } else {
// // 可选：拒绝非法 origin
// c.AbortWithStatus(http.StatusForbidden)
// return
// }
func Cors() gin.HandlerFunc {
	return func(c *gin.Context) {
		method := c.Request.Method
		c.Header("Access-Control-Allow-Origin", "*")
		c.Header("Access-Control-Allow-Methods", "POST, GET, OPTIONS")
		c.Header("Access-Control-Allow-Headers", "Content-Type, AccessToken, X-CSRF-Token, Authorization, Token")
		c.Header("Access-Control-Allow-Credentials", "true")
		c.Header("Access-Control-Expose-Headers", "Content-Length, Access-Control-Allow-Origin, Access-Control-Allow-Headers, Content-Type")
		if method == "OPTIONS" {
			c.AbortWithStatus(http.StatusNoContent)
		}
		c.Next()
	}
}
