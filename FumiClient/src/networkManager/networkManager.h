#pragma once

#include <QObject>
#include <QString>
#include <QStringList>
#include <QUrl>
#include <QVariantList>
#include <QVariantMap>
#include <QJsonArray>
#include <QJsonObject>
#include <QSettings>

#include "httpClient.h"
#include "wsClient.h"
#include "../database/localDatabase.h"
#include "../models/messageListModel.h"

class NetworkManager : public QObject {
    Q_OBJECT

    Q_PROPERTY(bool isAuthenticated READ isAuthenticated NOTIFY authStateChanged)
    Q_PROPERTY(QString username READ username NOTIFY authStateChanged)
    Q_PROPERTY(QString currentUserId READ currentUserId NOTIFY authStateChanged)

    Q_PROPERTY(QVariantList chats READ chats NOTIFY chatsChanged)
    Q_PROPERTY(QVariantList searchResults READ searchResults NOTIFY searchResultsChanged)
    Q_PROPERTY(QVariantList friends READ friends NOTIFY friendsChanged)
    Q_PROPERTY(QVariantList incomingRequests READ incomingRequests NOTIFY incomingRequestsChanged)
    Q_PROPERTY(int incomingRequestsCount READ incomingRequestsCount NOTIFY incomingRequestsChanged)
    Q_PROPERTY(bool isConnected READ isConnected NOTIFY connectionChanged)
    Q_PROPERTY(QString myName READ myName NOTIFY profileChanged)
    Q_PROPERTY(QString myGroup READ myGroup NOTIFY profileChanged)
    Q_PROPERTY(QString myAvatarUrl READ myAvatarUrl NOTIFY profileChanged)
    Q_PROPERTY(QVariantMap currentProfile READ currentProfile NOTIFY profileChanged)

    Q_PROPERTY(QString activeChatId READ activeChatId NOTIFY activeChatChanged)
    Q_PROPERTY(QString activeChatName READ activeChatName NOTIFY activeChatChanged)
    Q_PROPERTY(QString activeChatAvatar READ activeChatAvatar NOTIFY chatsChanged)
    Q_PROPERTY(bool isStudyGroupChat READ isStudyGroupChat NOTIFY chatsChanged)
    Q_PROPERTY(QString activeChatType READ activeChatType NOTIFY activeChatChanged)
    Q_PROPERTY(QVariantList activeGroupMembers READ activeGroupMembers NOTIFY activeGroupMembersChanged)

    Q_PROPERTY(MessageListModel* messageModel READ messageModel CONSTANT)

public:
    NetworkManager(const QString &baseURL = "http://localhost:8080/FumiServer/",
                   QObject *parent = nullptr);

    bool isAuthenticated() const { return !m_token.isEmpty(); }
    QString username() const { return m_username; }
    QString currentUserId() const { return m_currentUserId; }

    QVariantList chats() const { return m_chats; }
    QVariantList searchResults() const { return m_searchResults; }
    QVariantList friends() const { return m_friends; }
    QVariantList incomingRequests() const { return m_incomingRequests; }
    int incomingRequestsCount() const { return m_incomingRequests.size(); }
    bool isConnected() const { return m_ws->isConnected(); }
    QString myName() const { return m_myName; }
    QString myGroup() const { return m_myGroup; }
    QString myAvatarUrl() const { return m_myAvatarUrl; }
    QVariantMap currentProfile() const { return m_currentProfile; }

    QString activeChatId() const { return m_activeChatId; }
    QString activeChatName() const { return m_activeChatName; }
    QString activeChatAvatar() const { return findChat(m_activeChatId).value("avatar_url").toString(); }
    bool isStudyGroupChat() const { return findChat(m_activeChatId).value("is_study_group").toBool(); }
    QString activeChatType() const { return m_activeChatType; }
    QVariantList activeGroupMembers() const { return m_activeGroupMembers; }

    MessageListModel* messageModel() const { return m_messageModel; }

public slots:
    void registerUser(const QVariantMap &data);
    void loginUser(const QString &email, const QString &password);
    void logout();
    void changeStudyGroup(const QString &group);
    void changePassword(const QString &oldPassword, const QString &newPassword);

    void fetchChats();
    void fetchUsers(const QString &query = "");
    void selectUser(const QString &userId, const QString &username);
    void selectChat(const QString &chatId, const QString &chatName,
                    const QString &chatType = "direct");

