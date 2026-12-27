import QtQuick
import QtQuick.Effects
import "../styles"

Rectangle {
    id: root

    property string name: ""
    property string url: ""
    property int size: 40
    property color textColor: Theme.mintSoft

    implicitWidth: size
    implicitHeight: size
    radius: size / 2
    color: Theme.mintMuted

    Text {
        anchors.centerIn: parent
        visible: avatarImage.status !== Image.Ready
        text: root.name.length > 0 ? root.name.substring(0, 1).toUpperCase() : "?"
        textFormat: Text.PlainText
        color: root.textColor
        font.pixelSize: Math.round(root.size * 0.4)
        font.bold: true
    }

    Image {
        id: avatarImage
        anchors.fill: parent
        source: networkManager.avatarSource(root.url)
        sourceSize.width: 256
        fillMode: Image.PreserveAspectCrop
        asynchronous: true
        mipmap: true
        visible: false
    }

    Rectangle {
        id: avatarMask
        anchors.fill: parent
        radius: root.radius
        layer.enabled: true
        visible: false
    }

    MultiEffect {
        anchors.fill: parent
        source: avatarImage
        maskEnabled: true
        maskSource: avatarMask
        maskThresholdMin: 0.5
        maskSpreadAtMin: 1.0
        visible: avatarImage.status === Image.Ready
    }
}
