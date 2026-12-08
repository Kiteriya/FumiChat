#include "networkManager.h"

NetworkManager::NetworkManager(QObject *parent)
    : QObject(parent),
      m_db(new LocalDatabase(this)),
      m_messageModel(new MessageListModel(this)),
      m_http(new ConnectionHandler("http://" + m_baseURL + "/", this)),
      m_ws(new WsConnectionHandler(this))
{
    m_db->init();

    // 1. Подключения сигналов HTTP-клиента и WebSocket
    connect(m_http, &ConnectionHandler::messagesLoaded,
            this, &NetworkManager::onMessagesLoaded);
    connect(m_http, &ConnectionHandler::authFailed,
            this, &NetworkManager::logout);
    connect(m_ws, &WsConnectionHandler::messageReceived,
            this, &NetworkManager::onWsMessageReceived);

    connect(m_http, &ConnectionHandler::profileLoaded, this, [this](const QJsonObject &profile) {
        m_currentProfile = profile;
        emit profileChanged();
    });

    connect(m_http, &ConnectionHandler::friendRequestProcessed, this, [this](const QString &status) {
        if (status == "accepted") {
            fetchFriends();
        }
        const QString profileId = m_currentProfile.value("id").toString();
        if (!profileId.isEmpty()) {
            fetchProfile(profileId);
        }
    });

    connect(m_http, &ConnectionHandler::friendsLoaded, this, [this](const QJsonArray &friendsArr) {
        m_friends = friendsArr.toVariantList();
        emit friendsChanged();
    });

    // 2. Слот успешного входа
    connect(m_http, &ConnectionHandler::loginSucceeded, this, [this](const QString &token, const QString &username) {
        m_token = token;
        m_username = username;
        saveSession();
        syncWsConnection();
        emit authChanged();
    }); // <--- ЗДЕСЬ закрываем только лямбду!

    // 3. Загружаем сессию и коннектимся (ВСЁ ЕЩЁ ВНУТРИ КОНСТРУКТОРА!)
    loadSession();
    if (isAuthenticated()) {
        syncWsConnection();
    }
}

void NetworkManager::userRegister(const QString &username, const QString &password) {
    m_http->userRegister(username, password);
}

void NetworkManager::userLogin(const QString &username, const QString &password) {
    // 1. Очищаем старый токен из памяти
    m_token.clear();

    // 2. Очищаем сохраненные данные в QSettings, чтобы они не мешали
    QSettings settings;
    settings.remove("auth/token");
    settings.sync();

    // 3. Делаем запрос к серверу
    m_http->userLogin(username, password);
}

void NetworkManager::logout() {
    m_token.clear();
    m_username.clear();
    m_activeTargetId.clear();
    m_activeTargetName.clear();

    QSettings settings;
    settings.remove("auth/token");
    settings.remove("auth/username");
    settings.sync();

    if (m_ws) {
        m_ws->disconnectFromServer();
    }

    emit authChanged();
}

void NetworkManager::sendMessage(const QString &targetUserId, const QString &messageText) {
    if (m_activeTargetId.isEmpty() || messageText.trimmed().isEmpty()) return;

    m_ws->sendMessage(m_activeTargetId, messageText);

    const ChatMessage msg{
        "local_" + QString::number(QDateTime::currentMSecsSinceEpoch()),
        m_username,
        messageText,
        QDateTime::currentMSecsSinceEpoch(),
        true
    };

    m_messageModel->addMessage(msg);
    m_db->saveMessage(m_activeTargetId, msg);
}

void NetworkManager::saveSession() const {
    QSettings settings;
    settings.setValue("auth/token", m_token);
    settings.setValue("auth/username", m_username);
}

void NetworkManager::loadSession() {
    QSettings settings;
    m_token = settings.value("auth/token", "").toString();
    m_username = settings.value("auth/username", "").toString();
}

void NetworkManager::syncWsConnection() {
    if (isAuthenticated()) {
        m_ws->ConnectTo("ws://" + m_baseURL + "/ws", m_token);
        fetchUsers();
    } else {
        m_ws->disconnectFromServer();
    }
}

