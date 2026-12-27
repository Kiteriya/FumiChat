#include "localDatabase.h"

#include <QDebug>
#include <QDir>
#include <QSqlError>
#include <QSqlQuery>
#include <QStandardPaths>
#include <algorithm>

static const char *CONNECTION_NAME = "fumiclient_conn";

LocalDatabase::LocalDatabase(QObject *parent)
    : QObject(parent) {}

LocalDatabase::~LocalDatabase() {
    close();
}

void LocalDatabase::close() {
    if (m_db.isValid()) {
        m_db.close();
        m_db = QSqlDatabase();
        QSqlDatabase::removeDatabase(CONNECTION_NAME);
    }
}

bool LocalDatabase::open(const QString &userId) {
    close();
    if (userId.isEmpty()) return false;

    const QString dataDir = QStandardPaths::writableLocation(QStandardPaths::AppDataLocation);
    QDir().mkpath(dataDir);

    m_db = QSqlDatabase::addDatabase("QSQLITE", CONNECTION_NAME);
    m_db.setDatabaseName(dataDir + "/fumiclient_" + userId + ".sqlite");

    if (!m_db.open()) {
        qWarning() << "Не вдалося відкрити базу SQLite:" << m_db.lastError().text();
        return false;
    }

    QSqlQuery q(m_db);
    const bool okMessages = q.exec(R"(
        CREATE TABLE IF NOT EXISTS messages (
            id TEXT PRIMARY KEY,
            chat_id TEXT NOT NULL,
            sender_id TEXT NOT NULL,
            sender_name TEXT NOT NULL DEFAULT '',
            payload TEXT NOT NULL,
            timestamp INTEGER NOT NULL,
            is_mine INTEGER NOT NULL DEFAULT 0,
            status INTEGER NOT NULL DEFAULT 0
        );
    )");
    if (!okMessages) {
        qWarning() << "Не вдалося створити таблицю messages:" << q.lastError().text();
        return false;
    }
    q.exec("CREATE INDEX IF NOT EXISTS idx_messages_chat_id ON messages (chat_id, id DESC);");

    const bool okChats = q.exec(R"(
        CREATE TABLE IF NOT EXISTS chats (
            id TEXT PRIMARY KEY,
            type TEXT,
            name TEXT,
            peer_id TEXT,
            last_message TEXT,
            last_message_time TEXT,
            has_unread INTEGER DEFAULT 0
        );
    )");
    if (!okChats) {
        qWarning() << "Не вдалося створити таблицю chats:" << q.lastError().text();
        return false;
    }

    return true;
}

void LocalDatabase::saveMessage(const QString &chatId, const ChatMessage &msg) {
    if (!m_db.isOpen() || chatId.isEmpty() || msg.id.isEmpty()) return;

    QSqlQuery q(m_db);
    q.prepare(R"(
        INSERT OR REPLACE INTO messages (id, chat_id, sender_id, sender_name, payload, timestamp, is_mine, status)
        VALUES (:id, :chat_id, :sender_id, :sender_name, :payload, :timestamp, :is_mine, :status)
    )");
    q.bindValue(":id", msg.id);
    q.bindValue(":chat_id", chatId);
    q.bindValue(":sender_id", msg.senderId);
    q.bindValue(":sender_name", msg.senderName);
    q.bindValue(":payload", msg.text);
    q.bindValue(":timestamp", msg.timestamp);
    q.bindValue(":is_mine", msg.isMine);
    q.bindValue(":status", msg.status);

    if (!q.exec()) {
        qWarning() << "Не вдалося зберегти повідомлення:" << q.lastError().text();
    }
}

void LocalDatabase::saveMessages(const QString &chatId, const QVector<ChatMessage> &messages) {
    if (!m_db.isOpen() || chatId.isEmpty() || messages.isEmpty()) return;

    m_db.transaction();
    for (const auto &msg : messages) {
        saveMessage(chatId, msg);
    }
    m_db.commit();
}

static ChatMessage readMessage(const QSqlQuery &q) {
    ChatMessage message;
    message.id = q.value(0).toString();
    message.senderId = q.value(1).toString();
    message.senderName = q.value(2).toString();
    message.text = q.value(3).toString();
    message.timestamp = q.value(4).toLongLong();
    message.isMine = q.value(5).toBool();
    message.status = static_cast<ChatMessage::Status>(q.value(6).toInt());
    return message;
}

static QVector<ChatMessage> readMessages(QSqlQuery &q) {
    QVector<ChatMessage> list;
    if (q.exec()) {
        while (q.next()) {
            list.append(readMessage(q));
        }
    }
    return list;
}

