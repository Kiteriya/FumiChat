import QtQuick
import QtQuick.Controls
import "../styles"

Button {
    id: ctl

    property string kind: "primary"

    readonly property color fillCol: {
        if (!enabled) return Theme.bgElevated
        switch (kind) {
            case "primary":   return hovered ? Theme.mintHover : Theme.mint
            case "danger":    return hovered ? Theme.dangerBg : "transparent"
            default:          return hovered ? Theme.bgHover : Theme.bgElevated
        }
    }

    readonly property color borderCol: {
        if (!enabled) return Theme.border
        switch (kind) {
            case "secondary": return Theme.borderStrong
            case "danger":    return Theme.danger
            default:          return "transparent"
        }
    }

    readonly property color labelCol: {
        if (!enabled) return Theme.textMuted
        switch (kind) {
            case "primary":   return Theme.textOnMint
            case "danger":    return Theme.danger
            default:          return Theme.textPrimary
        }
    }

    implicitHeight: 38
    implicitWidth: contentItem.implicitWidth + leftPadding + rightPadding
    leftPadding: 16
    rightPadding: 16
    font.pixelSize: 13
    font.bold: true
    hoverEnabled: true

    contentItem: Text {
        text: ctl.text
        font: ctl.font
        color: ctl.labelCol
        elide: Text.ElideRight
        horizontalAlignment: Text.AlignHCenter
        verticalAlignment: Text.AlignVCenter
    }

    background: Rectangle {
        radius: 10
        color: ctl.fillCol
        border.width: ctl.borderCol.a > 0 ? 1 : 0
        border.color: ctl.borderCol
    }

    MouseArea {
        anchors.fill: parent
        acceptedButtons: Qt.NoButton
        cursorShape: Qt.PointingHandCursor
    }
}
