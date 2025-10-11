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

var (
	cfgPassword string
	cfgSignKey  string
	cfgAuthOn   bool
)

func init() {
	cfgPassword = os.Getenv("TODO_PASSWORD")
	cfgSignKey = os.Getenv("TODO_JWT_SECRET")
	if cfgSignKey == "" {
		cfgSignKey = "todo-default-signing-key"
	}
	cfgAuthOn = cfgPassword != ""
}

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
	return token.SignedString([]byte(cfgSignKey))
}

func validateToken(tokenStr string) bool {
	if !cfgAuthOn {
		return true
	}

	tok, err := jwt.Parse(tokenStr, func(t *jwt.Token) (interface{}, error) {
		if _, ok := t.Method.(*jwt.SigningMethodHMAC); !ok {
			return nil, jwt.ErrTokenMalformed
		}
		return []byte(cfgSignKey), nil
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

	return ph == sha256hex(cfgPassword)
}

func signinHandler(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		w.WriteHeader(http.StatusMethodNotAllowed)
		return
	}

	var req signinReq
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		_ = writeJson(w, http.StatusBadRequest, signinResp{Error: "invalid request"})
		return
	}

	if !cfgAuthOn {
		_ = writeJson(w, http.StatusOK, signinResp{Token: ""})
		return
	}

	if req.Password != cfgPassword {
		_ = writeJson(w, http.StatusUnauthorized, signinResp{Error: "Invalid password"})
		return
	}

	tokenStr, err := makeToken(req.Password)
	if err != nil {
		_ = writeJson(w, http.StatusInternalServerError, signinResp{Error: "token generation error"})
		return
	}

	_ = writeJson(w, http.StatusOK, signinResp{Token: tokenStr})
}

func auth(next http.HandlerFunc) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		if !cfgAuthOn {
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
