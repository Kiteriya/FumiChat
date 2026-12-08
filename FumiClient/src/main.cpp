#include <QGuiApplication>
#include <QQmlApplicationEngine>
#include <QQmlContext>

#include "networkManager/networkManager.h"

int main(int argc, char* argv[]) {
    QCoreApplication::addLibraryPath("D:/Programming/Qt/6.12.0/mingw_64/plugins");
    QGuiApplication app(argc, argv);
    QCoreApplication::setOrganizationName("Fumi");

    QString appName = "FumiClient";
    if (argc > 1) {
        appName += "_" + QString::fromLocal8Bit(argv[1]);
    }
    QCoreApplication::setApplicationName(appName);

    QQmlApplicationEngine engine;
    auto *networkManager = new NetworkManager(&app);
    engine.rootContext()->setContextProperty("networkManager", networkManager);

    engine.loadFromModule("FumiClient", "Main");
    if (engine.rootObjects().isEmpty())
        return -1;

    return app.exec();
}

/*int main(int argc, char* argv[]) {
    QGuiApplication app(argc, argv);
    QCoreApplication::setOrganizationName("Fumi");
    QCoreApplication::setApplicationName("FumiClient");

    QQmlApplicationEngine engine;
    auto *networkManager = new NetworkManager(&app);
    engine.rootContext()->setContextProperty("networkManager", networkManager);

    engine.loadFromModule("FumiClient", "Main");
    if (engine.rootObjects().isEmpty())
        return -1;

    return app.exec();
}*/