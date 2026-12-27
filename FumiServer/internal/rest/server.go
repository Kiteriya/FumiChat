package rest

import (
	"FumiServer/internal/database"
	"FumiServer/internal/helper"
	"FumiServer/internal/logHandler"
	"FumiServer/internal/websocket"
	"net/http"

	"github.com/jackc/pgx/v5/pgxpool"
)

type Server struct {
	DB        *pgxpool.Pool
	Hub       *websocket.Hub
	JWTSecret []byte
}

type authHandler func(w http.ResponseWriter, r *http.Request, currentUserID string)

func NewServer(db *pgxpool.Pool, hub *websocket.Hub, jwtSecret []byte) *Server {
	return &Server{
		DB:        db,
		Hub:       hub,
		JWTSecret: jwtSecret,
	}
}

func (s *Server) RegisterRoutes() {
	http.HandleFunc("POST /FumiServer/register", s.RegisterHandler)
	http.HandleFunc("POST /FumiServer/login", s.LoginHandler)

	http.HandleFunc("GET /FumiServer/users", s.requireAuth(s.GetUsersHandler))
	http.HandleFunc("GET /FumiServer/profile", s.requireAuth(s.GetProfileHandler))
	http.HandleFunc("PATCH /FumiServer/profile", s.requireAuth(s.UpdateProfileHandler))
	http.HandleFunc("POST /FumiServer/study-group", s.requireAuth(s.ChangeStudyGroupHandler))
	http.HandleFunc("POST /FumiServer/password", s.requireAuth(s.ChangePasswordHandler))
	http.HandleFunc("POST /FumiServer/avatar", s.requireAuth(s.UploadAvatarHandler))
	http.HandleFunc("GET /FumiServer/uploads/{name}", GetAvatarFileHandler)
	http.HandleFunc("GET /FumiServer/friends", s.requireAuth(s.GetFriendsHandler))
	http.HandleFunc("GET /FumiServer/friends/requests", s.requireAuth(s.GetFriendRequestsHandler))
	http.HandleFunc("POST /FumiServer/friends/add", s.requireAuth(s.AddFriendHandler))
	http.HandleFunc("DELETE /FumiServer/friends/{id}", s.requireAuth(s.RemoveFriendHandler))

	http.HandleFunc("GET /FumiServer/chats", s.requireAuth(s.GetChatsHandler))
	http.HandleFunc("POST /FumiServer/chats/direct", s.requireAuth(s.GetOrCreateDirectChatHandler))
	http.HandleFunc("POST /FumiServer/chats/group", s.requireAuth(s.CreateGroupChatHandler))
	http.HandleFunc("GET /FumiServer/chats/group/members", s.requireAuth(s.GetGroupMembersHandler))
	http.HandleFunc("POST /FumiServer/chats/group/members", s.requireAuth(s.AddGroupMembersHandler))
	http.HandleFunc("POST /FumiServer/chats/group/members/remove", s.requireAuth(s.RemoveGroupMemberHandler))
	http.HandleFunc("GET /FumiServer/messages", s.requireAuth(s.GetMessagesHandler))

	http.HandleFunc("GET /FumiServer/ws", s.requireAuth(s.WebSocketHandler))
}

func (s *Server) WebSocketHandler(w http.ResponseWriter, r *http.Request, currentUserID string) {
	websocket.ConnectionHandler(s.Hub, w, r, currentUserID)
}

func (s *Server) requireAuth(next authHandler) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		userID, ok := helper.AuthenticateRequest(r, s.JWTSecret)
		if !ok {
			http.Error(w, "Потрібно увійти в акаунт", http.StatusUnauthorized)
			return
		}

		exists, err := database.UserExists(r.Context(), s.DB, userID)
		if err != nil {
			logHandler.Critical("Не вдалося перевірити користувача", userID, err)
			helper.InternalError(w)
			return
		}
		if !exists {
			http.Error(w, "Потрібно увійти в акаунт", http.StatusUnauthorized)
			return
		}

		next(w, r, userID)
	}
}
