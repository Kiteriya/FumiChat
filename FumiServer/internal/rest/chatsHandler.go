package rest

import (
	"FumiServer/internal/database"
	"FumiServer/internal/helper"
	"FumiServer/internal/logHandler"
	"FumiServer/internal/models"
	"context"
	"errors"
	"net/http"
	"strings"
)

func (s *Server) GetChatsHandler(w http.ResponseWriter, r *http.Request, currentUserID string) {
	chats, err := database.GetUserChats(r.Context(), s.DB, currentUserID)
	if err != nil {
		logHandler.Critical("Не вдалося отримати чати", currentUserID, err)
		helper.InternalError(w)
		return
	}

	helper.WriteJSON(w, chats)
}

func (s *Server) GetOrCreateDirectChatHandler(w http.ResponseWriter, r *http.Request, currentUserID string) {
	var req models.DirectChatRequest
	if !helper.ReadJSON(w, r, &req) {
		return
	}

	targetUserID, ok := helper.ParseID(req.TargetUserID)
	if !ok {
		http.Error(w, "Неправильний target_user_id", http.StatusBadRequest)
		return
	}

	chatID, err := database.GetOrCreateDirectChat(r.Context(), s.DB, currentUserID, targetUserID)
	if err != nil {
		if errors.Is(err, database.ErrSameUserChat) {
			http.Error(w, err.Error(), http.StatusBadRequest)
			return
		}
		if errors.Is(err, database.ErrUserNotFound) {
			http.Error(w, err.Error(), http.StatusNotFound)
			return
		}
		helper.ServerError(w, "Не вдалося відкрити особистий чат з користувачем "+targetUserID, currentUserID, err)
		return
	}

	helper.WriteJSON(w, map[string]string{"chat_id": chatID})
}

func (s *Server) CreateGroupChatHandler(w http.ResponseWriter, r *http.Request, currentUserID string) {
	var req models.CreateGroupChatRequest
	if !helper.ReadJSON(w, r, &req) {
		return
	}

	req.Name = strings.TrimSpace(req.Name)
	if req.Name == "" || len([]rune(req.Name)) > 100 {
		http.Error(w, "Назва групи має містити від 1 до 100 символів", http.StatusBadRequest)
		return
	}

	memberIDs, ok := helper.ParseIDs(req.MemberIDs)
	if !ok {
		http.Error(w, "Неправильний id у member_ids", http.StatusBadRequest)
		return
	}

	groupChat, err := database.CreateGroupChat(r.Context(), s.DB, currentUserID, req.Name, memberIDs)
	if err != nil {
		if errors.Is(err, database.ErrInvalidMemberIDs) {
			http.Error(w, err.Error(), http.StatusBadRequest)
			return
		}
		helper.ServerError(w, "Не вдалося створити групу", currentUserID, err)
		return
	}

	logHandler.Info("Групу створено: "+groupChat.ID, currentUserID)
	s.notifyMembers(r.Context(), groupChat.ID, "created")

	helper.WriteJSON(w, groupChat)
}

func (s *Server) AddGroupMembersHandler(w http.ResponseWriter, r *http.Request, currentUserID string) {
	var req models.AddGroupMembersRequest
	if !helper.ReadJSON(w, r, &req) {
		return
	}

	chatID, chatOK := helper.ParseID(req.ChatID)
	memberIDs, membersOK := helper.ParseIDs(req.MemberIDs)
	if !chatOK || !membersOK || len(memberIDs) == 0 {
		http.Error(w, "Неправильний chat_id або member_ids", http.StatusBadRequest)
		return
	}

	if err := database.AddGroupMembers(r.Context(), s.DB, chatID, currentUserID, memberIDs); err != nil {
		if isForbidden(err) {
			http.Error(w, err.Error(), http.StatusForbidden)
			return
		}
		helper.ServerError(w, "Не вдалося додати учасників групи", currentUserID, err)
		return
	}

	s.notifyMembers(r.Context(), chatID, "members")
}

