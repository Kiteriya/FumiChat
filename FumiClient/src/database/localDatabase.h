#pragma once

#include <QObject>
#include <QSqlDatabase>
#include <QString>
#include <QVector>

#include "../models/messageListModel.h"

struct ChatSummary {
    QString id;
    QString type;
    QString name;
    QString peerId;
    QString lastMessage;
    QString lastMessageTime;
    bool hasUnread = false;
};

struct PendingMessage {
    QString chatId;
    ChatMessage message;
};

class LocalDatabase : public QObject {
    Q_OBJECT

public:
    LocalDatabase(QObject *parent = nullptr);
    ~LocalDatabase() override;

    bool open(const QString &userId);
    void close();

    void saveMessage(const QString &chatId, const ChatMessage &msg);
    void saveMessages(const QString &chatId, const QVector<ChatMessage> &messages);
    QVector<ChatMessage> loadMessages(const QString &chatId, int limit = 50) const;
    void confirmMessageId(const QString &localId, const QString &serverId, qint64 serverTimestamp);

    QVector<ChatMessage> loadUnsent(const QString &chatId) const;
    QVector<PendingMessage> loadPending() const;
    void setMessageStatus(const QString &messageId, ChatMessage::Status status);

    void saveChats(const QVector<ChatSummary> &chats);
    QVector<ChatSummary> loadChats() const;

private:
    QSqlDatabase m_db;
};
