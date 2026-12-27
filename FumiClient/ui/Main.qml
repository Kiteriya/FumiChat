import QtQuick
import QtQuick.Controls
import QtQuick.Layouts
import "styles"

ApplicationWindow {
    id: mainWindow
    width: 900
    height: 600
    minimumHeight: 600
    minimumWidth: 800
    visible: true
    title: "FumiChat"
    color: Theme.bgBase
    flags: Qt.Window | Qt.FramelessWindowHint

    ColumnLayout {
        anchors.fill: parent
        spacing: 0

        TitleBar {
            window: mainWindow
            Layout.fillWidth: true
        }

        Loader {
            id: pageLoader
            Layout.fillWidth: true
            Layout.fillHeight: true
            source: networkManager.isAuthenticated ? "views/MessengerView.qml" : "views/AuthView.qml"
        }
    }
}
