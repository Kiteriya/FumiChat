#include "httpClient.h"

#include <qjsonarray.h>

ConnectionHandler::ConnectionHandler(const QString &baseURL, QObject *parent)
    : QObject(parent),
      m_networkManager(this),
      m_baseURL(baseURL)
{
}

void ConnectionHandler::userRegister(const QString &username, const QString &password) {
    const QNetworkRequest request = createAuthRequest("register");

    QJsonObject json_object;
    json_object["username"] = username;
    json_object["password"] = password;

    const QByteArray post_data = QJsonDocument(json_object).toJson(QJsonDocument::Compact);
    QNetworkReply *reply = m_networkManager.post(request, post_data);

    connect(reply, &QNetworkReply::finished, [reply]() {
        reply->deleteLater();

        if (reply->error() != QNetworkReply::NoError) {
            qWarning() << "Network Error:" << reply->errorString();
            return;
        }

        const int statusCode = reply->attribute(QNetworkRequest::HttpStatusCodeAttribute).toInt();
        if (statusCode >= 200 && statusCode < 300) {
            qDebug() << "Registration succeeded";
        }
    });
}

void ConnectionHandler::userLogin(const QString &username, const QString &password) {
    const QNetworkRequest request = createAuthRequest("login");

    QJsonObject json_object;
    json_object["username"] = username;
    json_object["password"] = password;

    const QByteArray post_data = QJsonDocument(json_object).toJson(QJsonDocument::Compact);

    qDebug() << "[AUTH DEBUG] Sending Login Request to:" << request.url().toString();
    qDebug() << "[AUTH DEBUG] Payload:" << post_data;

    QNetworkReply *reply = m_networkManager.post(request, post_data);

    connect(reply, &QNetworkReply::finished, [reply, this, username]() {
        reply->deleteLater();

        const int statusCode = reply->attribute(QNetworkRequest::HttpStatusCodeAttribute).toInt();
        const QByteArray responseData = reply->readAll();

        qDebug() << "[AUTH DEBUG] Response Status Code:" << statusCode;
        qDebug() << "[AUTH DEBUG] Raw Response Body:" << responseData;
        qDebug() << "[AUTH DEBUG] Network Error:" << reply->errorString();

        if (statusCode == 200) {
            QJsonDocument json_document = QJsonDocument::fromJson(responseData);
            if (json_document.isObject() && json_document.object().contains("token")) {
                const QString token = json_document.object().value("token").toString();
                qDebug() << "[AUTH DEBUG] Login SUCCESS! Received Token:" << token;
                emit loginSucceeded(token, username);
                return;
            }
        }

        qWarning() << "[AUTH DEBUG] Login FAILED!";
        emit authFailed();
    });
}

QNetworkRequest ConnectionHandler::createAuthRequest(const QString &endpoint) const {
    QNetworkRequest request(m_baseURL + endpoint);
    request.setRawHeader("Content-Type", "application/json");
    request.setTransferTimeout(5000);
    return request;
}

void ConnectionHandler::fetchUsers(const QString &token, const QString &query) {
    QUrl url(m_baseURL + "users");
    if (!query.isEmpty()) {
        QUrlQuery urlQuery;
        urlQuery.addQueryItem("q", query);
        url.setQuery(urlQuery);
    }

    QNetworkRequest request(url);
    request.setRawHeader("Authorization", "Bearer " + token.toUtf8());
    request.setTransferTimeout(5000);

    QNetworkReply *reply = m_networkManager.get(request);
    connect(reply, &QNetworkReply::finished, [reply, this]() {
        reply->deleteLater();

        const int statusCode = reply->attribute(QNetworkRequest::HttpStatusCodeAttribute).toInt();
        if (statusCode == 401) {
            emit authFailed();
            return;
        }
        if (reply->error() != QNetworkReply::NoError) {
            qWarning() << "Fetch users error:" << reply->errorString();
            return;
        }

        const QJsonDocument doc = QJsonDocument::fromJson(reply->readAll());
        if (doc.isArray()) {
            emit usersLoaded(doc.array());
        }
    });
}

