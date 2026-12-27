import QtQuick
import QtQuick.Controls
import QtQuick.Layouts
import "../styles"

Rectangle {
    id: root
    anchors.fill: parent
    color: Theme.overlay
    visible: false
    focus: visible

    property string title: ""
    property int cardWidth: 400
    property int cardHeight: 0
    default property alias content: bodyColumn.data

    signal closed()

    function open() {
        visible = true
        forceActiveFocus()
    }

    function close() {
        visible = false
        closed()
    }

    Keys.onEscapePressed: root.close()
    MouseArea {
        anchors.fill: parent
        hoverEnabled: true
        onClicked: root.close()
    }

    Rectangle {
        id: card
        anchors.centerIn: parent
        width: Math.min(parent.width - 32, root.cardWidth)
        height: root.cardHeight > 0
            ? Math.min(parent.height - 32, root.cardHeight)
            : bodyColumn.implicitHeight + 40
        radius: 12
        color: Theme.bgSurface
        border.color: Theme.border
        border.width: 1

        MouseArea {
            anchors.fill: parent
        }

        ColumnLayout {
            id: bodyColumn
            anchors.fill: parent
            anchors.margins: 20
            spacing: 14

            RowLayout {
                Layout.fillWidth: true
                visible: root.title !== ""

                Text {
                    text: root.title
                    color: Theme.textPrimary
                    font.pixelSize: 16
                    font.bold: true
                    Layout.fillWidth: true
                }

                IconButton {
                    glyph: "✕"
                    glyphSize: 13
                    onClicked: root.close()
                }
            }
        }
    }
}
