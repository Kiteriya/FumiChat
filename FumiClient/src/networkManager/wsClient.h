#ifndef FUMICLIENT_WSCLIENT_H
#define FUMICLIENT_WSCLIENT_H

#include <QtWebSockets/QtWebSockets>
#include <QTimer>

class WsConnectionHandler : public QObject {
    Q_OBJECT

public:
    explicit WsConnectionHandler(QObject *parent = nullptr);

    signals:
        void messageReceived(QString message);
        void authFailed();

public slots:
    void ConnectTo(const QString &url, const QString &token);
    void disconnectFromServer();
    void sendMessage(const QString &targetUserId, const QString &messageText);
    void onError(QAbstractSocket::SocketError error);

private:
    QWebSocket *m_socket;
    QTimer *m_reconnectTimer;

    QString m_url;
    QString m_token;
    bool m_shouldReconnect = false;
    int m_retryCount = 0;

    static constexpr int BASE_DELAY_MS = 1000;
    static constexpr int MAX_DELAY_MS = 30000;

    void scheduleReconnect();

private slots:
    void onConnected();
    void onDisconnected();
    void onMessageReceived(const QString &message);
    void attemptReconnect();
};

#endif // FUMICLIENT_WSCLIENT_H