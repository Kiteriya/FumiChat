import QtQuick
import QtQuick.Controls
import "../styles"

TextField {
    id: ctl

    property color fieldColor: Theme.bgElevated
    property int fieldRadius: 10

    implicitHeight: 40
    leftPadding: 12
    rightPadding: 12
    font.pixelSize: 13
    color: Theme.textPrimary
    placeholderTextColor: Theme.textMuted
    selectByMouse: true
    verticalAlignment: TextInput.AlignVCenter
    hoverEnabled: true

    background: Rectangle {
        radius: ctl.fieldRadius
        color: ctl.activeFocus ? Theme.bgBase : ctl.fieldColor
        border.width: 1
        border.color: ctl.activeFocus ? Theme.mint : (ctl.hovered ? Theme.borderStrong : Theme.border)
    }
}
