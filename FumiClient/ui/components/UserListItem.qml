import QtQuick
import QtQuick.Controls
import QtQuick.Layouts
import "../styles"

Rectangle {
    id: root
    height: 52
    radius: 10
    color: highlighted ? Theme.bgActive : (hoverHandler.hovered ? Theme.bgHover : Theme.bgElevated)
    border.width: 1
    border.color: highlighted ? Theme.mint : Theme.border

    property var user: ({})
    property string subtitle: user.username ? "@" + user.username : ""
    property bool highlighted: false
    property bool clickable: false
    default property alias actions: actionsRow.data

    signal clicked()

    HoverHandler {
        id: hoverHandler
        cursorShape: root.clickable ? Qt.PointingHandCursor : Qt.ArrowCursor
    }

    TapHandler {
        enabled: root.clickable
        onTapped: root.clicked()
    }

    RowLayout {
        anchors.fill: parent
        anchors.leftMargin: 10
        anchors.rightMargin: 10
        spacing: 10

        Avatar {
            size: 34
            name: root.user.name || ""
            url: root.user.avatar_url || ""
        }

        ColumnLayout {
            Layout.fillWidth: true
            spacing: 1

            Text {
                text: root.user.name || ""
                textFormat: Text.PlainText
                color: Theme.textPrimary
                font.pixelSize: 13
                font.bold: true
                elide: Text.ElideRight
                Layout.fillWidth: true
            }

            Text {
                visible: root.subtitle !== ""
                text: root.subtitle
                textFormat: Text.PlainText
                color: Theme.textSecondary
                font.pixelSize: 11
                elide: Text.ElideRight
                Layout.fillWidth: true
            }
        }

        RowLayout {
            id: actionsRow
            spacing: 6
        }
    }
}
