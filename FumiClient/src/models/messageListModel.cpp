#include "messageListModel.h"

#include <QDateTime>

MessageListModel::MessageListModel(QObject *parent)
    : QAbstractListModel(parent) {}

int MessageListModel::rowCount(const QModelIndex &parent) const {
    if (parent.isValid()) return 0;
    return m_messages.size();
}

QVariant MessageListModel::data(const QModelIndex &index, int role) const {
    if (!index.isValid()) return {};

    const ChatMessage &msg = m_messages.at(index.row());
    switch (role) {
        case SenderNameRole:
            return msg.senderName;
        case TextRole:
            return msg.text;
        case FormattedTimeRole:
            return QDateTime::fromMSecsSinceEpoch(msg.timestamp).toString("HH:mm");
        case IsMineRole:
            return msg.isMine;
        case StatusRole:
            return msg.status;
        case DateRole:
            return dateText(msg.timestamp);
        default:
            return {};
    }
}

QString MessageListModel::dateText(qint64 timestamp) {
    const QDate date = QDateTime::fromMSecsSinceEpoch(timestamp).date();
    const QDate today = QDate::currentDate();
    if (date == today) return "Сьогодні";
    if (date == today.addDays(-1)) return "Вчора";
    return date.toString("dd.MM.yyyy");
}

QHash<int, QByteArray> MessageListModel::roleNames() const {
    return {
        { SenderNameRole, "senderName" },
        { TextRole, "text" },
        { FormattedTimeRole, "formattedTime" },
        { IsMineRole, "isMine" },
        { StatusRole, "status" },
        { DateRole, "dateText" }
    };
}

void MessageListModel::setMessages(const QVector<ChatMessage> &messages) {
    beginResetModel();
    m_messages = messages;
    endResetModel();
}

void MessageListModel::clear() {
    beginResetModel();
    m_messages.clear();
    endResetModel();
}

bool MessageListModel::confirmMessageId(const QString &localId, const QString &serverId, qint64 serverTimestamp) {
    if (localId.isEmpty() || serverId.isEmpty()) return false;

    for (int i = m_messages.size() - 1; i >= 0; --i) {
        if (m_messages[i].id == localId) {
            m_messages[i].id = serverId;
            m_messages[i].status = ChatMessage::Sent;
            m_messages[i].timestamp = serverTimestamp;
            const QModelIndex rowIdx = index(i);
            emit dataChanged(rowIdx, rowIdx, { FormattedTimeRole, StatusRole, DateRole });
            return true;
        }
    }
    return false;
}

void MessageListModel::setMessageStatus(const QString &messageId, ChatMessage::Status status) {
    for (int i = 0; i < m_messages.size(); ++i) {
        if (m_messages[i].id == messageId) {
            m_messages[i].status = status;
            emit dataChanged(index(i), index(i), { StatusRole });
            return;
        }
    }
}

QString MessageListModel::newestMessageId() const {
    for (int i = m_messages.size() - 1; i >= 0; --i) {
        if (m_messages[i].status == ChatMessage::Sent) {
            return m_messages[i].id;
        }
    }
    return QString();
}

QString MessageListModel::oldestMessageId() const {
    for (const auto &msg : m_messages) {
        if (!msg.id.isEmpty() && !msg.id.startsWith("local_")) {
            return msg.id;
        }
    }
    return QString();
}

void MessageListModel::appendMessage(const ChatMessage &message) {
    if (!message.id.isEmpty()) {
        for (int i = m_messages.size() - 1; i >= 0; --i) {
            if (m_messages.at(i).id == message.id) {
                return;
            }
        }
    }

    const int row = m_messages.size();
    beginInsertRows(QModelIndex(), row, row);
    m_messages.append(message);
    endInsertRows();
}

void MessageListModel::prependMessages(const QVector<ChatMessage> &olderMessages) {
    if (olderMessages.isEmpty()) return;

    beginInsertRows(QModelIndex(), 0, olderMessages.size() - 1);
    m_messages = olderMessages + m_messages;
    endInsertRows();
}
