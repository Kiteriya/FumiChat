#pragma once

#include <QJsonObject>
#include <QObject>
#include <QWebSocket>
#include <QUrl>
#include <QTimer>

class WsClient : public QObject {
    Q_OBJECT

public:
    WsClient(QObject *parent = nullptr);

    bool isConnected() const;

public slots:
    void connectToServer(const QUrl &wsUrl, const QString &token);
    void disconnectFromServer();
    void sendMessage(const QString &chatId, const QString &messageText, const QString &clientMsgId);
    void sendReadReceipt(const QString &chatId, const QString &lastMessageId);

signals:
    void connected();
    void disconnected();
    void authFailed();
    void messageReceived(const QString &rawMessage);

private slots:
    void onConnected();
    void onDisconnected();
    void onTextMessageReceived(const QString &message);
    void onError(QAbstractSocket::SocketError error);

private:
    void sendJson(QJsonObject message);

    QWebSocket *m_socket;
    QTimer *m_reconnectTimer;
    QUrl m_lastUrl;
    QString m_lastToken;
    bool m_shouldReconnect = false;
};
