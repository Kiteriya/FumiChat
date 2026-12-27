#include "networkManager.h"

#include <QDateTime>
#include <QFile>
#include <QJsonDocument>
#include <QJsonObject>
#include <QUrl>
#include <QUuid>

NetworkManager::NetworkManager(const QString &baseURL, QObject *parent)
    : QObject(parent), m_baseURL(baseURL) {
    if (!m_baseURL.endsWith('/')) {
        m_baseURL += '/';
    }

    m_http = new HttpClient(m_baseURL, this);
    m_ws = new WsClient(this);
    m_db = new LocalDatabase(this);
    m_messageModel = new MessageListModel(this);

    connect(m_http, &HttpClient::loginSucceeded, this, &NetworkManager::onLoginSucceeded);
    connect(m_http, &HttpClient::authError, this, &NetworkManager::authError);
    connect(m_http, &HttpClient::passwordChanged, this, &NetworkManager::passwordChanged);
    connect(m_http, &HttpClient::studyGroupChanged, this, &NetworkManager::onStudyGroupChanged);
    connect(m_http, &HttpClient::studyGroupError, this, &NetworkManager::studyGroupError);
    connect(m_http, &HttpClient::passwordError, this, &NetworkManager::passwordError);
    connect(m_http, &HttpClient::authFailed, this, &NetworkManager::logout);
    connect(m_ws, &WsClient::authFailed, this, &NetworkManager::logout);

    connect(m_ws, &WsClient::connected, this, &NetworkManager::connectionChanged);
    connect(m_ws, &WsClient::disconnected, this, &NetworkManager::connectionChanged);
    connect(m_ws, &WsClient::connected, this, &NetworkManager::onConnected);

    connect(m_http, &HttpClient::chatsLoaded, this, &NetworkManager::onChatsLoaded);
    connect(m_http, &HttpClient::usersLoaded, this, &NetworkManager::onUsersLoaded);
    connect(m_http, &HttpClient::directChatResolved, this, &NetworkManager::onDirectChatResolved);

    connect(m_http, &HttpClient::groupChatCreated, this, &NetworkManager::onGroupChatCreated);
    connect(m_http, &HttpClient::groupMembersLoaded, this, &NetworkManager::onGroupMembersLoaded);
    connect(m_http, &HttpClient::groupMembersUpdated, this, &NetworkManager::onGroupMembersUpdated);
    connect(m_http, &HttpClient::groupMemberRemoved, this, &NetworkManager::onGroupMemberRemoved);
    connect(m_http, &HttpClient::groupError, this, &NetworkManager::operationFailed);
    connect(m_http, &HttpClient::friendError, this, &NetworkManager::operationFailed);

    connect(m_http, &HttpClient::messagesLoaded, this, &NetworkManager::onMessagesLoaded);
    connect(m_http, &HttpClient::messagesFailed, this, &NetworkManager::onMessagesFailed);

    connect(m_http, &HttpClient::profileLoaded, this, &NetworkManager::onProfileLoaded);
    connect(m_http, &HttpClient::profileUpdated, this, &NetworkManager::onProfileUpdated);
    connect(m_http, &HttpClient::avatarUploaded, this, &NetworkManager::onAvatarUploaded);
    connect(m_http, &HttpClient::profileUpdateError, this, &NetworkManager::profileSaveError);

    connect(m_http, &HttpClient::friendsLoaded, this, &NetworkManager::onFriendsLoaded);
    connect(m_http, &HttpClient::incomingRequestsLoaded, this, &NetworkManager::onIncomingRequestsLoaded);
    connect(m_http, &HttpClient::friendsUpdated, this, &NetworkManager::onFriendsUpdated);

    connect(m_ws, &WsClient::messageReceived, this, &NetworkManager::onWsMessageReceived);

    loadSession();
}

void NetworkManager::onStudyGroupChanged() {
    loadProfile("");
    fetchChats();
    emit studyGroupChanged();
}

void NetworkManager::onConnected() {
    if (!isAuthenticated()) return;
    resendPending();
    fetchChats();
    loadFriends();
    loadIncomingRequests();
    if (!m_activeChatId.isEmpty()) {
        m_http->fetchMessages(m_activeChatId);
    }
}

QVariantMap NetworkManager::chatToMap(const ChatSummary &chat) const {
    QVariantMap item;
    item["id"] = chat.id;
    item["type"] = chat.type;
    item["name"] = chat.name;
    item["peer_id"] = chat.peerId;
    item["lastMessage"] = chat.lastMessage;
    item["lastMessageTime"] = chat.lastMessageTime;
    item["has_unread"] = chat.hasUnread;
    return item;
}

