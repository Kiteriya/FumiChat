#ifndef FUMICLIENT_NETWORKMANAGER_H
#define FUMICLIENT_NETWORKMANAGER_H

#include <QObject>
#include <QSettings>
#include "httpClient.h"
#include "wsClient.h"
#include "src/models/messageListModel.h"
#include "src/database/localDatabase.h"

class NetworkManager : public QObject {
    Q_OBJECT
    Q_PROPERTY(bool isAuthenticated READ isAuthenticated NOTIFY authChanged)
    Q_PROPERTY(QString username READ username NOTIFY authChanged)
    Q_PROPERTY(QVariantList users READ users NOTIFY usersChanged)
    Q_PROPERTY(QString activeTargetId READ activeTargetId NOTIFY activeChatChanged)
    Q_PROPERTY(QString activeTargetName READ activeTargetName NOTIFY activeChatChanged)
    Q_PROPERTY(MessageListModel* messageModel READ messageModel CONSTANT)
    Q_PROPERTY(bool isLoadingHistory READ isLoadingHistory NOTIFY historyStateChanged)
    Q_PROPERTY(bool hasMoreHistory READ hasMoreHistory NOTIFY historyStateChanged)
    Q_PROPERTY(MessageListModel* messageModel READ messageModel CONSTANT)
    Q_PROPERTY(QJsonObject currentProfile READ currentProfile NOTIFY profileChanged)
    Q_PROPERTY(QVariantList friends READ friends NOTIFY friendsChanged)

public:
    explicit NetworkManager(QObject *parent = nullptr);

    bool isAuthenticated() const { return !m_token.isEmpty(); }
    QString username() const { return m_username; }
    QString token() const { return m_token; }
    QVariantList users() const { return m_users; }
    QString activeTargetId() const { return m_activeTargetId; }
    QString activeTargetName() const { return m_activeTargetName; }
    MessageListModel* messageModel() const { return m_messageModel; }
    bool isLoadingHistory() const { return m_isLoadingHistory; }
    bool hasMoreHistory() const { return m_hasMoreHistory; }
    QJsonObject currentProfile() const { return m_currentProfile; }
    QVariantList friends() const { return m_friends; }

    signals:
        void authChanged();
        void messageReceived(QString message);
        void usersChanged();
        void activeChatChanged();
        void historyStateChanged();
        void profileChanged();
        void friendsChanged();

public slots:
    void userRegister(const QString &username, const QString &password);
    void userLogin(const QString &username, const QString &password);
    void logout();
    void sendMessage(const QString &targetUserId, const QString &messageText);
    void fetchUsers(const QString &query = "");
    void selectUser(const QString &userId, const QString &username);
    void sendMessage(const QString &messageText);
    void loadOlderMessages();
    void fetchProfile(const QString &userId = "");
    void addFriend(const QString &targetId);
    void fetchFriends();

private:
    QString m_baseURL = "localhost:8080/FumiServer";
    QString m_token;
    QString m_username;
    QVariantList m_users;
    QString m_activeTargetId;
    QString m_activeTargetName;
    MessageListModel *m_messageModel;
    LocalDatabase *m_db;
    bool m_isLoadingHistory = false;
    bool m_hasMoreHistory = true;
    static constexpr int HISTORY_PAGE_SIZE = 50;
    QJsonObject m_currentProfile;
    QVariantList m_friends;

    ConnectionHandler *m_http;
    WsConnectionHandler *m_ws;

    void saveSession() const;
    void loadSession();
    void syncWsConnection();
    void onWsMessageReceived(const QString &rawMessage);
    void onMessagesLoaded(const QString &peerId, const QJsonArray &arr, bool isOlderBatch);
};

#endif // FUMICLIENT_NETWORKMANAGER_H