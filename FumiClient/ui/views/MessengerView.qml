import QtQuick
import QtQuick.Controls
import QtQuick.Layouts
import "../components"

Item {
    id: messengerRoot

    RowLayout {
        anchors.fill: parent
        spacing: 0

        // Боковое меню
        SideToolBar {
            Layout.fillHeight: true
            onProfileClicked: profileOverlay.visible = true
            onContactsClicked: console.log("Открыты контакты")
            onSettingsClicked: console.log("Открыты настройки")
        }

        // Область чатов
        SplitView {
            Layout.fillWidth: true
            Layout.fillHeight: true
            orientation: Qt.Horizontal

            // Левая панель: Список диалогов / поиск
            Rectangle {
                SplitView.preferredWidth: 290
                SplitView.minimumWidth: 220
                SplitView.maximumWidth: 400
                color: "#1e1e2e"

                ColumnLayout {
                    anchors.fill: parent
                    anchors.margins: 12
                    spacing: 12

                    // Поиск
                    TextField {
                        Layout.fillWidth: true
                        placeholderText: "Поиск пользователей..."
                        placeholderTextColor: "#6c7086"
                        color: "#cdd6f4"
                        selectByMouse: true

                        background: Rectangle {
                            color: "#181825"
                            radius: 10
                            border.color: parent.activeFocus ? "#5865f2" : "#313244"
                            border.width: 1
                        }

                        onTextEdited: networkManager.fetchUsers(text)
                    }

                    // Список пользователей
                    ListView {
                        id: usersListView
                        Layout.fillWidth: true
                        Layout.fillHeight: true
                        clip: true
                        spacing: 6
                        model: networkManager.users

                        delegate: ItemDelegate {
                            width: ListView.view.width
                            height: 60

                            background: Rectangle {
                                color: modelData.id === networkManager.activeTargetId
                                    ? "#313244"
                                    : (hoverHandler.hovered ? "#2b2d31" : "transparent")
                                radius: 12
                                Behavior on color { ColorAnimation { duration: 100 } }
                                HoverHandler { id: hoverHandler }
                            }

                            contentItem: RowLayout {
                                anchors.fill: parent
                                anchors.margins: 8
                                spacing: 12

                                // Аватар
                                Rectangle {
                                    width: 40; height: 40; radius: 20
                                    color: "#5865f2"
                                    Text {
                                        text: modelData.username ? modelData.username.substring(0, 1).toUpperCase() : "?"
                                        color: "#ffffff"
                                        font.bold: true
                                        font.pixelSize: 16
                                        anchors.centerIn: parent
                                    }
                                }

                                ColumnLayout {
                                    Layout.fillWidth: true
                                    spacing: 2

                                    RowLayout {
                                        Text {
                                            text: modelData.username
                                            color: "#cdd6f4"
                                            font.bold: true
                                            font.pixelSize: 14
                                            Layout.fillWidth: true
                                            elide: Text.ElideRight
                                        }

                                        // Время последнего сообщения
                                        Text {
                                            text: modelData.lastMessageTime ? modelData.lastMessageTime : ""
                                            color: "#a6adc8"
                                            font.pixelSize: 11
                                        }
                                    }

                                    RowLayout {
                                        Text {
                                            text: modelData.lastMessage ? modelData.lastMessage : "Нажмите, чтобы открыть чат"
                                            color: "#a6adc8"
                                            font.pixelSize: 12
                                            Layout.fillWidth: true
                                            elide: Text.ElideRight
                                        }

                                        // Бейдж непрочитанных сообщений
                                        Rectangle {
                                            width: 20; height: 20; radius: 10
                                            color: "#f38ba8"
                                            visible: modelData.unreadCount && modelData.unreadCount > 0
                                            Text {
                                                text: modelData.unreadCount ? modelData.unreadCount : ""
                                                color: "#11111b"
                                                font.pixelSize: 11
                                                font.bold: true
                                                anchors.centerIn: parent
                                            }
                                        }
                                    }
                                }
                            }

                            onClicked: networkManager.selectUser(modelData.id, modelData.username)
                        }
                    }
                }
            }

            // Правая панель: Чат
            ChatArea {
                SplitView.fillWidth: true
                contactName: networkManager.activeTargetName !== "" ? networkManager.activeTargetName : "Выберите чат"
                onMessageSent: (text) => networkManager.sendMessage(text)
            }
        }
    }

    // Оверлей профиля
    ProfileView {
        id: profileOverlay
        anchors.fill: parent
    }
}