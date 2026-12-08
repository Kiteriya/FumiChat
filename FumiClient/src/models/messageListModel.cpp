#include "messageListModel.h"

MessageListModel::MessageListModel(QObject *parent) : QAbstractListModel(parent) {}

int MessageListModel::rowCount(const QModelIndex &parent) const {
    return parent.isValid() ? 0 : m_messages.size();
}

QVariant MessageListModel::data(const QModelIndex &index, int role) const {
    if (!index.isValid() || index.row() < 0 || index.row() >= m_messages.size())
        return {};

    const auto &msg = m_messages[index.row()];
    switch (role) {
        case SenderIdRole:  return msg.senderId;
        case PayloadRole:   return msg.payload;
        case TimestampRole: return msg.timestamp;
        case IsMineRole:    return msg.isMine;
        default:            return {};
    }
}

QHash<int, QByteArray> MessageListModel::roleNames() const {
    return {
        {SenderIdRole,  "senderId"},
        {PayloadRole,   "payload"},
        {TimestampRole, "timestamp"},
        {IsMineRole,    "isMine"}
    };
}

void MessageListModel::addMessage(const ChatMessage &msg) {
    beginInsertRows(QModelIndex(), m_messages.size(), m_messages.size());
    m_messages.append(msg);
    endInsertRows();
}

void MessageListModel::clear() {
    beginResetModel();
    m_messages.clear();
    endResetModel();
}

void MessageListModel::setMessages(const QVector<ChatMessage> &msgs) {
    beginResetModel();
    m_messages = msgs;
    endResetModel();
}

void MessageListModel::prependMessages(const QVector<ChatMessage> &msgs) {
    if (msgs.isEmpty()) return;

    beginInsertRows(QModelIndex(), 0, msgs.size() - 1);
    for (int i = msgs.size() - 1; i >= 0; --i) {
        m_messages.prepend(msgs[i]);
    }
    endInsertRows();
}

QString MessageListModel::oldestMessageId() const {
    return m_messages.isEmpty() ? QString() : m_messages.first().id;
}