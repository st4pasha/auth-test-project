package handler

import (
	"encoding/json"
	"jwt-prohect/internal/dto"
	"jwt-prohect/internal/model"
	"jwt-prohect/internal/service"
	"net/http"
	"strings"
	"time"

	"github.com/go-chi/chi/v5"
	"github.com/go-chi/cors"
	"github.com/golang-jwt/jwt/v5"
)

var secretKey = []byte("secretKey")

func handleRegisterUser(w http.ResponseWriter, r *http.Request) {
	var input dto.UserDTO

	if err := json.NewDecoder(r.Body).Decode(&input); err != nil {
		http.Error(w, "Bad Request Error", http.StatusBadRequest)
		return
	}

	user, err := service.RegisterUser(input)

	if err != nil {
		http.Error(w, "Bad Request Error", http.StatusBadRequest)
		return
	}

	sendToken(user, w)
}

func handleLogin(w http.ResponseWriter, r *http.Request) {
	var input dto.UserDTO

	if err := json.NewDecoder(r.Body).Decode(&input); err != nil {
		http.Error(w, "Bad Request Error", http.StatusBadRequest)
		return
	}

	user, err := service.LoginUser(input.Username, input.Password)

	if err != nil {
		http.Error(w, "Bad Request Error", http.StatusBadRequest)
		return
	}

	sendToken(user, w)

}

func authMiddleware(next http.HandlerFunc) http.HandlerFunc {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		authHeader := r.Header.Get("Authorization")

		if authHeader == "" {
			http.Error(w, "Unauthorized", http.StatusUnauthorized)
			return
		}

		tokenStr, ok := strings.CutPrefix(authHeader, "Bearer ")

		if !ok || tokenStr == "" {
			http.Error(w, "Unauthorized", http.StatusUnauthorized)
			return
		}

		token, err := jwt.Parse(tokenStr, getSecretKey, jwt.WithValidMethods([]string{"HS256"}))

		if err != nil || !token.Valid {
			http.Error(w, "Unauthorized", http.StatusUnauthorized)
			return
		}

		next(w, r)

	})
}

// Приватная функция только с токеном
func handlePrivate(w http.ResponseWriter, r *http.Request) {
	if _, err := w.Write([]byte("Сообщение из приватной фцкнции только с токеном")); err != nil {
		http.Error(w, "Internal Server Error", http.StatusInternalServerError)
		return
	}
}

func sendToken(user model.User, w http.ResponseWriter) {
	claims := jwt.MapClaims{
		"user_id": user.ID,
		"exp":     time.Now().Add(24 * time.Hour).Unix(),
	}

	token := jwt.NewWithClaims(jwt.SigningMethodHS256, claims)

	tokenStr, err := token.SignedString(secretKey)

	if err != nil {
		http.Error(w, "Internal Server Error", http.StatusInternalServerError)
		return
	}

	if err := json.NewEncoder(w).Encode(&tokenStr); err != nil {
		http.Error(w, "Internal Server Error", http.StatusInternalServerError)
		return
	}
}

func getSecretKey(t *jwt.Token) (any, error) {
	return secretKey, nil
}

func RegisterHandlers() *chi.Mux {
	r := chi.NewRouter()

	r.Use(cors.Handler(cors.Options{
		AllowedOrigins: []string{"http://localhost:5173"},
		AllowedMethods: []string{"GET", "POST", "OPTIONS"},
		AllowedHeaders: []string{"Accept", "Authorization", "Content-Type", "X-CSRF-Token"},
	}))

	r.Post("/register", handleRegisterUser)
	r.Post("/login", handleLogin)
	r.Get("/private", authMiddleware(handlePrivate))

	return r
}
