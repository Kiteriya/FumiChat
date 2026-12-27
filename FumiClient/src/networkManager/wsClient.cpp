#include "wsClient.h"

#include <QDateTime>
#include <QJsonDocument>
#include <QJsonObject>
#include <QNetworkRequest>

WsClient::WsClient(QObject *parent)
    : QObject(parent),
      m_socket(new QWebSocket(QString(), QWebSocketProtocol::VersionLatest, this)),
      m_reconnectTimer(new QTimer(this)) {

    m_reconnectTimer->setInterval(3000);
    m_reconnectTimer->setSingleShot(true);

    connect(m_socket, &QWebSocket::connected, this, &WsClient::onConnected);
    connect(m_socket, &QWebSocket::disconnected, this, &WsClient::onDisconnected);
    connect(m_socket, &QWebSocket::textMessageReceived, this, &WsClient::onTextMessageReceived);
    connect(m_socket, &QWebSocket::errorOccurred, this, &WsClient::onError);

    connect(m_reconnectTimer, &QTimer::timeout, this, [this]() {
        connectToServer(m_lastUrl, m_lastToken);
    });
}

bool WsClient::isConnected() const {
    return m_socket->state() == QAbstractSocket::ConnectedState;
}

void WsClient::connectToServer(const QUrl &wsUrl, const QString &token) {
    if (token.isEmpty()) return;

    m_shouldReconnect = true;
    m_lastUrl = wsUrl;
    m_lastToken = token;
    m_reconnectTimer->stop();

    if (m_socket->state() == QAbstractSocket::ConnectedState ||
        m_socket->state() == QAbstractSocket::ConnectingState) {
        return;
    }

    qDebug() << "Підключення WebSocket до:" << wsUrl.toString();
    QNetworkRequest request(wsUrl);
    request.setRawHeader("Authorization", "Bearer " + token.toUtf8());
    request.setRawHeader("ngrok-skip-browser-warning", "1");
    m_socket->open(request);
}

void WsClient::disconnectFromServer() {
    m_shouldReconnect = false;
    m_reconnectTimer->stop();
    m_lastToken.clear();
    if (m_socket->state() != QAbstractSocket::UnconnectedState) {
        m_socket->abort();
    }
}

void WsClient::sendJson(QJsonObject message) {
    if (!isConnected()) return;

    message["timestamp"] = QDateTime::currentMSecsSinceEpoch();
    m_socket->sendTextMessage(QString::fromUtf8(QJsonDocument(message).toJson()));
}

void WsClient::sendMessage(const QString &chatId, const QString &messageText, const QString &clientMsgId) {
    QJsonObject message;
    message["type"] = "chat";
    message["chat_id"] = chatId;
    message["client_msg_id"] = clientMsgId;
    message["payload"] = messageText;
    sendJson(message);
}

void WsClient::sendReadReceipt(const QString &chatId, const QString &lastMessageId) {
    if (chatId.isEmpty() || lastMessageId.isEmpty()) return;

    QJsonObject message;
    message["type"] = "read_receipt";
    message["chat_id"] = chatId;
    message["last_message_id"] = lastMessageId;
    sendJson(message);
}

void WsClient::onConnected() {
    m_reconnectTimer->stop();
    emit connected();
}

void WsClient::onDisconnected() {
    emit disconnected();
    if (m_shouldReconnect && !m_lastToken.isEmpty()) {
        m_reconnectTimer->start();
    }
}

void WsClient::onTextMessageReceived(const QString &message) {
    emit messageReceived(message);
}

void WsClient::onError(QAbstractSocket::SocketError) {
    const QString errStr = m_socket->errorString();
    qWarning() << "Помилка WebSocket:" << errStr;

    if (errStr.contains("401") || errStr.contains("Unauthorized") || errStr.contains("WWW-Authenticate")) {
        qWarning() << "Сервер не прийняв токен, виконується вихід з акаунта";
        m_shouldReconnect = false;
        m_reconnectTimer->stop();
        m_lastToken.clear();
        emit authFailed();
    }
}