func (s *Server) RemoveGroupMemberHandler(w http.ResponseWriter, r *http.Request, currentUserID string) {
	var req models.RemoveGroupMemberRequest
	if !helper.ReadJSON(w, r, &req) {
		return
	}

	chatID, chatOK := helper.ParseID(req.ChatID)
	userID, userOK := helper.ParseID(req.UserID)
	if !chatOK || !userOK {
		http.Error(w, "Неправильний chat_id або user_id", http.StatusBadRequest)
		return
	}

	memberIDs, err := database.GetChatMemberIDs(r.Context(), s.DB, chatID)
	if err != nil {
		helper.ServerError(w, "Не вдалося отримати учасників групи", currentUserID, err)
		return
	}

	groupDeleted, err := database.RemoveGroupMember(r.Context(), s.DB, chatID, currentUserID, userID)
	if err != nil {
		if isForbidden(err) {
			http.Error(w, err.Error(), http.StatusForbidden)
			return
		}
		helper.ServerError(w, "Не вдалося вилучити учасника групи", currentUserID, err)
		return
	}

	if groupDeleted {
		logHandler.Info("Групу видалено: "+chatID, currentUserID)
		s.Hub.NotifyChatUpdate(chatID, "removed", memberIDs)
	} else {
		s.Hub.NotifyChatUpdate(chatID, "removed", []string{userID})
		s.notifyMembers(r.Context(), chatID, "members")
	}
}

func (s *Server) GetGroupMembersHandler(w http.ResponseWriter, r *http.Request, currentUserID string) {
	chatID, ok := helper.ParseID(r.URL.Query().Get("chat_id"))
	if !ok {
		http.Error(w, "Неправильний chat_id", http.StatusBadRequest)
		return
	}

	isMember, err := database.IsChatMember(r.Context(), s.DB, chatID, currentUserID)
	if err != nil {
		helper.ServerError(w, "Не вдалося перевірити участь у чаті", currentUserID, err)
		return
	}
	if !isMember {
		http.Error(w, "Ви не є учасником цього чату", http.StatusForbidden)
		return
	}

	members, err := database.GetGroupMembers(r.Context(), s.DB, chatID)
	if err != nil {
		helper.ServerError(w, "Не вдалося отримати учасників групи", currentUserID, err)
		return
	}

	helper.WriteJSON(w, members)
}

func (s *Server) notifyMembers(ctx context.Context, chatID, action string) {
	memberIDs, err := database.GetChatMemberIDs(ctx, s.DB, chatID)
	if err != nil {
		logHandler.Warning("Не вдалося сповістити учасників чату "+chatID, "", err)
		return
	}
	s.Hub.NotifyChatUpdate(chatID, action, memberIDs)
}

func isForbidden(err error) bool {
	return errors.Is(err, database.ErrNotAllowed) ||
		errors.Is(err, database.ErrNotChatMember) ||
		errors.Is(err, database.ErrNotGroupChat) ||
		errors.Is(err, database.ErrStudyGroupChat)
}

func (s *Server) GetMessagesHandler(w http.ResponseWriter, r *http.Request, currentUserID string) {
	chatID, ok := helper.ParseID(r.URL.Query().Get("chat_id"))
	if !ok {
		http.Error(w, "Неправильний chat_id", http.StatusBadRequest)
		return
	}

	isMember, err := database.IsChatMember(r.Context(), s.DB, chatID, currentUserID)
	if err != nil {
		helper.ServerError(w, "Не вдалося перевірити участь у чаті "+chatID, currentUserID, err)
		return
	}
	if !isMember {
		http.Error(w, "Ви не є учасником цього чату", http.StatusForbidden)
		return
	}

	beforeID := r.URL.Query().Get("before")
	if beforeID != "" {
		if beforeID, ok = helper.ParseID(beforeID); !ok {
			http.Error(w, "Неправильний параметр before", http.StatusBadRequest)
			return
		}
	}

	messages, err := database.GetMessages(r.Context(), s.DB, chatID, beforeID)
	if err != nil {
		helper.ServerError(w, "Не вдалося завантажити повідомлення", currentUserID, err)
		return
	}

	helper.WriteJSON(w, messages)
}
