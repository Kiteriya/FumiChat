#pragma once

#include <QObject>
#include <QNetworkAccessManager>
#include <QNetworkReply>
#include <QJsonArray>
#include <QJsonDocument>
#include <QJsonObject>
#include <QString>
#include <QStringList>
#include <QUrlQuery>
#include <functional>

#include "networkFactory.h"

class HttpClient : public QObject {
    Q_OBJECT

public:
    HttpClient(const QString &baseURL, QObject *parent = nullptr);

    void setToken(const QString &token);

public slots:
    void userRegister(const QJsonObject &data);
    void changeStudyGroup(const QString &group);
    void changePassword(const QString &oldPassword, const QString &newPassword);
    void userLogin(const QString &email, const QString &password);

    void fetchChats();
    void fetchUsers(const QString &query = "");
    void getOrCreateDirectChat(const QString &targetUserId, const QString &targetUsername = "");
    void fetchMessages(const QString &chatId, const QString &beforeId = "");

    void createGroupChat(const QString &name, const QStringList &memberIds);
    void fetchGroupMembers(const QString &chatId);
    void addGroupMembers(const QString &chatId, const QStringList &memberIds);
    void removeGroupMember(const QString &chatId, const QString &userId);

    void fetchProfile(const QString &userId = "");
    void updateProfile(const QString &bio);
    void uploadAvatar(const QByteArray &data);

    void fetchFriends();
    void fetchIncomingRequests();
    void addFriend(const QString &targetId);
    void removeFriendOrRequest(const QString &targetId);

signals:
    void loginSucceeded(const QString &token, const QString &username, const QString &userId);
    void authError(const QString &message);
    void authFailed();
    void passwordChanged();
    void passwordError(const QString &message);
    void studyGroupChanged();
    void studyGroupError(const QString &message);

    void chatsLoaded(const QJsonArray &chats);
    void usersLoaded(const QJsonArray &users);
    void directChatResolved(const QString &targetUserId, const QString &chatId, const QString &targetUsername);
    void messagesFailed(const QString &chatId);
    void messagesLoaded(const QString &chatId, const QJsonArray &messages, bool isOlderBatch);

    void groupChatCreated(const QString &chatId, const QString &chatName);
    void groupMembersLoaded(const QString &chatId, const QJsonArray &members);
    void groupMembersUpdated(const QString &chatId);
    void groupMemberRemoved(const QString &chatId, const QString &userId);
    void groupError(const QString &error);

    void profileLoaded(const QJsonObject &profile);
    void profileUpdated(const QJsonObject &profile);
    void profileUpdateError(const QString &error);
    void avatarUploaded(const QString &avatarUrl);

    void friendsLoaded(const QJsonArray &friends);
    void incomingRequestsLoaded(const QJsonArray &requests);
    void friendsUpdated();
    void friendError(const QString &error);

private:
    using SuccessHandler = std::function<void(const QJsonDocument &)>;
    using ErrorHandler = std::function<void(int status)>;

    QNetworkRequest createRequest(const QString &endpoint, const QUrlQuery &query = QUrlQuery()) const;
    void handleReply(QNetworkReply *reply, const SuccessHandler &onSuccess, const ErrorHandler &onError = {});
    QNetworkReply *postJson(const QNetworkRequest &request, const QJsonObject &body);
    static QString commonErrorText(int status);

    QString m_baseURL;
    QString m_token;
    int m_session = 0;
    AppNetworkAccessManager m_networkManager;
};