void NetworkManager::onChatsLoaded(const QJsonArray &arr) {
    QVariantList list;
    QVector<ChatSummary> summaries;

    for (const QJsonValue &val : arr) {
        const QJsonObject obj = val.toObject();
        const qint64 lastMessageTime = obj.value("last_message_time").toInteger();

        ChatSummary chat;
        chat.id = obj.value("id").toString();
        chat.type = obj.value("type").toString();
        chat.name = obj.value("name").toString();
        chat.peerId = obj.value("peer_id").toString();
        chat.lastMessage = obj.value("last_message").toString();
        if (lastMessageTime > 0) {
            chat.lastMessageTime = formatTimestamp(lastMessageTime);
        }
        chat.hasUnread = obj.value("has_unread").toBool() && chat.id != m_activeChatId;
        summaries.append(chat);

        QVariantMap item = chatToMap(chat);
        item["avatar_url"] = obj.value("avatar_url").toString();
        item["is_study_group"] = obj.value("is_study_group").toBool();
        list.append(item);
    }

    m_chats = list;
    m_db->saveChats(summaries);
    emit chatsChanged();
}

void NetworkManager::onUsersLoaded(const QJsonArray &arr) {
    QVariantList list;
    for (const QJsonValue &val : arr) {
        const QJsonObject obj = val.toObject();
        const QString uid = obj.value("id").toString();
        if (uid == m_currentUserId) {
            continue;
        }
        QVariantMap item = obj.toVariantMap();
        item["type"] = "direct";
        list.append(item);
    }
    m_searchResults = list;
    emit searchResultsChanged();
}

void NetworkManager::onDirectChatResolved(const QString &targetUserId, const QString &chatId, const QString &targetUsername) {
    if (findChat(chatId).isEmpty()) {
        QVariantMap newChat;
        newChat["id"] = chatId;
        newChat["peer_id"] = targetUserId;
        newChat["type"] = "direct";
        newChat["name"] = targetUsername;
        newChat["lastMessage"] = "";
        newChat["lastMessageTime"] = "";
        m_chats.prepend(newChat);
        emit chatsChanged();
    }

    selectChat(chatId, targetUsername, "direct");
    fetchChats();
}

void NetworkManager::onGroupChatCreated(const QString &chatId, const QString &chatName) {
    fetchChats();
    selectChat(chatId, chatName, "group");
}

void NetworkManager::onGroupMembersLoaded(const QString &chatId, const QJsonArray &members) {
    if (chatId != m_activeChatId) return;
    m_activeGroupMembers = members.toVariantList();
    emit activeGroupMembersChanged();
}

void NetworkManager::onGroupMembersUpdated(const QString &chatId) {
    if (chatId == m_activeChatId) {
        loadGroupMembers(chatId);
    }
    fetchChats();
}

void NetworkManager::onGroupMemberRemoved(const QString &chatId, const QString &userId) {
    if (chatId == m_activeChatId) {
        if (userId == m_currentUserId) {
            closeActiveChat();
        } else {
            loadGroupMembers(chatId);
        }
    }
    fetchChats();
}

void NetworkManager::onMessagesFailed(const QString &chatId) {
    if (chatId != m_activeChatId) return;
    m_isLoadingHistory = false;
}

void NetworkManager::onProfileLoaded(const QJsonObject &obj) {
    m_currentProfile = obj.toVariantMap();
    if (obj.value("id").toString() == m_currentUserId) {
        m_myAvatarUrl = obj.value("avatar_url").toString();
        m_myName = obj.value("name").toString();
        m_myGroup = obj.value("group").toString();
    }
    emit profileChanged();
}

void NetworkManager::onProfileUpdated(const QJsonObject &profile) {
    m_currentProfile = profile.toVariantMap();
    m_myAvatarUrl = profile.value("avatar_url").toString();
    emit profileChanged();
    emit profileSaved("Профіль збережено");
}

void NetworkManager::onAvatarUploaded(const QString &avatarUrl) {
    m_myAvatarUrl = avatarUrl;
    if (m_currentProfile.value("id").toString() == m_currentUserId) {
        m_currentProfile["avatar_url"] = avatarUrl;
    }
    emit profileChanged();
    emit avatarSaved("Аватар оновлено");
}

void NetworkManager::onFriendsLoaded(const QJsonArray &arr) {
    m_friends = arr.toVariantList();
    emit friendsChanged();
}

void NetworkManager::onIncomingRequestsLoaded(const QJsonArray &arr) {
    m_incomingRequests = arr.toVariantList();
    emit incomingRequestsChanged();
}

