import QtQuick
import QtQuick.Controls
import QtQuick.Layouts

Rectangle {
    id: root
    color: "#181825"

    property string contactName: "Выберите чат"
    signal messageSent(string text)

    ColumnLayout {
        anchors.fill: parent
        spacing: 0

        // Шапка чата
        Rectangle {
            Layout.fillWidth: true
            Layout.preferredHeight: 56
            color: "#1e1e2e"
            border.color: "#313244"
            border.width: 1

            RowLayout {
                anchors.fill: parent
                anchors.leftMargin: 16
                anchors.rightMargin: 16
                spacing: 12

                Rectangle {
                    width: 36; height: 36; radius: 18
                    color: "#313244"
                    Text {
                        text: root.contactName !== "" ? root.contactName.substring(0, 1).toUpperCase() : "?"
                        color: "#cdd6f4"
                        font.bold: true
                        anchors.centerIn: parent
                    }
                }

                ColumnLayout {
                    spacing: 2
                    Text {
                        text: root.contactName
                        color: "#cdd6f4"
                        font.bold: true
                        font.pixelSize: 15
                    }
                    Text {
                        text: "в сети"
                        color: "#a6e3a1"
                        font.pixelSize: 11
                    }
                }

                Item { Layout.fillWidth: true }
            }
        }

        // Лента сообщений
        ListView {
            id: messageList
            Layout.fillWidth: true
            Layout.fillHeight: true
            Layout.margins: 16
            clip: true
            spacing: 10
            model: networkManager.messageModel

            onContentYChanged: {
                if (atYBeginning && count > 0 && networkManager.hasMoreHistory && !networkManager.isLoadingHistory) {
                    networkManager.loadOlderMessages()
                }
            }

            header: Item {
                width: messageList.width
                height: networkManager.hasMoreHistory ? 40 : 0
                visible: networkManager.hasMoreHistory && messageList.count > 0

                Button {
                    anchors.centerIn: parent
                    text: networkManager.isLoadingHistory ? "Загрузка..." : "Загрузить ранние сообщения"
                    enabled: !networkManager.isLoadingHistory
                    onClicked: networkManager.loadOlderMessages()
                }
            }

            delegate: Item {
                width: messageList.width
                height: bubble.height + 4

                Rectangle {
                    id: bubble
                    width: Math.min(msgText.implicitWidth + timeText.implicitWidth + 36, messageList.width * 0.65)
                    height: Math.max(msgText.implicitHeight + 18, 38)
                    radius: 14
                    color: model.isMine ? "#5865f2" : "#2b2d31"
                    anchors.right: model.isMine ? parent.right : undefined
                    anchors.left: model.isMine ? undefined : parent.left

                    RowLayout {
                        anchors.fill: parent
                        anchors.margins: 10
                        spacing: 8

                        Text {
                            id: msgText
                            text: model.payload
                            color: "#ffffff"
                            font.pixelSize: 14
                            wrapMode: Text.Wrap
                            Layout.fillWidth: true
                        }

                        // Время отправки (например, 14:32)
                        Text {
                            id: timeText
                            text: {
                                var date = new Date(model.timestamp)
                                return Qt.formatDateTime(date, "hh:mm")
                            }
                            color: model.isMine ? "#b5bac1" : "#a6adc8"
                            font.pixelSize: 10
                            Layout.alignment: Qt.AlignBottom
                        }
                    }
                }
            }
        }

        Connections {
            target: networkManager
            function onActiveChatChanged() {
                Qt.callLater(() => messageList.positionViewAtEnd())
            }
        }

        // Поле ввода сообщения
        Rectangle {
            Layout.fillWidth: true
            Layout.preferredHeight: 64
            color: "#1e1e2e"

            RowLayout {
                anchors.fill: parent
                anchors.margins: 12
                spacing: 10

                TextField {
                    id: inputField
                    placeholderText: "Напишите сообщение..."
                    placeholderTextColor: "#6c7086"
                    color: "#cdd6f4"
                    selectByMouse: true
                    Layout.fillWidth: true
                    Layout.fillHeight: true

                    background: Rectangle {
                        color: "#181825"
                        radius: 12
                        border.color: parent.activeFocus ? "#5865f2" : "#313244"
                        border.width: 1
                    }

                    onAccepted: sendBtn.clicked()
                }

                Button {
                    id: sendBtn
                    Layout.preferredWidth: 44
                    Layout.fillHeight: true

                    contentItem: Text {
                        text: "➔"
                        color: "#ffffff"
                        font.pixelSize: 16
                        anchors.centerIn: parent
                    }

                    background: Rectangle {
                        color: sendBtn.hovered ? "#4752c4" : "#5865f2"
                        radius: 12
                    }

                    onClicked: {
                        if (inputField.text.trim() !== "") {
                            networkManager.sendMessage(inputField.text)
                            inputField.clear()
                        }
                    }
                }
            }
        }
    }
}