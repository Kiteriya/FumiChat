package rest

import (
	"FumiServer/internal/database"
	"FumiServer/internal/helper"
	"FumiServer/internal/logHandler"
	"FumiServer/internal/models"
	"bytes"
	"errors"
	"image"
	_ "image/jpeg"
	_ "image/png"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"unicode/utf8"

	"github.com/google/uuid"
)

const (
	uploadsDir = "uploads"
	uploadsURL = "/FumiServer/uploads/"
)

func (s *Server) GetUsersHandler(w http.ResponseWriter, r *http.Request, currentUserID string) {
	query := strings.TrimSpace(r.URL.Query().Get("q"))
	users, err := database.GetUsers(r.Context(), s.DB, currentUserID, query)
	if err != nil {
		helper.ServerError(w, "Не вдалося виконати пошук користувачів", currentUserID, err)
		return
	}

	helper.WriteJSON(w, users)
}

func (s *Server) GetProfileHandler(w http.ResponseWriter, r *http.Request, currentUserID string) {
	targetID := currentUserID
	if id := r.URL.Query().Get("id"); id != "" {
		var ok bool
		if targetID, ok = helper.ParseID(id); !ok {
			http.Error(w, "Неправильний id користувача", http.StatusBadRequest)
			return
		}
	}

	profile, err := database.GetProfile(r.Context(), s.DB, currentUserID, targetID)
	if errors.Is(err, database.ErrUserNotFound) {
		http.Error(w, "Користувача не знайдено", http.StatusNotFound)
		return
	}
	if err != nil {
		helper.ServerError(w, "Не вдалося завантажити профіль", currentUserID, err)
		return
	}

	helper.WriteJSON(w, profile)
}

func (s *Server) UpdateProfileHandler(w http.ResponseWriter, r *http.Request, currentUserID string) {
	var req models.UpdateProfileRequest
	if !helper.ReadJSON(w, r, &req) {
		return
	}

	bio := strings.TrimSpace(req.Bio)
	if utf8.RuneCountInString(bio) > 255 {
		http.Error(w, "Поле «Про себе» не може перевищувати 255 символів", http.StatusBadRequest)
		return
	}

	profile, err := database.UpdateProfile(r.Context(), s.DB, currentUserID, bio)
	if err != nil {
		helper.ServerError(w, "Не вдалося оновити профіль", currentUserID, err)
		return
	}

	helper.WriteJSON(w, profile)
}

func (s *Server) AddFriendHandler(w http.ResponseWriter, r *http.Request, currentUserID string) {
	var req models.AddFriendRequest
	if !helper.ReadJSON(w, r, &req) {
		return
	}

	targetID, ok := helper.ParseID(req.TargetID)
	if !ok {
		http.Error(w, "Неправильний target_id", http.StatusBadRequest)
		return
	}

	status, changed, err := database.SendFriendRequest(r.Context(), s.DB, currentUserID, targetID)
	if err != nil {
		if errors.Is(err, database.ErrCannotAddSelf) {
			http.Error(w, err.Error(), http.StatusBadRequest)
			return
		}
		if errors.Is(err, database.ErrUserNotFound) {
			http.Error(w, err.Error(), http.StatusNotFound)
			return
		}
		helper.ServerError(w, "Не вдалося надіслати заявку в друзі", currentUserID, err)
		return
	}

	if changed {
		name, err := database.GetUserName(r.Context(), s.DB, currentUserID)
		if err == nil {
			action := "incoming"
			if status == "accepted" {
				action = "accepted"
			}
			s.Hub.SendToUser(targetID, models.FriendRequestEvent{
				Type:     "friend_request",
				Action:   action,
				FromUser: &models.UserItem{ID: currentUserID, Name: name},
			})
		}
	}

	helper.WriteJSON(w, map[string]string{"status": status})
}

func (s *Server) GetFriendsHandler(w http.ResponseWriter, r *http.Request, currentUserID string) {
	friends, err := database.GetFriends(r.Context(), s.DB, currentUserID)
	if err != nil {
		helper.ServerError(w, "Не вдалося завантажити друзів", currentUserID, err)
		return
	}

	helper.WriteJSON(w, friends)
}