void NetworkManager::onFriendsUpdated() {
    loadFriends();
    loadIncomingRequests();
    const QString profileId = m_currentProfile.value("id").toString();
    if (!profileId.isEmpty()) {
        loadProfile(profileId);
    }
}

void NetworkManager::registerUser(const QVariantMap &data) {
    m_http->userRegister(QJsonObject::fromVariantMap(data));
}

void NetworkManager::loginUser(const QString &email, const QString &password) {
    m_http->userLogin(email, password);
}

void NetworkManager::onLoginSucceeded(const QString &token, const QString &username, const QString &userId) {
    m_token = token;
    m_username = username;
    m_currentUserId = userId;

    saveSession();
    startSession();
}

void NetworkManager::startSession() {
    m_http->setToken(m_token);
    m_db->open(m_currentUserId);
    m_chats.clear();
    for (const ChatSummary &chat : m_db->loadChats()) {
        m_chats.append(chatToMap(chat));
    }

    emit authStateChanged();
    emit chatsChanged();

    syncWsConnection();
    loadProfile("");
    fetchChats();
    loadFriends();
    loadIncomingRequests();
}

void NetworkManager::changeStudyGroup(const QString &group) {
    m_http->changeStudyGroup(group);
}

void NetworkManager::changePassword(const QString &oldPassword, const QString &newPassword) {
    m_http->changePassword(oldPassword, newPassword);
}

void NetworkManager::logout() {
    m_http->setToken(QString());
    m_ws->disconnectFromServer();
    m_db->close();

    m_token.clear();
    m_username.clear();
    m_currentUserId.clear();
    m_myAvatarUrl.clear();
    m_myName.clear();
    m_myGroup.clear();

    m_chats.clear();
    m_searchResults.clear();
    m_friends.clear();
    m_incomingRequests.clear();
    m_currentProfile.clear();
    closeActiveChat();

    QSettings settings;
    settings.remove("auth");

    emit authStateChanged();
    emit chatsChanged();
    emit searchResultsChanged();
    emit friendsChanged();
    emit incomingRequestsChanged();
    emit profileChanged();
}

void NetworkManager::closeActiveChat() {
    m_activeChatId.clear();
    m_activeChatName.clear();
    m_activeChatType = "direct";
    m_activeGroupMembers.clear();
    m_messageModel->clear();
    m_isLoadingHistory = false;

    emit activeChatChanged();
    emit activeGroupMembersChanged();
}

void NetworkManager::loadSession() {
    QSettings settings;
    m_token = settings.value("auth/token").toString();
    m_username = settings.value("auth/username").toString();
    m_currentUserId = settings.value("auth/userId").toString();

    if (isAuthenticated()) {
        startSession();
    }
}

void NetworkManager::saveSession() {
    QSettings settings;
    settings.setValue("auth/token", m_token);
    settings.setValue("auth/username", m_username);
    settings.setValue("auth/userId", m_currentUserId);
}

void NetworkManager::syncWsConnection() {
    QUrl wsUrl = QUrl(m_baseURL).resolved(QUrl("ws"));
    wsUrl.setScheme(wsUrl.scheme() == "https" ? "wss" : "ws");
    m_ws->connectToServer(wsUrl, m_token);
}

void NetworkManager::fetchChats() {
    m_http->fetchChats();
}

void NetworkManager::fetchUsers(const QString &query) {
    m_http->fetchUsers(query);
}

void NetworkManager::selectUser(const QString &userId, const QString &username) {
    if (userId.isEmpty()) return;

    for (const QVariant &v : m_chats) {
        const QVariantMap chat = v.toMap();
        if (chat.value("type").toString() == "direct" &&
            chat.value("peer_id").toString() == userId) {
            selectChat(chat.value("id").toString(), username, "direct");
            return;
        }
    }

    m_http->getOrCreateDirectChat(userId, username);
}

void NetworkManager::selectChat(const QString &chatId, const QString &chatName,
                                const QString &chatType) {
    if (chatId.isEmpty() || m_activeChatId == chatId) return;

    m_activeChatId = chatId;
    m_activeChatName = chatName;
    m_activeChatType = chatType.isEmpty() ? "direct" : chatType;
    m_activeGroupMembers.clear();
    m_hasMoreHistory = true;
    m_isLoadingHistory = true;

    emit activeChatChanged();
    emit activeGroupMembersChanged();

    showCachedMessages();
    setUnread(m_activeChatId, false);

    m_http->fetchMessages(m_activeChatId);
}

void NetworkManager::showCachedMessages() {
    m_messageModel->setMessages(m_db->loadMessages(m_activeChatId, HISTORY_PAGE_SIZE)
                                + m_db->loadUnsent(m_activeChatId));
}

