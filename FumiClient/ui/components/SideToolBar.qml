import QtQuick
import QtQuick.Controls
import QtQuick.Layouts
import ".."

Rectangle {
    id: toolBarRoot
    width: 64
    color: Theme.bgBase

    signal profileClicked()
    signal chatsClicked()
    signal contactsClicked()
    signal settingsClicked()

    Rectangle {
        anchors.right: parent.right
        width: 1
        height: parent.height
        color: Theme.border
    }

    ColumnLayout {
        anchors.fill: parent
        anchors.topMargin: 12
        anchors.bottomMargin: 12
        spacing: 10

        Button {
            id: profileNavBtn
            Layout.alignment: Qt.AlignHCenter
            Layout.preferredWidth: 44
            Layout.preferredHeight: 44
            ToolTip.visible: hovered
            ToolTip.text: "Профіль (" + (networkManager.myName || networkManager.username) + ")"

            horizontalPadding: 0
            verticalPadding: 0

            contentItem: Avatar {
                size: 44
                name: networkManager.myName || networkManager.username
                url: networkManager.myAvatarUrl
                color: profileNavBtn.hovered ? Theme.mintHover : Theme.mint
                textColor: Theme.textOnMint
            }

            background: null

            onClicked: toolBarRoot.profileClicked()
        }

        Rectangle {
            Layout.alignment: Qt.AlignHCenter
            width: 32
            height: 2
            radius: 1
            color: Theme.border
        }

        IconButton {
            id: chatsNavBtn
            Layout.alignment: Qt.AlignHCenter
            Layout.preferredWidth: 44
            Layout.preferredHeight: 44
            glyph: "Ч"
            glyphSize: 16
            cornerRadius: 12
            tip: "Чати"
            glyphColor: Theme.textPrimary
            baseColor: Theme.bgElevated
            borderColor: Theme.border
            onClicked: toolBarRoot.chatsClicked()
        }

        IconButton {
            id: friendsNavBtn
            Layout.alignment: Qt.AlignHCenter
            Layout.preferredWidth: 44
            Layout.preferredHeight: 44
            glyph: "Д"
            glyphSize: 16
            cornerRadius: 12
            tip: "Друзі"
            glyphColor: Theme.textPrimary
            baseColor: Theme.bgElevated
            borderColor: Theme.border
            onClicked: toolBarRoot.contactsClicked()

            Rectangle {
                implicitWidth: Math.max(18, badgeText.implicitWidth + 8)
                height: 18
                radius: 9
                color: Theme.mint
                border.color: Theme.bgBase
                border.width: 2
                anchors.top: parent.top
                anchors.right: parent.right
                anchors.topMargin: -2
                anchors.rightMargin: -2
                visible: networkManager.incomingRequestsCount > 0

                Text {
                    id: badgeText
                    anchors.centerIn: parent
                    text: networkManager.incomingRequestsCount > 99 ? "99+" : networkManager.incomingRequestsCount
                    color: Theme.textOnMint
                    font.pixelSize: 10
                    font.bold: true
                }
            }
        }

        Item { Layout.fillHeight: true }

        IconButton {
            id: settingsNavBtn
            Layout.alignment: Qt.AlignHCenter
            Layout.preferredWidth: 44
            Layout.preferredHeight: 44
            glyph: "Н"
            glyphSize: 16
            cornerRadius: 12
            tip: "Налаштування"
            onClicked: toolBarRoot.settingsClicked()
        }
    }
}
