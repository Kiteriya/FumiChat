#include "httpClient.h"

#include <QDebug>
#include <QUrl>

HttpClient::HttpClient(const QString &baseURL, QObject *parent)
    : QObject(parent), m_baseURL(baseURL) {}

void HttpClient::setToken(const QString &token) {
    m_token = token;
    ++m_session;
}

QNetworkRequest HttpClient::createRequest(const QString &endpoint, const QUrlQuery &query) const {
    QUrl url(m_baseURL + endpoint);
    if (!query.isEmpty()) {
        url.setQuery(query);
    }

    QNetworkRequest request(url);
    request.setHeader(QNetworkRequest::ContentTypeHeader, "application/json");
    request.setTransferTimeout(5000);
    if (!m_token.isEmpty()) {
        request.setRawHeader("Authorization", "Bearer " + m_token.toUtf8());
    }
    return request;
}

QNetworkReply *HttpClient::postJson(const QNetworkRequest &request, const QJsonObject &body) {
    return m_networkManager.post(request, QJsonDocument(body).toJson());
}

void HttpClient::handleReply(QNetworkReply *reply, const SuccessHandler &onSuccess,
                             const ErrorHandler &onError) {
    connect(reply, &QNetworkReply::finished, this, [this, reply, onSuccess, onError, session = m_session]() {
        reply->deleteLater();
        if (session != m_session) return;

        const int status = reply->attribute(QNetworkRequest::HttpStatusCodeAttribute).toInt();
        if (status == 401 && reply->request().hasRawHeader("Authorization")) {
            emit authFailed();
            return;
        }
        if (reply->error() != QNetworkReply::NoError) {
            qWarning() << "Помилка запиту:" << reply->url().path() << status << reply->errorString();
            if (onError) onError(status);
            return;
        }
        onSuccess(QJsonDocument::fromJson(reply->readAll()));
    });
}

QString HttpClient::commonErrorText(int status) {
    if (status == 0) return "Сервер недоступний. Перевірте з'єднання";
    return QString("Помилка сервера (%1)").arg(status);
}

void HttpClient::userRegister(const QJsonObject &data) {
    handleReply(postJson(createRequest("register"), data), [this, data](const QJsonDocument &) {
        userLogin(data.value("email").toString(), data.value("password").toString());
    }, [this](int status) {
        if (status == 409) {
            emit authError("Такий логін або пошта вже зайняті");
        } else if (status == 400) {
            emit authError("Перевірте правильність введених даних");
        } else {
            emit authError(commonErrorText(status));
        }
    });
}

void HttpClient::userLogin(const QString &email, const QString &password) {
    QJsonObject body;
    body["email"] = email;
    body["password"] = password;

    QNetworkReply *reply = postJson(createRequest("login"), body);
    handleReply(reply, [this](const QJsonDocument &doc) {
        const QString token = doc.object().value("token").toString();
        const QString userId = doc.object().value("user_id").toString();
        const QString name = doc.object().value("username").toString();
        if (token.isEmpty() || userId.isEmpty()) {
            emit authError("Некоректна відповідь сервера при вході");
            return;
        }
        emit loginSucceeded(token, name, userId);
    }, [this](int status) {
        emit authError(status == 401 ? "Неправильна пошта або пароль" : commonErrorText(status));
    });
}

void HttpClient::changeStudyGroup(const QString &group) {
    QJsonObject body;
    body["group"] = group;

    QNetworkReply *reply = postJson(createRequest("study-group"), body);
    handleReply(reply, [this](const QJsonDocument &) {
        emit studyGroupChanged();
    }, [this](int status) {
        emit studyGroupError(status == 400 ? "Неправильний номер групи" : commonErrorText(status));
    });
}

void HttpClient::changePassword(const QString &oldPassword, const QString &newPassword) {
    QJsonObject body;
    body["old_password"] = oldPassword;
    body["new_password"] = newPassword;

    QNetworkReply *reply = postJson(createRequest("password"), body);
    handleReply(reply, [this](const QJsonDocument &) {
        emit passwordChanged();
    }, [this](int status) {
        emit passwordError(status == 403 ? "Неправильний поточний пароль" : commonErrorText(status));
    });
}

void HttpClient::fetchChats() {
    handleReply(m_networkManager.get(createRequest("chats")), [this](const QJsonDocument &doc) {
        if (doc.isArray()) emit chatsLoaded(doc.array());
    });
}

void HttpClient::fetchUsers(const QString &query) {
    QUrlQuery q;
    if (!query.isEmpty()) {
        q.addQueryItem("q", QString::fromLatin1(QUrl::toPercentEncoding(query)));
    }
    handleReply(m_networkManager.get(createRequest("users", q)), [this](const QJsonDocument &doc) {
        if (doc.isArray()) emit usersLoaded(doc.array());
    });
}

void HttpClient::getOrCreateDirectChat(const QString &targetUserId, const QString &targetUsername) {
    if (targetUserId.isEmpty()) return;

    QJsonObject body;
    body["target_user_id"] = targetUserId;

    QNetworkReply *reply = postJson(createRequest("chats/direct"), body);
    handleReply(reply, [this, targetUserId, targetUsername](const QJsonDocument &doc) {
        const QString chatId = doc.object().value("chat_id").toString();
        if (!chatId.isEmpty()) emit directChatResolved(targetUserId, chatId, targetUsername);
    }, [this](int status) {
        emit friendError(status == 404 ? "Користувача не знайдено" : commonErrorText(status));
    });
}

