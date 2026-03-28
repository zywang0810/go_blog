package middlewares

import (
	"blog/views"
	"net/http"
	"encoding/json"
)

// AuthMiddleware是一个HTTP中间件函数，用于验证请求的Authorization头中的token是否有效
func AuthMiddleware(next http.HandlerFunc) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		// 1.从请求头中获取token
		token := r.Header.Get("Authorization")
		if token == "" {
			response := map[string]string{"error": "Unauthorized: missing token"}
			w.WriteHeader(http.StatusUnauthorized)
			json.NewEncoder(w).Encode(response)
			return
		}
		// 2.验证token的有效性，解析出claims（载荷数据），并从中获取username字段，验证是否存在且非空。这里我们复用了views/jwt.go里已经实现的ParseJWTClaims函数，避免重复代码。
		claims, err := views.ParseJWTClaims(token)
		if err != nil {
			response:= map[string]string{"error": "Invalid token: " + err.Error()}
			w.WriteHeader(http.StatusUnauthorized)
			json.NewEncoder(w).Encode(response)
			return
		}
		username, ok := claims["username"].(string)
		if !ok || username == "" {
			response := map[string]string{"error": "Unauthorized"}
			w.WriteHeader(http.StatusUnauthorized)
			json.NewEncoder(w).Encode(response)
			return
		}
		// 3.调用下一个处理函数
		next.ServeHTTP(w, r)
	}
}