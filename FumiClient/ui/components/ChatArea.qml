import QtQuick
import QtQuick.Controls
import QtQuick.Layouts
import ".."

Rectangle {
    id: root
    color: Theme.bgBase

    signal membersClicked()

    readonly property bool hasActiveChat: networkManager.activeChatId !== ""
    readonly property bool isGroup: networkManager.activeChatType === "group"

    ColumnLayout {
        anchors.fill: parent
        spacing: 0
        visible: root.hasActiveChat

        Rectangle {
            Layout.fillWidth: true
            Layout.preferredHeight: 60
            color: Theme.bgSurface

            RowLayout {
                anchors.fill: parent
                anchors.leftMargin: 16
                anchors.rightMargin: 16
                spacing: 12

                Avatar {
                    size: 38
                    name: networkManager.activeChatName
                    url: networkManager.activeChatAvatar
                    color: root.isGroup ? Theme.mintMuted : Theme.mint
                    textColor: root.isGroup ? Theme.mintSoft : Theme.textOnMint
                }

                ColumnLayout {
                    Layout.fillWidth: true
                    spacing: 2

                    Text {
                        text: networkManager.activeChatName || ""
                        textFormat: Text.PlainText
                        color: Theme.textPrimary
                        font.pixelSize: 15
                        font.bold: true
                        elide: Text.ElideRight
                        Layout.fillWidth: true
                    }

                    Text {
                        text: "Груповий чат"
                        color: Theme.mintSoft
                        font.pixelSize: 11
                        visible: root.isGroup
                    }
                }

                AppButton {
                    text: "Учасники"
                    kind: "secondary"
                    implicitHeight: 32
                    visible: root.isGroup
                    onClicked: root.membersClicked()
                }
            }

            Rectangle {
                anchors.bottom: parent.bottom
                width: parent.width
                height: 1
                color: Theme.border
            }
        }

        ListView {
            id: messagesListView
            Layout.fillWidth: true
            Layout.fillHeight: true
            clip: true
            spacing: 8
            header: Item { height: 12 }
            footer: Item { height: 12 }
            leftMargin: 16
            rightMargin: 16
            model: networkManager.messageModel

            section.property: "dateText"
            section.delegate: Item {
                width: messagesListView.width - 32
                height: 34

                Rectangle {
                    anchors.centerIn: parent
                    width: dateLabel.implicitWidth + 20
                    height: 22
                    radius: 11
                    color: Theme.bgElevated

                    Text {
                        id: dateLabel
                        anchors.centerIn: parent
                        text: section
                        color: Theme.textSecondary
                        font.pixelSize: 11
                    }
                }
            }

            property bool followTail: true

            onMovementEnded: {
                followTail = atYEnd
                if (atYBeginning) networkManager.loadOlderMessages()
            }
            onCountChanged: if (followTail) Qt.callLater(positionViewAtEnd)

            Connections {
                target: networkManager.messageModel
                function onModelReset() {
                    messagesListView.followTail = true
                    Qt.callLater(messagesListView.positionViewAtEnd)
                }
                function onRowsInserted(parent, first, last) {
                    if (first === 0 && !messagesListView.followTail)
                        Qt.callLater(messagesListView.positionViewAtIndex, last + 1, ListView.Beginning)
                }
            }

            delegate: Item {
                width: messagesListView.width - 32
                height: bubbleRect.height

                Rectangle {
                    id: bubbleRect
                    width: Math.min(bubbleContent.implicitWidth + 24, parent.width * 0.72)
                    height: bubbleContent.implicitHeight + 16
                    radius: 14
                    color: model.isMine ? Theme.mint : Theme.bgElevated
                    border.color: model.isMine ? "transparent" : Theme.border
                    border.width: model.isMine ? 0 : 1
                    anchors.right: model.isMine ? parent.right : undefined
                    anchors.left: model.isMine ? undefined : parent.left

                    ColumnLayout {
                        id: bubbleContent
                        anchors.fill: parent
                        anchors.margins: 8
                        anchors.leftMargin: 12
                        anchors.rightMargin: 12
                        spacing: 3

                        Text {
                            text: model.senderName || ""
                            textFormat: Text.PlainText
                            color: Theme.mintSoft
                            font.pixelSize: 11
                            font.bold: true
                            visible: root.isGroup && !model.isMine && text.length > 0
                        }

                        Text {
                            text: model.text || ""
                            textFormat: Text.PlainText
                            color: model.isMine ? Theme.textOnMint : Theme.textPrimary
                            font.pixelSize: 14
                            wrapMode: Text.Wrap
                            Layout.fillWidth: true
                        }

                        Text {
                            readonly property string stateMark: model.status === 1
                                ? " • надсилається"
                                : (model.status === 2 ? " • не надіслано" : "")
                            text: (model.formattedTime || "") + stateMark
                            color: model.isMine ? Theme.textOnMint : Theme.textMuted
                            opacity: model.isMine ? 0.75 : 1.0
                            font.pixelSize: 10
                            Layout.alignment: Qt.AlignRight
                        }
                    }
                }
            }
        }

        Rectangle {
            Layout.fillWidth: true
            Layout.preferredHeight: 62
            color: Theme.bgSurface

            Rectangle {
                anchors.top: parent.top
                width: parent.width
                height: 1
                color: Theme.border
            }

            RowLayout {
                anchors.fill: parent
                anchors.margins: 10
                spacing: 10

                AppTextField {
                    id: messageInput
                    Layout.fillWidth: true
                    Layout.fillHeight: true
                    placeholderText: "Напишіть повідомлення..."
                    fieldRadius: 12
                    font.pixelSize: 14
                    maximumLength: 4096

                    Keys.onReturnPressed: sendBtn.triggerSend()
                    Keys.onEnterPressed: sendBtn.triggerSend()
                }

                IconButton {
                    id: sendBtn
                    Layout.preferredWidth: 44
                    Layout.fillHeight: true
                    glyph: ">"
                    glyphSize: 18
                    cornerRadius: 12
                    glyphColor: Theme.textOnMint
                    glyphHoverColor: Theme.textOnMint
                    baseColor: Theme.mint
                    hoverColor: Theme.mintHover

                    function triggerSend() {
                        const txt = messageInput.text.trim()
                        if (txt.length === 0) return
                        messagesListView.followTail = true
                        networkManager.sendMessage(txt)
                        messageInput.clear()
                    }

                    onClicked: triggerSend()
                }
            }
        }
    }
}