    void createGroup(const QString &name, const QStringList &memberIds);
    void loadGroupMembers(const QString &chatId);
    void addGroupMembers(const QString &chatId, const QStringList &memberIds);
    void removeGroupMember(const QString &chatId, const QString &userId);

    void loadOlderMessages();
    void sendMessage(const QString &messageText);

    void loadProfile(const QString &userId = "");
    void updateProfile(const QString &bio);
    void uploadAvatar(const QUrl &fileUrl);
    QUrl avatarSource(const QString &avatarUrl) const;
    void loadFriends();
    void loadIncomingRequests();
    void addFriend(const QString &targetId);
    void removeFriendOrRequest(const QString &targetId);

signals:
    void authStateChanged();
    void connectionChanged();
    void authError(const QString &message);
    void passwordChanged();
    void passwordError(const QString &message);
    void studyGroupChanged();
    void studyGroupError(const QString &message);

    void chatsChanged();
    void searchResultsChanged();
    void friendsChanged();
    void incomingRequestsChanged();
    void profileChanged();
    void profileSaved(const QString &message);
    void avatarSaved(const QString &message);
    void profileSaveError(const QString &error);
    void operationFailed(const QString &error);

    void activeChatChanged();
    void activeGroupMembersChanged();

    void friendNotificationReceived(const QString &username, const QString &action);
    void messageNotificationReceived(const QString &chatId,
                                     const QString &chatName,
                                     const QString &chatType,
                                     const QString &senderName,
                                     const QString &previewText);

private slots:
    void onStudyGroupChanged();
    void onConnected();
    void onChatsLoaded(const QJsonArray &arr);
    void onUsersLoaded(const QJsonArray &arr);
    void onDirectChatResolved(const QString &targetUserId, const QString &chatId, const QString &targetUsername);
    void onGroupChatCreated(const QString &chatId, const QString &chatName);
    void onGroupMembersLoaded(const QString &chatId, const QJsonArray &members);
    void onGroupMembersUpdated(const QString &chatId);
    void onGroupMemberRemoved(const QString &chatId, const QString &userId);
    void onMessagesFailed(const QString &chatId);
    void onProfileLoaded(const QJsonObject &obj);
    void onProfileUpdated(const QJsonObject &profile);
    void onAvatarUploaded(const QString &avatarUrl);
    void onFriendsLoaded(const QJsonArray &arr);
    void onIncomingRequestsLoaded(const QJsonArray &arr);
    void onFriendsUpdated();
    void onLoginSucceeded(const QString &token, const QString &username, const QString &userId);
    void onMessagesLoaded(const QString &chatId, const QJsonArray &messages, bool isOlderBatch);
    void onWsMessageReceived(const QString &rawMessage);

private:
    void handleFriendRequest(const QJsonObject &obj);
    void handleMessageFailed(const QJsonObject &obj);
    void handleChatUpdate(const QJsonObject &obj);
    void handleChatMessage(const QJsonObject &obj);
    void handleOwnMessage(const QString &chatId, const ChatMessage &message, const QString &clientMsgId);
    void handleIncomingMessage(const QString &chatId, const ChatMessage &message);

    void loadSession();
    void saveSession();
    void startSession();
    void closeActiveChat();
    void resendPending();
    void showCachedMessages();
    void markActiveChatRead();
    void syncWsConnection();
    void updateChatPreview(const QString &chatId, const QString &lastText, qint64 timestamp);
    ChatMessage messageFromJson(const QJsonObject &obj) const;
    QVariantMap chatToMap(const ChatSummary &chat) const;
    QVariantMap findChat(const QString &chatId) const;
    void setUnread(const QString &chatId, bool unread);
    QString formatTimestamp(qint64 timestampMs) const;

    static const int HISTORY_PAGE_SIZE = 50;
    static const int MAX_AVATAR_SIZE = 3 * 1024 * 1024;

    QString m_baseURL;
    QString m_token;
    QString m_username;
    QString m_currentUserId;
    QString m_myName;
    QString m_myGroup;
    QString m_myAvatarUrl;

    HttpClient *m_http;
    WsClient *m_ws;
    LocalDatabase *m_db;
    MessageListModel *m_messageModel;

    QVariantList m_chats;
    QVariantList m_searchResults;
    QVariantList m_friends;
    QVariantList m_incomingRequests;
    QVariantMap m_currentProfile;
    QVariantList m_activeGroupMembers;

    QString m_activeChatId;
    QString m_activeChatName;
    QString m_activeChatType = "direct";

    bool m_isLoadingHistory = false;
    bool m_hasMoreHistory = true;
};
