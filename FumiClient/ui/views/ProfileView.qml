import QtQuick
import QtQuick.Controls
import QtQuick.Layouts

Rectangle {
    id: overlayRoot
    anchors.fill: parent
    color: "#aa11111b" // Полупрозрачный затемненный фон
    visible: false
    opacity: visible ? 1.0 : 0.0

    Behavior on opacity { NumberAnimation { duration: 200 } }

    property var profileData: networkManager.currentProfile

    // Закрытие при клике по затемненному фону
    TapHandler {
        onTapped: overlayRoot.visible = false
    }

    // Диалоговое окно профиля
    Rectangle {
        id: profileCard
        anchors.centerIn: parent
        width: 360
        height: profileColumn.implicitHeight + 40
        radius: 20
        color: "#1e1e2e"
        border.color: "#313244"
        border.width: 1

        // Блокируем проброс кликов сквозь карточку
        TapHandler {}

        ColumnLayout {
            id: profileColumn
            anchors.fill: parent
            anchors.margins: 24
            spacing: 14

            // Кнопка закрытия
            RowLayout {
                Layout.fillWidth: true
                Item { Layout.fillWidth: true }
                Rectangle {
                    width: 28; height: 28; radius: 14
                    color: closeTap.hovered ? "#313244" : "transparent"
                    Text { text: "✕"; color: "#a6adc8"; anchors.centerIn: parent }
                    HoverHandler { id: closeTap }
                    TapHandler { onTapped: overlayRoot.visible = false }
                }
            }

            // Аватар пользователя
            Rectangle {
                Layout.alignment: Qt.AlignHCenter
                width: 80; height: 80; radius: 40
                color: "#5865f2"

                Text {
                    anchors.centerIn: parent
                    text: profileData && profileData.username ? profileData.username.substring(0, 1).toUpperCase() : "?"
                    color: "#ffffff"
                    font.pixelSize: 34
                    font.bold: true
                }
            }

            // Имя пользователя
            Text {
                Layout.alignment: Qt.AlignHCenter
                text: profileData ? (profileData.username || "Пользователь") : ""
                color: "#cdd6f4"
                font.pixelSize: 20
                font.bold: true
            }

            // Описание (Bio)
            Text {
                Layout.alignment: Qt.AlignHCenter
                Layout.fillWidth: true
                text: profileData && profileData.bio ? profileData.bio : "Пользователь пока не добавил описание."
                color: "#a6adc8"
                font.pixelSize: 13
                wrapMode: Text.Wrap
                horizontalAlignment: Text.AlignHCenter
            }

            Item { Layout.preferredHeight: 8 }

            // Динамическая кнопка взаимодействия
            Button {
                id: actionBtn
                Layout.fillWidth: true
                Layout.preferredHeight: 40
                visible: profileData && profileData.id !== undefined

                text: {
                    if (!profileData) return ""
                    switch (profileData.friend_status) {
                        case "accepted":          return "В друзьях ✓"
                        case "pending_sent":      return "Заявка отправлена"
                        case "pending_received":  return "Принять заявку"
                        default:                  return "Добавить в друзья"
                    }
                }

                enabled: profileData && (profileData.friend_status === "none" || profileData.friend_status === "pending_received")

                contentItem: Text {
                    text: parent.text
                    color: "#ffffff"
                    font.bold: true
                    horizontalAlignment: Text.AlignHCenter
                    verticalAlignment: Text.AlignVCenter
                }

                background: Rectangle {
                    color: actionBtn.enabled ? (actionBtn.hovered ? "#4752c4" : "#5865f2") : "#313244"
                    radius: 10
                }

                onClicked: {
                    if (profileData && profileData.id) {
                        networkManager.addFriend(profileData.id)
                    }
                }
            }
        }
    }
}