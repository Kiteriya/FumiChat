#ifndef FUMICLIENT_LOCALDATABASE_H
#define FUMICLIENT_LOCALDATABASE_H

#include <QObject>
#include <QSqlDatabase>
#include <QVector>
#include "../models/messageListModel.h"

class LocalDatabase : public QObject {
    Q_OBJECT
public:
    explicit LocalDatabase(QObject *parent = nullptr);
    ~LocalDatabase() override;

    bool init();
    void saveMessage(const QString &peerId, const ChatMessage &msg);
    void saveMessages(const QString &peerId, const QVector<ChatMessage> &msgs);
    QVector<ChatMessage> loadMessages(const QString &peerId, int limit = 50) const;
    void clearAll();

private:
    QSqlDatabase m_db;
    static constexpr int CACHE_LIMIT = 50;

    void pruneHistory(const QString &peerId) const;
};

#endif // FUMICLIENT_LOCALDATABASE_H