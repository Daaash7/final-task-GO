package api

import (
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"net/http"
	"os"
	"time"

	"github.com/golang-jwt/jwt/v4"
)

type signinReq struct {
	Password string `json:"password"`
}

type signinResp struct {
	Token string `json:"token,omitempty"`
	Error string `json:"error,omitempty"`
}

const tokenCookieName = "token"

func sha256hex(s string) string {
	h := sha256.Sum256([]byte(s))
	return hex.EncodeToString(h[:])
}

func makeToken(password string) (string, error) {
	exp := time.Now().Add(8 * time.Hour).Unix()
	claims := jwt.MapClaims{
		"pwdhash": sha256hex(password),
		"exp":     exp,
		"iat":     time.Now().Unix(),
	}
	token := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)

	signKey := os.Getenv("TODO_JWT_SECRET")
	if signKey == "" {
		signKey = "todo-default-signing-key"
	}
	return token.SignedString([]byte(signKey))
}

func validateToken(tokenStr string) bool {
	pass := os.Getenv("TODO_PASSWORD")
	if pass == "" {
		return true
	}

	signKey := os.Getenv("TODO_JWT_SECRET")
	if signKey == "" {
		signKey = "todo-default-signing-key"
	}

	tok, err := jwt.Parse(tokenStr, func(t *jwt.Token) (interface{}, error) {
		if _, ok := t.Method.(*jwt.SigningMethodHMAC); !ok {
			return nil, jwt.ErrTokenMalformed
		}
		return []byte(signKey), nil
	})
	if err != nil || !tok.Valid {
		return false
	}

	claims, ok := tok.Claims.(jwt.MapClaims)
	if !ok {
		return false
	}

	ph, ok := claims["pwdhash"].(string)
	if !ok || ph == "" {
		return false
	}

	return ph == sha256hex(pass)
}

func signinHandler(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		w.WriteHeader(http.StatusMethodNotAllowed)
		return
	}

	var req signinReq
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeJson(w, signinResp{Error: "invalid request"})
		return
	}

	pass := os.Getenv("TODO_PASSWORD")
	if pass == "" {
		writeJson(w, signinResp{Token: ""})
		return
	}

	if req.Password != pass {
		writeJson(w, signinResp{Error: "Invalid password"})
		return
	}

	tokenStr, err := makeToken(req.Password)
	if err != nil {
		writeJson(w, signinResp{Error: "token generation error"})
		return
	}

	writeJson(w, signinResp{Token: tokenStr})
}

func auth(next http.HandlerFunc) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		pass := os.Getenv("TODO_PASSWORD")
		if pass == "" {
			next(w, r)
			return
		}

		c, err := r.Cookie(tokenCookieName)
		if err != nil || c.Value == "" {
			http.Error(w, "Authentication required", http.StatusUnauthorized)
			return
		}
		if !validateToken(c.Value) {
			http.Error(w, "Authentication required", http.StatusUnauthorized)
			return
		}
		next(w, r)
	}
}
