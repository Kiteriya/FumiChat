#include "wsClient.h"
#include <algorithm>

WsConnectionHandler::WsConnectionHandler(QObject *parent)
    : QObject(parent),
      m_socket(new QWebSocket(QString(), QWebSocketProtocol::VersionLatest, this)),
      m_reconnectTimer(new QTimer(this))
{
    m_reconnectTimer->setSingleShot(true);

    connect(m_socket, &QWebSocket::connected, this, &WsConnectionHandler::onConnected);
    connect(m_socket, &QWebSocket::disconnected, this, &WsConnectionHandler::onDisconnected);
    connect(m_socket, &QWebSocket::textMessageReceived, this, &WsConnectionHandler::onMessageReceived);
    connect(m_reconnectTimer, &QTimer::timeout, this, &WsConnectionHandler::attemptReconnect);
    connect(m_socket, &QWebSocket::errorOccurred, this, &WsConnectionHandler::onError);
}

void WsConnectionHandler::ConnectTo(const QString &url, const QString &token) {
    m_url = url;
    m_token = token;
    m_shouldReconnect = true;
    m_retryCount = 0;
    m_reconnectTimer->stop();

    attemptReconnect();
}

void WsConnectionHandler::disconnectFromServer() {
    m_shouldReconnect = false;
    m_reconnectTimer->stop();
    m_retryCount = 0;

    if (m_socket->state() != QAbstractSocket::UnconnectedState) {
        m_socket->close();
    }
}

void WsConnectionHandler::attemptReconnect() {
    if (!m_shouldReconnect || m_url.isEmpty()) {
        return;
    }

    qDebug() << "Connecting to WS:" << m_url << "(attempt" << m_retryCount + 1 << ")";
    QNetworkRequest request{QUrl(m_url)};
    request.setRawHeader("Authorization", "Bearer " + m_token.toUtf8());

    m_socket->open(request);
}

void WsConnectionHandler::scheduleReconnect() {
    const int shift = std::min(m_retryCount, 10);
    const int delay = std::min(BASE_DELAY_MS * (1 << shift), MAX_DELAY_MS);
    m_retryCount++;

    qDebug() << "WS disconnected. Reconnecting in" << delay << "ms...";
    m_reconnectTimer->start(delay);
}

void WsConnectionHandler::onConnected() {
    qDebug() << "WS Connected";
    m_retryCount = 0;
    m_reconnectTimer->stop();
}

void WsConnectionHandler::onDisconnected() {
    if (m_shouldReconnect) {
        scheduleReconnect();
    }
}

void WsConnectionHandler::onMessageReceived(const QString &message) {
    emit messageReceived(message);
}

void WsConnectionHandler::sendMessage(const QString &targetUserId, const QString &messageText) {
    if (m_socket->state() != QAbstractSocket::ConnectedState) {
        qWarning() << "Cannot send message: WebSocket is not connected!";
        return;
    }

    QJsonObject jsonMessage;
    jsonMessage["type"] = "direct_message";
    jsonMessage["sender_id"] = "";
    jsonMessage["target_id"] = targetUserId;
    jsonMessage["payload"] = messageText;
    jsonMessage["timestamp"] = QDateTime::currentMSecsSinceEpoch();

    const QByteArray payload = QJsonDocument(jsonMessage).toJson(QJsonDocument::Compact);
    qDebug() << "Sending WS payload:" << payload;
    m_socket->sendTextMessage(QString::fromUtf8(payload));
}

void WsConnectionHandler::onError(QAbstractSocket::SocketError error) {
    const QString errStr = m_socket->errorString();
    qWarning() << "WS error:" << error << errStr;

    if (errStr.contains("401")
        || errStr.contains("Unauthorized", Qt::CaseInsensitive)
        || errStr.contains("WWW-Authenticate", Qt::CaseInsensitive)) {
        m_shouldReconnect = false;
        m_reconnectTimer->stop();
        emit authFailed();
        }
}