#pragma once

#include <QNetworkAccessManager>
#include <QNetworkRequest>
#include <QQmlNetworkAccessManagerFactory>

class AppNetworkAccessManager : public QNetworkAccessManager {
public:
    using QNetworkAccessManager::QNetworkAccessManager;

protected:
    QNetworkReply *createRequest(Operation op, const QNetworkRequest &request, QIODevice *data) override {
        QNetworkRequest newRequest(request);
        newRequest.setRawHeader("ngrok-skip-browser-warning", "1");
        return QNetworkAccessManager::createRequest(op, newRequest, data);
    }
};

class NetworkFactory : public QQmlNetworkAccessManagerFactory {
public:
    QNetworkAccessManager *create(QObject *parent) override {
        return new AppNetworkAccessManager(parent);
    }
};