void ConnectionHandler::fetchMessages(const QString &token, const QString &peerId,
                                      int limit, const QString &beforeId) {
    QUrl url(m_baseURL + "messages");
    QUrlQuery query;
    query.addQueryItem("target_id", peerId);
    query.addQueryItem("limit", QString::number(qBound(1, limit, 100)));
    if (!beforeId.isEmpty()) {
        query.addQueryItem("before", beforeId);
    }
    url.setQuery(query);

    QNetworkRequest request(url);
    request.setRawHeader("Authorization", "Bearer " + token.toUtf8());
    request.setTransferTimeout(5000);

    const bool isOlder = !beforeId.isEmpty();
    QNetworkReply *reply = m_networkManager.get(request);

    connect(reply, &QNetworkReply::finished, [reply, this, peerId, isOlder]() {
        reply->deleteLater();

        const int statusCode = reply->attribute(QNetworkRequest::HttpStatusCodeAttribute).toInt();
        if (statusCode == 401) {
            emit authFailed();
            return;
        }
        if (reply->error() != QNetworkReply::NoError) {
            qWarning() << "Fetch messages error:" << reply->errorString();
            return;
        }

        const QJsonDocument doc = QJsonDocument::fromJson(reply->readAll());
        if (doc.isArray()) {
            emit messagesLoaded(peerId, doc.array(), isOlder);
        }
    });
}

void ConnectionHandler::fetchProfile(const QString &token, const QString &userId) {
    QUrl url(m_baseURL + "profile");
    if (!userId.isEmpty()) {
        QUrlQuery query;
        query.addQueryItem("user_id", userId);
        url.setQuery(query);
    }

    QNetworkRequest request(url);
    request.setRawHeader("Authorization", "Bearer " + token.toUtf8());
    request.setTransferTimeout(5000);

    QNetworkReply *reply = m_networkManager.get(request);
    connect(reply, &QNetworkReply::finished, [reply, this]() {
        reply->deleteLater();
        const int statusCode = reply->attribute(QNetworkRequest::HttpStatusCodeAttribute).toInt();
        if (statusCode == 401) {
            emit authFailed();
            return;
        }
        if (reply->error() != QNetworkReply::NoError) {
            qWarning() << "Fetch profile error:" << reply->errorString();
            return;
        }

        const QJsonDocument doc = QJsonDocument::fromJson(reply->readAll());
        if (doc.isObject()) {
            emit profileLoaded(doc.object());
        }
    });
}

void ConnectionHandler::addFriend(const QString &token, const QString &targetId) {
    QUrl url(m_baseURL + "friends/add");
    QNetworkRequest request(url);
    request.setRawHeader("Authorization", "Bearer " + token.toUtf8());
    request.setHeader(QNetworkRequest::ContentTypeHeader, "application/json");
    request.setTransferTimeout(5000);

    QJsonObject json;
    json["target_id"] = targetId;

    QNetworkReply *reply = m_networkManager.post(request, QJsonDocument(json).toJson(QJsonDocument::Compact));
    connect(reply, &QNetworkReply::finished, [reply, this]() {
        reply->deleteLater();
        const int statusCode = reply->attribute(QNetworkRequest::HttpStatusCodeAttribute).toInt();
        if (statusCode == 401) {
            emit authFailed();
            return;
        }
        if (reply->error() != QNetworkReply::NoError) {
            qWarning() << "Add friend error:" << reply->errorString();
            return;
        }

        const QJsonDocument doc = QJsonDocument::fromJson(reply->readAll());
        if (doc.isObject()) {
            const QString status = doc.object().value("status").toString();
            emit friendRequestProcessed(status);
        }
    });
}

void ConnectionHandler::fetchFriends(const QString &token) {
    QUrl url(m_baseURL + "friends");
    QNetworkRequest request(url);
    request.setRawHeader("Authorization", "Bearer " + token.toUtf8());
    request.setTransferTimeout(5000);

    QNetworkReply *reply = m_networkManager.get(request);
    connect(reply, &QNetworkReply::finished, [reply, this]() {
        reply->deleteLater();
        const int statusCode = reply->attribute(QNetworkRequest::HttpStatusCodeAttribute).toInt();
        if (statusCode == 401) {
            emit authFailed();
            return;
        }
        if (reply->error() != QNetworkReply::NoError) {
            qWarning() << "Fetch friends error:" << reply->errorString();
            return;
        }

        const QJsonDocument doc = QJsonDocument::fromJson(reply->readAll());
        if (doc.isArray()) {
            emit friendsLoaded(doc.array());
        }
    });
}