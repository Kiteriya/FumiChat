import QtQuick
import QtQuick.Controls
import QtQuick.Layouts

Rectangle {
    id: authRoot
    color: "#181825"

    // Мягкий градиентный фон
    Rectangle {
        anchors.fill: parent
        gradient: Gradient {
            GradientStop { position: 0.0; color: "#181825" }
            GradientStop { position: 1.0; color: "#11111b" }
        }
    }

    // Карточка формы
    Rectangle {
        anchors.centerIn: parent
        width: 360
        height: cardColumn.implicitHeight + 50
        radius: 20
        color: "#1e1e2e"
        border.color: "#313244"
        border.width: 1

        ColumnLayout {
            id: cardColumn
            anchors.fill: parent
            anchors.margins: 30
            spacing: 16

            // Иконка и Заголовок
            ColumnLayout {
                Layout.alignment: Qt.AlignHCenter
                spacing: 8

                Rectangle {
                    Layout.alignment: Qt.AlignHCenter
                    width: 56; height: 56; radius: 18
                    color: "#5865f2"
                    Text { text: "💬"; font.pixelSize: 28; anchors.centerIn: parent }
                }

                Text {
                    text: "FumiChat"
                    color: "#cdd6f4"
                    font.pixelSize: 24
                    font.bold: true
                    Layout.alignment: Qt.AlignHCenter
                }

                Text {
                    text: "Добро пожаловать обратно!"
                    color: "#a6adc8"
                    font.pixelSize: 13
                    Layout.alignment: Qt.AlignHCenter
                }
            }

            Item { Layout.preferredHeight: 6 }

            // Поля ввода
            ColumnLayout {
                Layout.fillWidth: true
                spacing: 12

                TextField {
                    id: loginField
                    placeholderText: "Имя пользователя"
                    placeholderTextColor: "#6c7086"
                    color: "#cdd6f4"
                    selectByMouse: true
                    Layout.fillWidth: true
                    background: Rectangle {
                        color: parent.activeFocus ? "#181825" : "#313244"
                        radius: 10
                        border.color: parent.activeFocus ? "#5865f2" : "transparent"
                        border.width: 1
                    }
                }

                TextField {
                    id: passwordField
                    placeholderText: "Пароль"
                    placeholderTextColor: "#6c7086"
                    echoMode: TextInput.Password
                    color: "#cdd6f4"
                    selectByMouse: true
                    Layout.fillWidth: true
                    background: Rectangle {
                        color: parent.activeFocus ? "#181825" : "#313244"
                        radius: 10
                        border.color: parent.activeFocus ? "#5865f2" : "transparent"
                        border.width: 1
                    }
                    onAccepted: loginBtn.clicked()
                }
            }

            Item { Layout.preferredHeight: 6 }

            // Кнопки действия
            ColumnLayout {
                Layout.fillWidth: true
                spacing: 10

                Button {
                    id: loginBtn
                    text: "Войти"
                    Layout.fillWidth: true
                    Layout.preferredHeight: 42
                    contentItem: Text {
                        text: parent.text
                        color: "#ffffff"
                        font.bold: true
                        font.pixelSize: 14
                        horizontalAlignment: Text.AlignHCenter
                        verticalAlignment: Text.AlignVCenter
                    }
                    background: Rectangle {
                        color: parent.hovered ? "#4752c4" : "#5865f2"
                        radius: 10
                    }
                    onClicked: {
                        if (loginField.text !== "" && passwordField.text !== "")
                            networkManager.userLogin(loginField.text, passwordField.text)
                    }
                }

                Button {
                    text: "Создать аккаунт"
                    Layout.fillWidth: true
                    Layout.preferredHeight: 42
                    contentItem: Text {
                        text: parent.text
                        color: "#cdd6f4"
                        font.bold: true
                        font.pixelSize: 14
                        horizontalAlignment: Text.AlignHCenter
                        verticalAlignment: Text.AlignVCenter
                    }
                    background: Rectangle {
                        color: parent.hovered ? "#313244" : "transparent"
                        radius: 10
                        border.color: "#313244"
                        border.width: 1
                    }
                    onClicked: {
                        if (loginField.text !== "" && passwordField.text !== "")
                            networkManager.userRegister(loginField.text, passwordField.text)
                    }
                }
            }
        }
    }
}