void NetworkManager::fetchUsers(const QString &query) {
    if (isAuthenticated()) {
        m_http->fetchUsers(m_token, query);
    }
}

void NetworkManager::selectUser(const QString &userId, const QString &username) {
    if (m_activeTargetId == userId) return;

    m_activeTargetId = userId;
    m_activeTargetName = username;
    m_hasMoreHistory = true;
    m_isLoadingHistory = true;
    emit activeChatChanged();
    emit historyStateChanged();

    m_messageModel->setMessages(m_db->loadMessages(userId, HISTORY_PAGE_SIZE));

    m_http->fetchMessages(m_token, userId, HISTORY_PAGE_SIZE);
}

void NetworkManager::loadOlderMessages() {
    if (m_isLoadingHistory || !m_hasMoreHistory || m_activeTargetId.isEmpty()) return;

    const QString oldestId = m_messageModel->oldestMessageId();
    if (oldestId.isEmpty()) return;

    m_isLoadingHistory = true;
    emit historyStateChanged();
    m_http->fetchMessages(m_token, m_activeTargetId, HISTORY_PAGE_SIZE, oldestId);
}

void NetworkManager::onMessagesLoaded(const QString &peerId, const QJsonArray &arr, bool isOlderBatch) {
    QVector<ChatMessage> batch;
    batch.reserve(arr.size());

    for (const QJsonValue &val : arr) {
        const QJsonObject obj = val.toObject();
        const QString senderId = obj.value("sender_id").toString();
        batch.append({
            obj.value("id").toString(),
            senderId,
            obj.value("payload").toString(),
            obj.value("timestamp").toInteger(),
            senderId != peerId
        });
    }

    std::sort(batch.begin(), batch.end(), [](const ChatMessage &a, const ChatMessage &b) {
        return a.timestamp < b.timestamp;
    });

    if (!isOlderBatch && !batch.isEmpty()) {
        m_db->saveMessages(peerId, batch);
    }

    if (peerId != m_activeTargetId) return;

    m_isLoadingHistory = false;
    if (batch.size() < HISTORY_PAGE_SIZE) {
        m_hasMoreHistory = false;
    }

    if (isOlderBatch) {
        m_messageModel->prependMessages(batch);
    } else if (!batch.isEmpty()) {
        m_messageModel->setMessages(batch);
    }

    emit historyStateChanged();
}

void NetworkManager::sendMessage(const QString &messageText) {
    if (m_activeTargetId.isEmpty() || messageText.trimmed().isEmpty()) return;

    m_ws->sendMessage(m_activeTargetId, messageText);

    const ChatMessage msg{
        "local_" + QString::number(QDateTime::currentMSecsSinceEpoch()),
        m_username,
        messageText,
        QDateTime::currentMSecsSinceEpoch(),
        true
    };

    m_messageModel->addMessage(msg);
    m_db->saveMessage(m_activeTargetId, msg);
}

void NetworkManager::onWsMessageReceived(const QString &rawMessage) {
    const QJsonDocument doc = QJsonDocument::fromJson(rawMessage.toUtf8());
    if (!doc.isObject()) return;

    const QJsonObject obj = doc.object();
    const QString senderId = obj.value("sender_id").toString();

    const ChatMessage msg{
        obj.value("id").toString(),
        senderId,
        obj.value("payload").toString(),
        obj.value("timestamp").toInteger(),
        false
    };

    m_db->saveMessage(senderId, msg);

    if (senderId == m_activeTargetId) {
        m_messageModel->addMessage(msg);
    }
}

void NetworkManager::fetchProfile(const QString &userId) {
    if (isAuthenticated()) {
        m_http->fetchProfile(m_token, userId);
    }
}

void NetworkManager::addFriend(const QString &targetId) {
    if (isAuthenticated() && !targetId.isEmpty()) {
        m_http->addFriend(m_token, targetId);
    }
}

void NetworkManager::fetchFriends() {
    if (isAuthenticated()) {
        m_http->fetchFriends(m_token);
    }
}