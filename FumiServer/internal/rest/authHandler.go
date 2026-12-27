package rest

import (
	"FumiServer/internal/database"
	"FumiServer/internal/helper"
	"FumiServer/internal/logHandler"
	"FumiServer/internal/models"
	"errors"
	"net/http"
	"strings"

	"github.com/google/uuid"
	"golang.org/x/crypto/bcrypt"
)

func (s *Server) RegisterHandler(w http.ResponseWriter, r *http.Request) {
	var u models.User
	if !helper.ReadJSON(w, r, &u) {
		return
	}

	u.FirstName = strings.TrimSpace(u.FirstName)
	u.LastName = strings.TrimSpace(u.LastName)
	u.Username = strings.TrimSpace(u.Username)
	u.Email = strings.ToLower(strings.TrimSpace(u.Email))
	u.Group = strings.TrimSpace(u.Group)

	if !helper.HasLength(u.FirstName, 1, 50) || !helper.HasLength(u.LastName, 1, 50) {
		http.Error(w, "Ім'я та прізвище мають містити від 1 до 50 символів", http.StatusBadRequest)
		return
	}
	if !helper.HasLength(u.Username, 3, 32) {
		http.Error(w, "Логін має містити від 3 до 32 символів", http.StatusBadRequest)
		return
	}
	if !helper.IsValidEmail(u.Email) {
		http.Error(w, "Дозволена лише пошта @nure.ua", http.StatusBadRequest)
		return
	}
	if !helper.IsValidGroup(u.Group) {
		http.Error(w, "Неправильний номер групи", http.StatusBadRequest)
		return
	}
	if !helper.IsValidPassword(u.Password) {
		http.Error(w, "Пароль має містити щонайменше 8 символів і не більше 72 байтів", http.StatusBadRequest)
		return
	}

	userID, err := uuid.NewV7()
	if err != nil {
		helper.InternalError(w)
		return
	}

	passwordHash, err := bcrypt.GenerateFromPassword([]byte(u.Password), bcrypt.DefaultCost)
	if err != nil {
		logHandler.Critical("Не вдалося захешувати пароль", "", err)
		helper.InternalError(w)
		return
	}

	u.ID = userID
	u.Password = string(passwordHash)
	chatID, err := database.CreateUser(r.Context(), s.DB, u)
	if err != nil {
		if errors.Is(err, database.ErrUserExists) {
			http.Error(w, err.Error(), http.StatusConflict)
			return
		}
		logHandler.Critical("Не вдалося зареєструвати користувача", "", err)
		helper.InternalError(w)
		return
	}

	logHandler.Info("Користувач зареєструвався", userID.String())
	s.notifyMembers(r.Context(), chatID, "members")
	w.WriteHeader(http.StatusCreated)
}

func (s *Server) LoginHandler(w http.ResponseWriter, r *http.Request) {
	var req models.LoginRequest
	if !helper.ReadJSON(w, r, &req) {
		return
	}

	req.Email = strings.ToLower(strings.TrimSpace(req.Email))
	if req.Email == "" || req.Password == "" {
		http.Error(w, "Потрібні пошта та пароль", http.StatusBadRequest)
		return
	}

	userID, username, err := database.CheckPassword(r.Context(), s.DB, &req)
	if errors.Is(err, database.ErrInvalidCredentials) {
		logHandler.Warning("Невдала спроба входу з адреси "+r.RemoteAddr, "", err)
		http.Error(w, "Неправильна пошта або пароль", http.StatusUnauthorized)
		return
	}
	if err != nil {
		logHandler.Critical("Не вдалося перевірити пошту та пароль", "", err)
		helper.InternalError(w)
		return
	}

	token, err := helper.CreateToken(userID.String(), s.JWTSecret)
	if err != nil {
		logHandler.Critical("Не вдалося підписати токен", userID.String(), err)
		helper.InternalError(w)
		return
	}

	logHandler.Info("Користувач увійшов", userID.String())
	response := models.LoginResponse{Token: token, UserID: userID.String(), Username: username}
	helper.WriteJSON(w, response)
}

func (s *Server) ChangePasswordHandler(w http.ResponseWriter, r *http.Request, currentUserID string) {
	var req models.ChangePasswordRequest
	if !helper.ReadJSON(w, r, &req) {
		return
	}
	if !helper.IsValidPassword(req.NewPassword) {
		http.Error(w, "Пароль має містити щонайменше 8 символів і не більше 72 байтів", http.StatusBadRequest)
		return
	}

	err := database.ChangePassword(r.Context(), s.DB, currentUserID, req.OldPassword, req.NewPassword)
	if errors.Is(err, database.ErrInvalidCredentials) {
		logHandler.Warning("Неправильний поточний пароль", currentUserID, err)
		http.Error(w, "Неправильний поточний пароль", http.StatusForbidden)
		return
	}
	if err != nil {
		logHandler.Critical("Не вдалося змінити пароль", currentUserID, err)
		helper.InternalError(w)
		return
	}

	logHandler.Info("Пароль змінено", currentUserID)
}
