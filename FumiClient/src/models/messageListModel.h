#ifndef FUMICLIENT_MESSAGELISTMODEL_H
#define FUMICLIENT_MESSAGELISTMODEL_H

#include <QAbstractListModel>
#include <QVector>

struct ChatMessage {
    QString id;
    QString senderId;
    QString payload;
    qint64 timestamp;
    bool isMine;
};

class MessageListModel : public QAbstractListModel {
    Q_OBJECT
public:
    enum Roles {
        SenderIdRole = Qt::UserRole + 1,
        PayloadRole,
        TimestampRole,
        IsMineRole
    };

    explicit MessageListModel(QObject *parent = nullptr);

    int rowCount(const QModelIndex &parent = QModelIndex()) const override;
    QVariant data(const QModelIndex &index, int role = Qt::DisplayRole) const override;
    QHash<int, QByteArray> roleNames() const override;
    void setMessages(const QVector<ChatMessage> &msgs);
    void prependMessages(const QVector<ChatMessage> &msgs);
    QString oldestMessageId() const;

    void addMessage(const ChatMessage &msg);
    void clear();

private:
    QVector<ChatMessage> m_messages;
};

#endif // FUMICLIENT_MESSAGELISTMODEL_H