void NetworkManager::createGroup(const QString &name, const QStringList &memberIds) {
    m_http->createGroupChat(name.trimmed(), memberIds);
}

void NetworkManager::loadGroupMembers(const QString &chatId) {
    m_http->fetchGroupMembers(chatId);
}

void NetworkManager::addGroupMembers(const QString &chatId, const QStringList &memberIds) {
    m_http->addGroupMembers(chatId, memberIds);
}

void NetworkManager::removeGroupMember(const QString &chatId, const QString &userId) {
    m_http->removeGroupMember(chatId, userId);
}

void NetworkManager::loadOlderMessages() {
    if (m_isLoadingHistory || !m_hasMoreHistory || m_activeChatId.isEmpty()) return;

    const QString oldestId = m_messageModel->oldestMessageId();
    if (oldestId.isEmpty()) return;

    m_isLoadingHistory = true;
    m_http->fetchMessages(m_activeChatId, oldestId);
}

void NetworkManager::sendMessage(const QString &messageText) {
    const QString trimmed = messageText.trimmed();
    if (m_activeChatId.isEmpty() || trimmed.isEmpty()) return;

    ChatMessage message;
    message.id = "local_" + QUuid::createUuid().toString();
    message.senderId = m_currentUserId;
    message.senderName = m_username;
    message.text = trimmed;
    message.timestamp = QDateTime::currentMSecsSinceEpoch();
    message.isMine = true;
    message.status = ChatMessage::Pending;

    m_messageModel->appendMessage(message);
    m_db->saveMessage(m_activeChatId, message);
    updateChatPreview(m_activeChatId, message.text, message.timestamp);

    m_ws->sendMessage(m_activeChatId, message.text, message.id);
}

void NetworkManager::resendPending() {
    for (const PendingMessage &p : m_db->loadPending()) {
        m_ws->sendMessage(p.chatId, p.message.text, p.message.id);
    }
}

void NetworkManager::markActiveChatRead() {
    m_ws->sendReadReceipt(m_activeChatId, m_messageModel->newestMessageId());
}

ChatMessage NetworkManager::messageFromJson(const QJsonObject &obj) const {
    ChatMessage message;
    message.id = obj.value("id").toString();
    message.senderId = obj.value("sender_id").toString();
    message.senderName = obj.value("sender_name").toString();
    message.text = obj.value("payload").toString();
    message.timestamp = obj.value("timestamp").toInteger();
    message.isMine = (message.senderId == m_currentUserId);
    return message;
}

void NetworkManager::onMessagesLoaded(const QString &chatId, const QJsonArray &arr, bool isOlderBatch) {
    QVector<ChatMessage> batch;

    for (const QJsonValue &val : arr) {
        const QJsonObject obj = val.toObject();
        const ChatMessage message = messageFromJson(obj);
        if (message.isMine) {
            m_db->confirmMessageId(obj.value("client_msg_id").toString(), message.id, message.timestamp);
        }
        batch.append(message);
    }

    if (!isOlderBatch && !batch.isEmpty()) {
        m_db->saveMessages(chatId, batch);
    }

    if (chatId != m_activeChatId) return;

    if (isOlderBatch) {
        m_messageModel->prependMessages(batch);
    } else {
        showCachedMessages();
        markActiveChatRead();
    }

    m_hasMoreHistory = batch.size() >= HISTORY_PAGE_SIZE;
    m_isLoadingHistory = false;
}

void NetworkManager::onWsMessageReceived(const QString &rawMessage) {
    const QJsonObject obj = QJsonDocument::fromJson(rawMessage.toUtf8()).object();
    const QString type = obj.value("type").toString();

    if (type == "friend_request") {
        handleFriendRequest(obj);
    } else if (type == "message_failed") {
        handleMessageFailed(obj);
    } else if (type == "chat_update") {
        handleChatUpdate(obj);
    } else if (type == "chat") {
        handleChatMessage(obj);
    }
}

void NetworkManager::handleFriendRequest(const QJsonObject &obj) {
    const QString action = obj.value("action").toString();
    QString senderName = obj.value("from_user").toObject().value("name").toString();
    if (senderName.isEmpty()) {
        senderName = "Користувач";
    }

    onFriendsUpdated();
    emit friendNotificationReceived(senderName, action);
}

void NetworkManager::handleMessageFailed(const QJsonObject &obj) {
    const QString clientMsgId = obj.value("client_msg_id").toString();
    m_db->setMessageStatus(clientMsgId, ChatMessage::Failed);
    m_messageModel->setMessageStatus(clientMsgId, ChatMessage::Failed);
}

