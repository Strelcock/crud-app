package server

import (
	"autocrud/internal/auth"
	"autocrud/internal/domain/parts"
	"autocrud/internal/domain/users"
	"autocrud/internal/usecase/userservice"
	"context"
	"encoding/json"
	"log"
	"net/http"
	"strconv"
	"strings"

	"github.com/go-chi/chi/v5"
)

type contextKey string

const userIDKey contextKey = "user_id"

func authMiddleware(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		authHeader := r.Header.Get("Authorization")
		if authHeader == "" {
			http.Error(w, "unauthorized", http.StatusUnauthorized)
			return
		}

		token := strings.TrimPrefix(authHeader, "Bearer ")
		if token == authHeader || token == "" {
			http.Error(w, "invalid token format", http.StatusUnauthorized)
			return
		}

		userID, err := auth.ValidateToken(token)
		if err != nil {
			http.Error(w, "invalid token", http.StatusUnauthorized)
			return
		}

		ctx := context.WithValue(r.Context(), userIDKey, userID)
		next.ServeHTTP(w, r.WithContext(ctx))
	})
}

func getUserID(ctx context.Context) int64 {
	userID, ok := ctx.Value(userIDKey).(int64)
	if !ok {
		return 0
	}
	return userID
}

func Listen(r *chi.Mux, srv IPartsService, userSrv *userservice.Service) {
	r.Post("/auth/login", func(w http.ResponseWriter, r *http.Request) {
		var req LoginRequest
		if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
			http.Error(w, err.Error(), http.StatusBadRequest)
			return
		}

		user, err := userSrv.Authenticate(r.Context(), req.Email, req.Password)
		if err != nil {
			http.Error(w, err.Error(), http.StatusUnauthorized)
			return
		}

		// Генерируем JWT токен
		token, err := auth.GenerateToken(user.ID)
		if err != nil {
			http.Error(w, "token generation failed", http.StatusInternalServerError)
			return
		}

		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(map[string]interface{}{
			"token": token,
			"user":  user,
		})
	})

	r.Post("/users", func(w http.ResponseWriter, r *http.Request) {
		var req CreateUserRequest
		if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
			http.Error(w, err.Error(), http.StatusBadRequest)
			return
		}

		user := &users.User{
			Email:    req.Email,
			FullName: req.FullName,
			Phone:    req.Phone,
			Role:     users.UserRole(req.Role),
		}

		createdUser, err := userSrv.Create(r.Context(), user, req.Password)
		if err != nil {
			http.Error(w, err.Error(), http.StatusInternalServerError)
			return
		}

		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusCreated)
		json.NewEncoder(w).Encode(createdUser)
	})
	r.Group(func(r chi.Router) {
		r.Use(authMiddleware)

		r.Get("/parts", func(w http.ResponseWriter, r *http.Request) {
			userID := getUserID(r.Context())
			parts := srv.GetAll(userID)
			w.Header().Set("Content-Type", "application/json")
			json.NewEncoder(w).Encode(parts)
		})

		r.Get("/part/{id}", func(w http.ResponseWriter, r *http.Request) {
			userID := getUserID(r.Context())
			id := chi.URLParam(r, "id")

			part, err := srv.FindById(id, userID)
			if err != nil {
				http.Error(w, err.Error(), http.StatusBadRequest)
				return
			}
			log.Println("server: ", part)

			log.Printf("GET: Image len %d bytes\n", len(part.Image))
			w.Header().Set("Content-Type", "application/json")
			json.NewEncoder(w).Encode(part)
		})

		r.Post("/part", func(w http.ResponseWriter, r *http.Request) {
			userID := getUserID(r.Context())

			var rq CreateRequest
			if err := json.NewDecoder(r.Body).Decode(&rq); err != nil {
				http.Error(w, err.Error(), http.StatusBadRequest)
				return
			}

			log.Printf("POST: Image len %d bytes\n", len(rq.Image))
			part := parts.New(rq.Id, rq.Name, rq.Image, userID)
			part.User = userID

			if err := srv.Create(part); err != nil {
				http.Error(w, err.Error(), http.StatusInternalServerError)
				return
			}

			w.Header().Set("Content-Type", "application/json")
			w.WriteHeader(http.StatusCreated)
			json.NewEncoder(w).Encode(map[string]string{"message": "Created"})
		})

		r.Delete("/part/{id}", func(w http.ResponseWriter, r *http.Request) {
			id := chi.URLParam(r, "id")

			if err := srv.Delete(id); err != nil {
				http.Error(w, err.Error(), http.StatusInternalServerError)
				return
			}

			w.Header().Set("Content-Type", "application/json")
			json.NewEncoder(w).Encode(map[string]string{"message": "Deleted"})
		})

		r.Put("/part", func(w http.ResponseWriter, r *http.Request) {
			userID := getUserID(r.Context())

			var rq CreateRequest
			if err := json.NewDecoder(r.Body).Decode(&rq); err != nil {
				http.Error(w, err.Error(), http.StatusBadRequest)
				return
			}

			part := parts.New(rq.Id, rq.Name, rq.Image, userID)
			part.User = userID

			if err := srv.Update(part); err != nil {
				http.Error(w, err.Error(), http.StatusInternalServerError)
				return
			}

			w.Header().Set("Content-Type", "application/json")
			json.NewEncoder(w).Encode(map[string]string{"message": "Updated"})
		})

		r.Get("/users/{email}", func(w http.ResponseWriter, r *http.Request) {
			email := chi.URLParam(r, "email")

			user, err := userSrv.GetByEmail(r.Context(), email)
			if err != nil {
				http.Error(w, err.Error(), http.StatusNotFound)
				return
			}

			w.Header().Set("Content-Type", "application/json")
			json.NewEncoder(w).Encode(user)
		})

		r.Get("/users", func(w http.ResponseWriter, r *http.Request) {
			limitStr := r.URL.Query().Get("limit")
			offsetStr := r.URL.Query().Get("offset")

			limit := 10
			offset := 0

			if limitStr != "" {
				limit, _ = strconv.Atoi(limitStr)
			}
			if offsetStr != "" {
				offset, _ = strconv.Atoi(offsetStr)
			}

			users, err := userSrv.List(r.Context(), limit, offset)
			if err != nil {
				http.Error(w, err.Error(), http.StatusInternalServerError)
				return
			}

			w.Header().Set("Content-Type", "application/json")
			json.NewEncoder(w).Encode(users)
		})

		r.Put("/users", func(w http.ResponseWriter, r *http.Request) {
			var req UpdateUserRequest
			if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
				http.Error(w, err.Error(), http.StatusBadRequest)
				return
			}

			user := &users.User{
				ID:       req.ID,
				Email:    req.Email,
				FullName: req.FullName,
				Phone:    req.Phone,
				Role:     users.UserRole(req.Role),
				IsActive: req.IsActive,
			}

			if err := userSrv.Update(r.Context(), user); err != nil {
				http.Error(w, err.Error(), http.StatusInternalServerError)
				return
			}

			w.Header().Set("Content-Type", "application/json")
			json.NewEncoder(w).Encode(map[string]string{"message": "Updated"})
		})

		r.Delete("/users/{id}", func(w http.ResponseWriter, r *http.Request) {
			idStr := chi.URLParam(r, "id")
			id, err := strconv.ParseInt(idStr, 10, 64)
			if err != nil {
				http.Error(w, "invalid id", http.StatusBadRequest)
				return
			}

			if err := userSrv.Delete(r.Context(), id); err != nil {
				http.Error(w, err.Error(), http.StatusInternalServerError)
				return
			}

			w.Header().Set("Content-Type", "application/json")
			json.NewEncoder(w).Encode(map[string]string{"message": "Deleted"})
		})
	})

	log.Println("Server is listening on :8080")
	http.ListenAndServe(":8080", r)
}
