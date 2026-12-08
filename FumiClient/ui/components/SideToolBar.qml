import QtQuick
import QtQuick.Controls
import QtQuick.Layouts

Rectangle {
    id: root
    implicitWidth: 68
    color: "#11111b"

    signal profileClicked()
    signal contactsClicked()
    signal settingsClicked()

    property string activeTab: "chats" // "chats", "contacts", "profile"

    ColumnLayout {
        anchors.fill: parent
        anchors.topMargin: 12
        anchors.bottomMargin: 12
        spacing: 12

        // Иконка Главного Лого / Чатов
        ToolTabButton {
            iconText: "💬"
            tooltipText: "Чаты"
            isActive: root.activeTab === "chats"
            onClicked: {
                root.activeTab = "chats"
            }
        }

        // Иконка Друзья
        ToolTabButton {
            iconText: "👥"
            tooltipText: "Друзья"
            isActive: root.activeTab === "contacts"
            onClicked: {
                root.activeTab = "contacts"
                networkManager.fetchFriends()
                root.contactsClicked()
            }
        }

        // Иконка Профиль
        ToolTabButton {
            iconText: "👤"
            tooltipText: "Мой Профиль"
            isActive: root.activeTab === "profile"
            onClicked: {
                networkManager.fetchProfile("")
                root.profileClicked()
            }
        }

        Item { Layout.fillHeight: true }

        // Иконка Настройки
        ToolTabButton {
            iconText: "⚙"
            tooltipText: "Настройки"
            onClicked: root.settingsClicked()
        }
    }

    // Кастомный компонент кнопки для бокового меню
    component ToolTabButton : Rectangle {
        id: btn
        property string iconText: ""
        property string tooltipText: ""
        property bool isActive: false
        signal clicked()

        Layout.alignment: Qt.AlignHCenter
        width: 48
        height: 48
        radius: isActive || hoverHandler.hovered ? 16 : 24
        color: isActive ? "#5865f2" : (hoverHandler.hovered ? "#313244" : "#1e1e2e")

        Behavior on radius { NumberAnimation { duration: 150 } }
        Behavior on color { ColorAnimation { duration: 150 } }

        Text {
            anchors.centerIn: parent
            text: btn.iconText
            font.pixelSize: 20
        }

        ToolTip.visible: hoverHandler.hovered
        ToolTip.text: btn.tooltipText
        ToolTip.delay: 300

        HoverHandler { id: hoverHandler }
        TapHandler { onTapped: btn.clicked() }
    }
}