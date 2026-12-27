import QtQuick
import QtQuick.Controls
import "../styles"

Button {
    id: ctl

    property string glyph: ""
    property color glyphColor: Theme.textSecondary
    property color glyphHoverColor: Theme.textPrimary
    property color baseColor: "transparent"
    property color hoverColor: Theme.bgHover
    property color borderColor: "transparent"
    property int glyphSize: 14
    property int cornerRadius: 8
    property string tip: ""

    implicitWidth: 32
    implicitHeight: 32
    padding: 0
    hoverEnabled: true

    ToolTip.visible: tip !== "" && hovered
    ToolTip.text: tip
    ToolTip.delay: 400

    contentItem: Text {
        text: ctl.glyph
        color: ctl.hovered ? ctl.glyphHoverColor : ctl.glyphColor
        font.pixelSize: ctl.glyphSize
        font.bold: true
        horizontalAlignment: Text.AlignHCenter
        verticalAlignment: Text.AlignVCenter
    }

    background: Rectangle {
        radius: ctl.cornerRadius
        color: ctl.hovered ? ctl.hoverColor : ctl.baseColor
        border.color: ctl.borderColor
        border.width: 1
    }

    MouseArea {
        anchors.fill: parent
        acceptedButtons: Qt.NoButton
        cursorShape: Qt.PointingHandCursor
    }
}
