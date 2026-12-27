import QtQuick
import QtQuick.Controls
import QtQuick.Layouts
import "../styles"

Rectangle {
    id: root
    required property ApplicationWindow window
    implicitHeight: 38
    color: Theme.bgBase

    readonly property bool maximized: root.window.visibility === Window.Maximized

    function toggleMaximize() {
        maximized ? root.window.showNormal() : root.window.showMaximized()
    }

    DragHandler {
        onActiveChanged: if (active) root.window.startSystemMove()
    }

    TapHandler {
        onDoubleTapped: root.toggleMaximize()
    }

    Rectangle {
        anchors.bottom: parent.bottom
        width: parent.width
        height: 1
        color: Theme.border
    }

    RowLayout {
        anchors.fill: parent
        anchors.leftMargin: 14
        spacing: 0

        RowLayout {
            spacing: 8

            Rectangle {
                width: 20; height: 20; radius: 6
                color: Theme.mint
                Text {
                    text: "F"
                    color: Theme.textOnMint
                    font.bold: true
                    font.pixelSize: 12
                    anchors.centerIn: parent
                }
            }

            Label {
                text: "FumiChat"
                color: Theme.textPrimary
                font.pixelSize: 13
                font.bold: true
            }
        }

        Item { Layout.fillWidth: true }

        IconButton {
            Layout.preferredWidth: 44
            Layout.fillHeight: true
            cornerRadius: 0
            glyph: "–"
            onClicked: root.window.showMinimized()
        }

        IconButton {
            Layout.preferredWidth: 44
            Layout.fillHeight: true
            cornerRadius: 0
            glyph: "□"
            onClicked: root.toggleMaximize()
        }

        IconButton {
            Layout.preferredWidth: 44
            Layout.fillHeight: true
            cornerRadius: 0
            glyph: "✕"
            hoverColor: Theme.danger
            glyphHoverColor: Theme.textOnMint
            onClicked: root.window.close()
        }
    }
}