QVector<ChatMessage> LocalDatabase::loadMessages(const QString &chatId, int limit) const {
    if (!m_db.isOpen() || chatId.isEmpty()) return {};

    QSqlQuery q(m_db);
    q.prepare(R"(
        SELECT id, sender_id, sender_name, payload, timestamp, is_mine, status
        FROM messages
        WHERE chat_id = :chat_id AND status = 0
        ORDER BY id DESC
        LIMIT :limit
    )");
    q.bindValue(":chat_id", chatId);
    q.bindValue(":limit", limit);

    QVector<ChatMessage> list = readMessages(q);
    std::reverse(list.begin(), list.end());
    return list;
}

QVector<ChatMessage> LocalDatabase::loadUnsent(const QString &chatId) const {
    if (!m_db.isOpen() || chatId.isEmpty()) return {};

    QSqlQuery q(m_db);
    q.prepare(R"(
        SELECT id, sender_id, sender_name, payload, timestamp, is_mine, status
        FROM messages
        WHERE chat_id = :chat_id AND status <> 0
        ORDER BY timestamp ASC, rowid ASC
    )");
    q.bindValue(":chat_id", chatId);
    return readMessages(q);
}

QVector<PendingMessage> LocalDatabase::loadPending() const {
    QVector<PendingMessage> list;
    if (!m_db.isOpen()) return list;

    QSqlQuery q(m_db);
    q.prepare(R"(
        SELECT id, sender_id, sender_name, payload, timestamp, is_mine, status, chat_id
        FROM messages
        WHERE status = :status
        ORDER BY timestamp ASC, rowid ASC
    )");
    q.bindValue(":status", ChatMessage::Pending);

    if (q.exec()) {
        while (q.next()) {
            PendingMessage pending;
            pending.message = readMessage(q);
            pending.chatId = q.value(7).toString();
            list.append(pending);
        }
    }
    return list;
}

void LocalDatabase::setMessageStatus(const QString &messageId, ChatMessage::Status status) {
    if (!m_db.isOpen() || messageId.isEmpty()) return;

    QSqlQuery q(m_db);
    q.prepare("UPDATE messages SET status = :status WHERE id = :id");
    q.bindValue(":status", status);
    q.bindValue(":id", messageId);
    if (!q.exec()) {
        qWarning() << "Не вдалося змінити стан повідомлення:" << q.lastError().text();
    }
}

void LocalDatabase::confirmMessageId(const QString &localId, const QString &serverId, qint64 serverTimestamp) {
    if (!m_db.isOpen() || localId.isEmpty() || serverId.isEmpty()) return;

    QSqlQuery q(m_db);
    q.prepare(R"(
        UPDATE OR REPLACE messages
        SET id = ?, status = 0, timestamp = ?
        WHERE id = ?
    )");
    q.addBindValue(serverId);
    q.addBindValue(serverTimestamp);
    q.addBindValue(localId);

    if (!q.exec()) {
        qWarning() << "Не вдалося замінити id повідомлення:" << q.lastError().text();
    }
}

void LocalDatabase::saveChats(const QVector<ChatSummary> &chats) {
    if (!m_db.isOpen()) return;

    m_db.transaction();
    QSqlQuery q(m_db);
    q.exec("DELETE FROM chats");
    q.prepare(R"(
        INSERT OR REPLACE INTO chats
            (id, type, name, peer_id, last_message, last_message_time, has_unread)
        VALUES (?, ?, ?, ?, ?, ?, ?)
    )");

    for (const auto &c : chats) {
        q.addBindValue(c.id);
        q.addBindValue(c.type);
        q.addBindValue(c.name);
        q.addBindValue(c.peerId);
        q.addBindValue(c.lastMessage);
        q.addBindValue(c.lastMessageTime);
        q.addBindValue(c.hasUnread);
        if (!q.exec()) {
            qWarning() << "Не вдалося зберегти чат:" << q.lastError().text();
        }
    }
    m_db.commit();
}

QVector<ChatSummary> LocalDatabase::loadChats() const {
    QVector<ChatSummary> list;
    if (!m_db.isOpen()) return list;

    QSqlQuery q(m_db);
    const bool ok = q.exec(R"(
        SELECT id, type, name, peer_id, last_message, last_message_time, has_unread
        FROM chats
        ORDER BY rowid
    )");
    if (ok) {
        while (q.next()) {
            ChatSummary chat;
            chat.id = q.value(0).toString();
            chat.type = q.value(1).toString();
            chat.name = q.value(2).toString();
            chat.peerId = q.value(3).toString();
            chat.lastMessage = q.value(4).toString();
            chat.lastMessageTime = q.value(5).toString();
            chat.hasUnread = q.value(6).toBool();
            list.append(chat);
        }
    }
    return list;
}
