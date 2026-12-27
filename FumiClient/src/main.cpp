#include <QGuiApplication>
#include <QQmlApplicationEngine>
#include <QQmlContext>
#include <QQuickStyle>

#include "networkManager/networkFactory.h"
#include "networkManager/networkManager.h"

int main(int argc, char* argv[]) {
    QCoreApplication::addLibraryPath(QStringLiteral(FUMI_QT_PLUGIN_DIR));
    QGuiApplication app(argc, argv);
    QCoreApplication::setOrganizationName("Fumi");

    QString appName = "FumiClient";
    if (argc > 1) {
        appName += "_" + QString::fromLocal8Bit(argv[1]);
    }
    QCoreApplication::setApplicationName(appName);

    QQuickStyle::setStyle("Basic");

    NetworkFactory networkFactory;
    QQmlApplicationEngine engine;
    engine.setNetworkAccessManagerFactory(&networkFactory);
    const QString serverUrl = qEnvironmentVariable("FUMI_SERVER_URL", "https://badland-humble-freckles.ngrok-free.dev/FumiServer/");
    auto *networkManager = new NetworkManager(serverUrl, &app);
    engine.rootContext()->setContextProperty("networkManager", networkManager);

    engine.loadFromModule("FumiClient", "Main");
    if (engine.rootObjects().isEmpty())
        return -1;

    return app.exec();
}
