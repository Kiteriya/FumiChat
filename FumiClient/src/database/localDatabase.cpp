#include "localDatabase.h"
#include <QCoreApplication>
#include <QDir>
#include <QSqlError>
#include <QSqlQuery>
#include <QStandardPaths>
#include <QDebug>

LocalDatabase::LocalDatabase(QObject *parent) : QObject(parent) {}

LocalDatabase::~LocalDatabase() {
    if (m_db.isOpen()) m_db.close();
}

bool LocalDatabase::init() {
    const QString dataDir = QStandardPaths::writableLocation(QStandardPaths::AppDataLocation);
    QDir().mkpath(dataDir);

    // Имя файла привязано к applicationName, чтобы профили user1/user2 не мешали друг другу
    const QString dbPath = dataDir + "/" + QCoreApplication::applicationName() + ".sqlite";
    m_db = QSqlDatabase::addDatabase("QSQLITE");
    m_db.setDatabaseName(dbPath);

    if (!m_db.open()) {
        qWarning() << "SQLite open error:" << m_db.lastError().text();
        return false;
    }

    QSqlQuery q(m_db);
    const bool ok = q.exec(R"(
        CREATE TABLE IF NOT EXISTS messages (
            id TEXT PRIMARY KEY,
            peer_id TEXT NOT NULL,
            sender_id TEXT NOT NULL,
            payload TEXT NOT NULL,
            timestamp INTEGER NOT NULL,
            is_mine INTEGER NOT NULL
        );
    )");
    q.exec("CREATE INDEX IF NOT EXISTS idx_messages_peer_ts ON messages(peer_id, timestamp DESC);");
    return ok;
}

void LocalDatabase::saveMessage(const QString &peerId, const ChatMessage &msg) {
    if (!m_db.isOpen()) return;

    QSqlQuery q(m_db);
    q.prepare(R"(
        INSERT OR REPLACE INTO messages (id, peer_id, sender_id, payload, timestamp, is_mine)
        VALUES (:id, :peer_id, :sender_id, :payload, :timestamp, :is_mine)
    )");
    q.bindValue(":id", msg.id);
    q.bindValue(":peer_id", peerId);
    q.bindValue(":sender_id", msg.senderId);
    q.bindValue(":payload", msg.payload);
    q.bindValue(":timestamp", msg.timestamp);
    q.bindValue(":is_mine", msg.isMine ? 1 : 0);

    if (q.exec()) {
        pruneHistory(peerId);
    }
}

void LocalDatabase::saveMessages(const QString &peerId, const QVector<ChatMessage> &msgs) {
    if (!m_db.isOpen() || msgs.isEmpty()) return;

    m_db.transaction();
    QSqlQuery q(m_db);
    q.prepare(R"(
        INSERT OR REPLACE INTO messages (id, peer_id, sender_id, payload, timestamp, is_mine)
        VALUES (:id, :peer_id, :sender_id, :payload, :timestamp, :is_mine)
    )");

    for (const auto &msg : msgs) {
        q.bindValue(":id", msg.id);
        q.bindValue(":peer_id", peerId);
        q.bindValue(":sender_id", msg.senderId);
        q.bindValue(":payload", msg.payload);
        q.bindValue(":timestamp", msg.timestamp);
        q.bindValue(":is_mine", msg.isMine ? 1 : 0);
        q.exec();
    }
    pruneHistory(peerId);
    m_db.commit();
}

QVector<ChatMessage> LocalDatabase::loadMessages(const QString &peerId, int limit) const {
    QVector<ChatMessage> result;
    if (!m_db.isOpen()) return result;

    QSqlQuery q(m_db);
    // Берём последние N по времени, но отдаём в хронологическом порядке (ASC)
    q.prepare(R"(
        SELECT id, sender_id, payload, timestamp, is_mine FROM (
            SELECT id, sender_id, payload, timestamp, is_mine
            FROM messages
            WHERE peer_id = :peer_id
            ORDER BY timestamp DESC, id DESC
            LIMIT :limit
        ) ORDER BY timestamp ASC, id ASC
    )");
    q.bindValue(":peer_id", peerId);
    q.bindValue(":limit", limit);

    if (q.exec()) {
        while (q.next()) {
            result.append({
                q.value(0).toString(),
                q.value(1).toString(),
                q.value(2).toString(),
                q.value(3).toLongLong(),
                q.value(4).toInt() == 1
            });
        }
    }
    return result;
}

void LocalDatabase::pruneHistory(const QString &peerId) const {
    QSqlQuery q(m_db);
    q.prepare(R"(
        DELETE FROM messages
        WHERE peer_id = :peer_id AND id NOT IN (
            SELECT id FROM messages
            WHERE peer_id = :peer_id
            ORDER BY timestamp DESC, id DESC
            LIMIT :limit
        )
    )");
    q.bindValue(":peer_id", peerId);
    q.bindValue(":limit", CACHE_LIMIT);
    q.exec();
}

void LocalDatabase::clearAll() {
    if (!m_db.isOpen()) return;
    QSqlQuery q(m_db);
    q.exec("DELETE FROM messages");
}