void NetworkManager::handleChatUpdate(const QJsonObject &obj) {
    const QString chatId = obj.value("chat_id").toString();
    if (chatId == m_activeChatId) {
        if (obj.value("action").toString() == "removed") {
            closeActiveChat();
        } else {
            loadGroupMembers(chatId);
        }
    }
    fetchChats();
}

void NetworkManager::handleChatMessage(const QJsonObject &obj) {
    const QString chatId = obj.value("chat_id").toString();
    const ChatMessage message = messageFromJson(obj);
    if (chatId.isEmpty() || message.text.isEmpty()) return;

    if (message.isMine) {
        handleOwnMessage(chatId, message, obj.value("client_msg_id").toString());
    } else {
        handleIncomingMessage(chatId, message);
    }

    if (!findChat(chatId).isEmpty()) {
        updateChatPreview(chatId, message.text, message.timestamp);
    } else {
        fetchChats();
    }
}

void NetworkManager::handleOwnMessage(const QString &chatId, const ChatMessage &message, const QString &clientMsgId) {
    m_db->confirmMessageId(clientMsgId, message.id, message.timestamp);
    m_db->saveMessage(chatId, message);

    if (chatId == m_activeChatId && !m_messageModel->confirmMessageId(clientMsgId, message.id, message.timestamp)) {
        m_messageModel->appendMessage(message);
    }
}

void NetworkManager::handleIncomingMessage(const QString &chatId, const ChatMessage &message) {
    m_db->saveMessage(chatId, message);

    if (chatId == m_activeChatId) {
        m_messageModel->appendMessage(message);
        markActiveChatRead();
    } else {
        setUnread(chatId, true);
    }

    const QVariantMap chat = findChat(chatId);
    const QString chatType = chat.value("type").toString();
    const QString chatName = chat.value("name", message.senderName).toString();
    emit messageNotificationReceived(chatId, chatName, chatType, message.senderName, message.text);
}

void NetworkManager::loadProfile(const QString &userId) {
    m_http->fetchProfile(userId);
}

void NetworkManager::updateProfile(const QString &bio) {
    m_http->updateProfile(bio.trimmed());
}

void NetworkManager::uploadAvatar(const QUrl &fileUrl) {
    QFile file(fileUrl.toLocalFile());
    if (!file.open(QIODevice::ReadOnly)) {
        emit profileSaveError("Не вдалося відкрити файл");
        return;
    }
    if (file.size() > MAX_AVATAR_SIZE) {
        emit profileSaveError("Файл завеликий, максимум 3 МБ");
        return;
    }

    m_http->uploadAvatar(file.readAll());
}

QUrl NetworkManager::avatarSource(const QString &avatarUrl) const {
    if (!avatarUrl.startsWith("/")) return QUrl();
    return QUrl(m_baseURL).resolved(QUrl(avatarUrl));
}

void NetworkManager::loadFriends() {
    m_http->fetchFriends();
}

void NetworkManager::loadIncomingRequests() {
    m_http->fetchIncomingRequests();
}

void NetworkManager::addFriend(const QString &targetId) {
    m_http->addFriend(targetId);
}

void NetworkManager::removeFriendOrRequest(const QString &targetId) {
    m_http->removeFriendOrRequest(targetId);
}

void NetworkManager::updateChatPreview(const QString &chatId, const QString &lastText, qint64 timestamp) {
    for (int i = 0; i < m_chats.size(); ++i) {
        QVariantMap chat = m_chats[i].toMap();
        if (chat.value("id").toString() == chatId) {
            chat["lastMessage"] = lastText;
            chat["lastMessageTime"] = formatTimestamp(timestamp);
            m_chats.removeAt(i);
            m_chats.prepend(chat);
            emit chatsChanged();
            return;
        }
    }
}

QVariantMap NetworkManager::findChat(const QString &chatId) const {
    for (const QVariant &v : m_chats) {
        const QVariantMap chat = v.toMap();
        if (chat.value("id").toString() == chatId) return chat;
    }
    return {};
}

void NetworkManager::setUnread(const QString &chatId, bool unread) {
    for (QVariant &v : m_chats) {
        QVariantMap chat = v.toMap();
        if (chat.value("id").toString() == chatId) {
            chat["has_unread"] = unread;
            v = chat;
        }
    }
    emit chatsChanged();
}

QString NetworkManager::formatTimestamp(qint64 timestampMs) const {
    const QDateTime dt = QDateTime::fromMSecsSinceEpoch(timestampMs);
    if (dt.date() == QDate::currentDate()) {
        return dt.toString("HH:mm");
    }
    return dt.toString("dd.MM");
}