func (s *Server) GetFriendRequestsHandler(w http.ResponseWriter, r *http.Request, currentUserID string) {
	requests, err := database.GetFriendRequests(r.Context(), s.DB, currentUserID)
	if err != nil {
		helper.ServerError(w, "Не вдалося завантажити заявки в друзі", currentUserID, err)
		return
	}

	helper.WriteJSON(w, requests)
}

func (s *Server) RemoveFriendHandler(w http.ResponseWriter, r *http.Request, currentUserID string) {
	targetID, ok := helper.ParseID(r.PathValue("id"))
	if !ok {
		http.Error(w, "Неправильний id друга", http.StatusBadRequest)
		return
	}

	if err := database.RemoveFriend(r.Context(), s.DB, currentUserID, targetID); err != nil {
		helper.ServerError(w, "Не вдалося видалити друга або заявку", currentUserID, err)
		return
	}

	helper.WriteJSON(w, map[string]string{"status": "none"})
}

func (s *Server) UploadAvatarHandler(w http.ResponseWriter, r *http.Request, currentUserID string) {
	data, err := io.ReadAll(http.MaxBytesReader(w, r.Body, helper.MaxBodySize))
	if err != nil {
		http.Error(w, "Файл завеликий", http.StatusRequestEntityTooLarge)
		return
	}

	_, format, err := image.DecodeConfig(bytes.NewReader(data))
	if err != nil {
		http.Error(w, "Дозволені лише зображення PNG та JPG", http.StatusBadRequest)
		return
	}

	fileName := uuid.NewString() + "." + format
	if err := os.MkdirAll(uploadsDir, 0o755); err != nil {
		logHandler.Critical("Не вдалося створити папку uploads", currentUserID, err)
		helper.InternalError(w)
		return
	}
	if err := os.WriteFile(filepath.Join(uploadsDir, fileName), data, 0o644); err != nil {
		helper.ServerError(w, "Не вдалося зберегти аватар", currentUserID, err)
		return
	}

	avatarURL := uploadsURL + fileName
	oldURL, err := database.UpdateAvatar(r.Context(), s.DB, currentUserID, avatarURL)
	if err != nil {
		helper.ServerError(w, "Не вдалося оновити аватар", currentUserID, err)
		return
	}
	if strings.HasPrefix(oldURL, uploadsURL) {
		_ = os.Remove(filepath.Join(uploadsDir, filepath.Base(oldURL)))
	}

	helper.WriteJSON(w, map[string]string{"avatar_url": avatarURL})
}

func GetAvatarFileHandler(w http.ResponseWriter, r *http.Request) {
	name := filepath.Base(r.PathValue("name"))
	ext := filepath.Ext(name)
	if ext != ".png" && ext != ".jpeg" {
		http.NotFound(w, r)
		return
	}
	http.ServeFile(w, r, filepath.Join(uploadsDir, name))
}

func (s *Server) ChangeStudyGroupHandler(w http.ResponseWriter, r *http.Request, currentUserID string) {
	var req models.StudyGroupRequest
	if !helper.ReadJSON(w, r, &req) {
		return
	}

	group := strings.TrimSpace(req.Group)
	if !helper.IsValidGroup(group) {
		http.Error(w, "Неправильний номер групи", http.StatusBadRequest)
		return
	}

	oldChatID, newChatID, err := database.ChangeStudyGroup(r.Context(), s.DB, currentUserID, group)
	if err != nil {
		helper.ServerError(w, "Не вдалося змінити навчальну групу", currentUserID, err)
		return
	}

	logHandler.Info("Навчальну групу змінено на "+group, currentUserID)
	if oldChatID != "" {
		s.Hub.NotifyChatUpdate(oldChatID, "removed", []string{currentUserID})
		s.notifyMembers(r.Context(), oldChatID, "members")
	}
	s.notifyMembers(r.Context(), newChatID, "members")
}