void HttpClient::fetchMessages(const QString &chatId, const QString &beforeId) {
    if (chatId.isEmpty()) return;

    QUrlQuery query;
    query.addQueryItem("chat_id", chatId);
    if (!beforeId.isEmpty()) {
        query.addQueryItem("before", beforeId);
    }

    const bool isOlder = !beforeId.isEmpty();
    QNetworkReply *reply = m_networkManager.get(createRequest("messages", query));
    handleReply(reply, [this, chatId, isOlder](const QJsonDocument &doc) {
        if (doc.isArray()) {
            emit messagesLoaded(chatId, doc.array(), isOlder);
        } else {
            emit messagesFailed(chatId);
        }
    }, [this, chatId](int) {
        emit messagesFailed(chatId);
    });
}

void HttpClient::createGroupChat(const QString &name, const QStringList &memberIds) {
    QJsonObject body;
    body["name"] = name;
    body["member_ids"] = QJsonArray::fromStringList(memberIds);

    QNetworkReply *reply = postJson(createRequest("chats/group"), body);
    handleReply(reply, [this, name](const QJsonDocument &doc) {
        const QString chatId = doc.object().value("id").toString();
        if (!chatId.isEmpty()) emit groupChatCreated(chatId, doc.object().value("name").toString(name));
    }, [this](int status) {
        emit groupError(status == 400
            ? "Не вдалося створити групу: перевірте назву (до 100 символів) та учасників"
            : commonErrorText(status));
    });
}

void HttpClient::fetchGroupMembers(const QString &chatId) {
    if (chatId.isEmpty()) return;

    QUrlQuery q;
    q.addQueryItem("chat_id", chatId);
    handleReply(m_networkManager.get(createRequest("chats/group/members", q)), [this, chatId](const QJsonDocument &doc) {
        if (doc.isArray()) emit groupMembersLoaded(chatId, doc.array());
    });
}

void HttpClient::addGroupMembers(const QString &chatId, const QStringList &memberIds) {
    if (chatId.isEmpty() || memberIds.isEmpty()) return;

    QJsonObject body;
    body["chat_id"] = chatId;
    body["member_ids"] = QJsonArray::fromStringList(memberIds);

    QNetworkReply *reply = postJson(createRequest("chats/group/members"), body);
    handleReply(reply, [this, chatId](const QJsonDocument &) {
        emit groupMembersUpdated(chatId);
    }, [this](int status) {
        emit groupError(status == 403 ? "Ви не є учасником цієї групи" : commonErrorText(status));
    });
}

void HttpClient::removeGroupMember(const QString &chatId, const QString &userId) {
    if (chatId.isEmpty() || userId.isEmpty()) return;

    QJsonObject body;
    body["chat_id"] = chatId;
    body["user_id"] = userId;

    QNetworkReply *reply = postJson(createRequest("chats/group/members/remove"), body);
    handleReply(reply, [this, chatId, userId](const QJsonDocument &) {
        emit groupMemberRemoved(chatId, userId);
    }, [this](int status) {
        emit groupError(status == 403 ? "Вилучати учасників може лише власник групи" : commonErrorText(status));
    });
}

void HttpClient::fetchProfile(const QString &userId) {
    QUrlQuery q;
    if (!userId.isEmpty()) {
        q.addQueryItem("id", userId);
    }
    handleReply(m_networkManager.get(createRequest("profile", q)), [this](const QJsonDocument &doc) {
        if (doc.isObject()) emit profileLoaded(doc.object());
    });
}

void HttpClient::updateProfile(const QString &bio) {
    QJsonObject body;
    body["bio"] = bio;

    const QByteArray json = QJsonDocument(body).toJson();
    QNetworkReply *reply = m_networkManager.sendCustomRequest(createRequest("profile"), "PATCH", json);
    handleReply(reply, [this](const QJsonDocument &doc) {
        if (doc.isObject()) {
            emit profileUpdated(doc.object());
        } else {
            emit profileUpdateError("Некоректна відповідь сервера");
        }
    }, [this](int status) {
        emit profileUpdateError(status == 400 ? "Помилка валідації даних профілю" : commonErrorText(status));
    });
}

void HttpClient::uploadAvatar(const QByteArray &data) {
    QNetworkRequest request = createRequest("avatar");
    request.setHeader(QNetworkRequest::ContentTypeHeader, "application/octet-stream");

    handleReply(m_networkManager.post(request, data), [this](const QJsonDocument &doc) {
        emit avatarUploaded(doc.object().value("avatar_url").toString());
    }, [this](int status) {
        emit profileUpdateError(status == 400 ? "Файл не є зображенням PNG або JPG" : commonErrorText(status));
    });
}

void HttpClient::fetchFriends() {
    handleReply(m_networkManager.get(createRequest("friends")), [this](const QJsonDocument &doc) {
        if (doc.isArray()) emit friendsLoaded(doc.array());
    });
}

void HttpClient::fetchIncomingRequests() {
    handleReply(m_networkManager.get(createRequest("friends/requests")), [this](const QJsonDocument &doc) {
        if (doc.isArray()) emit incomingRequestsLoaded(doc.array());
    });
}

void HttpClient::addFriend(const QString &targetId) {
    QJsonObject body;
    body["target_id"] = targetId;

    QNetworkReply *reply = postJson(createRequest("friends/add"), body);
    handleReply(reply, [this](const QJsonDocument &) {
        emit friendsUpdated();
    }, [this](int status) {
        emit friendError(status == 404 ? "Користувача не знайдено" : commonErrorText(status));
    });
}

void HttpClient::removeFriendOrRequest(const QString &targetId) {
    QNetworkReply *reply = m_networkManager.deleteResource(createRequest("friends/" + targetId));
    handleReply(reply, [this](const QJsonDocument &) {
        emit friendsUpdated();
    }, [this](int status) {
        emit friendError(commonErrorText(status));
    });
}
