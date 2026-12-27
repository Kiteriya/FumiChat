#pragma once

#include <QAbstractListModel>
#include <QString>
#include <QVector>

struct ChatMessage {
    enum Status { Sent, Pending, Failed };

    QString id;
    QString senderId;
    QString senderName;
    QString text;
    qint64 timestamp = 0;
    bool isMine = false;
    Status status = Sent;
};

class MessageListModel : public QAbstractListModel {
    Q_OBJECT

public:
    enum MessageRoles {
        SenderNameRole = Qt::UserRole + 1,
        TextRole,
        FormattedTimeRole,
        IsMineRole,
        StatusRole,
        DateRole
    };

    MessageListModel(QObject *parent = nullptr);

    int rowCount(const QModelIndex &parent = QModelIndex()) const override;
    QVariant data(const QModelIndex &index, int role = Qt::DisplayRole) const override;
    QHash<int, QByteArray> roleNames() const override;

    void setMessages(const QVector<ChatMessage> &messages);
    void appendMessage(const ChatMessage &message);
    void prependMessages(const QVector<ChatMessage> &olderMessages);
    void clear();

    bool confirmMessageId(const QString &localId, const QString &serverId, qint64 serverTimestamp);
    void setMessageStatus(const QString &messageId, ChatMessage::Status status);
    QString oldestMessageId() const;
    QString newestMessageId() const;

private:
    static QString dateText(qint64 timestamp);

    QVector<ChatMessage> m_messages;
};
