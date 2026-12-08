#ifndef FUMICLIENT_HTTPCLIENT_H
#define FUMICLIENT_HTTPCLIENT_H

#include <QObject>
#include <QtNetwork/QNetworkAccessManager>
#include <QtNetwork/QNetworkRequest>
#include <QtNetwork/QNetworkReply>
#include <QJsonDocument>
#include <QJsonObject>
#include  <QUrlQuery>

class ConnectionHandler : public QObject {
    Q_OBJECT

public:
    explicit ConnectionHandler(const QString &baseURL, QObject *parent = nullptr);

    signals:
        void loginSucceeded(const QString &token, const QString &username);
        void usersLoaded(const QJsonArray &users);
        void authFailed();
        void messagesLoaded(const QString &peerId, const QJsonArray &messages, bool isOlderBatch);
        void profileLoaded(const QJsonObject &profile);
        void friendRequestProcessed(const QString &status);
        void friendsLoaded(const QJsonArray &friends);

public slots:
    void userRegister(const QString &username, const QString &password);
    void userLogin(const QString &username, const QString &password);
    void fetchUsers(const QString &token, const QString &query = "");
    void fetchMessages(const QString &token, const QString &peerId, int limit = 50, const QString &beforeId = "");
    void fetchProfile(const QString &token, const QString &userId = "");
    void addFriend(const QString &token, const QString &targetId);
    void fetchFriends(const QString &token);

private:
    QNetworkAccessManager m_networkManager;
    QString m_baseURL;

    QNetworkRequest createAuthRequest(const QString &endpoint) const;
};

#endif // FUMICLIENT_HTTPCLIENT_H