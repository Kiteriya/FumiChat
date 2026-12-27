import QtQuick
import QtQuick.Controls
import QtQuick.Layouts
import QtQuick.Window
import ".."
import "../components"

Item {
    id: messengerRoot

    readonly property bool showingSearch: searchField.text.trim().length > 0

    Timer {
        id: searchDebounceTimer
        interval: 300
        onTriggered: networkManager.fetchUsers(searchField.text.trim())
    }

    Timer {
        interval: 1000
        running: !networkManager.isConnected
        onTriggered: offlineBanner.visible = true
    }

    Rectangle {
        id: offlineBanner
        anchors.top: parent.top
        width: parent.width
        height: visible ? 28 : 0
        visible: false
        color: Theme.dangerBg

        Text {
            anchors.centerIn: parent
            text: "Немає з'єднання"
            color: Theme.danger
            font.pixelSize: 12
            font.bold: true
        }
    }

    RowLayout {
        anchors.top: offlineBanner.bottom
        anchors.bottom: parent.bottom
        width: parent.width
        spacing: 0

        SideToolBar {
            Layout.fillHeight: true
            onProfileClicked: {
                networkManager.loadProfile("")
                profileOverlay.open()
            }
            onChatsClicked: {
                searchField.clear()
                networkManager.fetchChats()
            }
            onContactsClicked: friendsOverlay.open()
            onSettingsClicked: settingsOverlay.open()
        }

        SplitView {
            Layout.fillWidth: true
            Layout.fillHeight: true

            handle: Rectangle {
                implicitWidth: 1
                color: Theme.border
            }

            Rectangle {
                SplitView.preferredWidth: 300
                SplitView.minimumWidth: 240
                SplitView.maximumWidth: 420
                color: Theme.bgSurface

                ColumnLayout {
                    anchors.fill: parent
                    anchors.margins: 12
                    spacing: 10

                    RowLayout {
                        Layout.fillWidth: true
                        spacing: 8

                        AppTextField {
                            id: searchField
                            Layout.fillWidth: true
                            placeholderText: "Пошук за логіном..."

                            onTextChanged: {
                                if (text.trim().length > 0) {
                                    searchDebounceTimer.restart()
                                } else {
                                    searchDebounceTimer.stop()
                                    networkManager.fetchChats()
                                }
                            }
                        }

                        IconButton {
                            Layout.preferredWidth: 38
                            Layout.preferredHeight: 38
                            glyph: "+"
                            glyphSize: 20
                            cornerRadius: 10
                            tip: "Створити групу"
                            glyphColor: Theme.textOnMint
                            glyphHoverColor: Theme.textOnMint
                            baseColor: Theme.mint
                            hoverColor: Theme.mintHover
                            onClicked: createGroupDialog.open()
                        }
                    }

                    Label {
                        text: messengerRoot.showingSearch ? "Результати пошуку" : "Чати"
                        color: Theme.textSecondary
                        font.pixelSize: 12
                        font.bold: true
                    }

                    ListView {
                        id: usersListView
                        Layout.fillWidth: true
                        Layout.fillHeight: true
                        clip: true
                        spacing: 6
                        model: messengerRoot.showingSearch ? networkManager.searchResults : networkManager.chats

                        delegate: Rectangle {
                            readonly property bool isSelected: modelData.id === networkManager.activeChatId
                            width: ListView.view.width
                            height: 60
                            radius: 12
                            color: isSelected
                                ? Theme.bgActive
                                : (itemMouse.containsMouse ? Theme.bgHover : "transparent")
                            border.color: isSelected ? Theme.borderStrong : "transparent"
                            border.width: 1

                            RowLayout {
                                anchors.fill: parent
                                anchors.margins: 8
                                spacing: 12

                                Avatar {
                                    name: modelData.name || ""
                                    url: modelData.avatar_url || ""
                                    color: modelData.type === "group" ? Theme.mintMuted : Theme.mint
                                    textColor: modelData.type === "group" ? Theme.mintSoft : Theme.textOnMint
                                }

                                ColumnLayout {
                                    Layout.fillWidth: true
                                    spacing: 2

                                    RowLayout {
                                        Layout.fillWidth: true

                                        Text {
                                            text: modelData.name || ""
                                            textFormat: Text.PlainText
                                            color: Theme.textPrimary
                                            font.bold: true
                                            font.pixelSize: 14
                                            Layout.fillWidth: true
                                            elide: Text.ElideRight
                                        }

                                        Text {
                                            text: modelData.lastMessageTime || ""
                                            color: Theme.textMuted
                                            font.pixelSize: 11
                                        }
                                    }

                                    RowLayout {
                                        Layout.fillWidth: true
                                        spacing: 6

                                        Text {
                                            text: modelData.lastMessage || (messengerRoot.showingSearch ? "@" + modelData.username : "Немає повідомлень")
                                            textFormat: Text.PlainText
                                            color: Theme.textSecondary
                                            font.pixelSize: 12
                                            Layout.fillWidth: true
                                            elide: Text.ElideRight
                                        }

                                        Rectangle {
                                            visible: modelData.has_unread === true
                                            width: 10
                                            height: 10
                                            radius: 5
                                            color: Theme.mint
                                        }
                                    }
                                }
                            }

                            MouseArea {
                                id: itemMouse
                                anchors.fill: parent
                                hoverEnabled: true
                                cursorShape: Qt.PointingHandCursor
                                onClicked: {
                                    const targetName = modelData.name || ""
                                    const chatType = modelData.type || "direct"
                                    if (messengerRoot.showingSearch) {
                                        networkManager.loadProfile(modelData.id)
                                        profileOverlay.open()
                                    } else {
                                        networkManager.selectChat(modelData.id, targetName, chatType)
                                    }
                                }
                            }
                        }
                    }
                }
            }

            ChatArea {
                SplitView.fillWidth: true
                SplitView.fillHeight: true
                onMembersClicked: groupMembersDialog.open()
            }
        }
    }

    ProfileView {
        id: profileOverlay
        anchors.fill: parent
    }

    FriendsView {
        id: friendsOverlay
        anchors.fill: parent
    }

    CreateGroupDialog {
        id: createGroupDialog
        anchors.fill: parent
    }

    SettingsView {
        id: settingsOverlay
        anchors.fill: parent
    }

    GroupMembersDialog {
        id: groupMembersDialog
        anchors.fill: parent
    }

    Rectangle {
        id: notificationToast
        width: Math.min(Math.max(toastContent.implicitWidth + 28, 220), 360)
        implicitHeight: toastContent.implicitHeight + 20
        radius: 12
        color: Theme.bgElevated
        border.color: Theme.mint
        border.width: 1
        anchors.right: parent.right
        anchors.bottom: parent.bottom
        anchors.margins: 20
        visible: opacity > 0
        opacity: 0.0
        z: 90

        property string toastType: "friend"
        property string targetChatId: ""
        property string targetChatName: ""
        property string targetChatType: "direct"

        Behavior on opacity { NumberAnimation { duration: 200 } }

        ColumnLayout {
            id: toastContent
            anchors.fill: parent
            anchors.margins: 10
            anchors.leftMargin: 14
            anchors.rightMargin: 14
            spacing: 2

            Text {
                id: toastTitleLabel
                textFormat: Text.PlainText
                Layout.fillWidth: true
                color: Theme.mintSoft
                font.pixelSize: 13
                font.bold: true
                elide: Text.ElideRight
            }

            Text {
                id: toastPreviewLabel
                textFormat: Text.PlainText
                Layout.fillWidth: true
                color: Theme.textPrimary
                font.pixelSize: 12
                elide: Text.ElideRight
                visible: text.length > 0
            }
        }

        TapHandler {
            onTapped: {
                notificationToast.opacity = 0.0
                toastHideTimer.stop()
                if (notificationToast.toastType === "message" && notificationToast.targetChatId !== "") {
                    networkManager.selectChat(
                        notificationToast.targetChatId,
                        notificationToast.targetChatName,
                        notificationToast.targetChatType
                    )
                } else if (notificationToast.toastType === "friend") {
                    friendsOverlay.open()
                }
            }
        }

        Timer {
            id: toastHideTimer
            interval: 4000
            onTriggered: notificationToast.opacity = 0.0
        }
    }

    Connections {
        target: networkManager

        function onFriendNotificationReceived(username, action) {
            notificationToast.toastType = "friend"
            notificationToast.targetChatId = ""
            notificationToast.targetChatName = ""
            notificationToast.targetChatType = "direct"

            toastTitleLabel.text = action === "accepted" ? "Заявку прийнято" : "Нова заявка в друзі"
            toastPreviewLabel.text = action === "accepted"
                ? (username + " прийняв(ла) вашу заявку")
                : ("Від користувача " + username)

            notificationToast.opacity = 1.0
            toastHideTimer.restart()
        }

        function onConnectionChanged() {
            if (networkManager.isConnected) offlineBanner.visible = false
        }

        function onOperationFailed(error) {
            notificationToast.toastType = "error"
            toastTitleLabel.text = "Помилка"
            toastPreviewLabel.text = error
            notificationToast.opacity = 1.0
            toastHideTimer.restart()
        }

        function onMessageNotificationReceived(chatId, chatName, chatType, senderName, previewText) {
            if (chatId === networkManager.activeChatId) return

            notificationToast.toastType = "message"
            notificationToast.targetChatId = chatId
            notificationToast.targetChatName = chatName
            notificationToast.targetChatType = chatType

            toastTitleLabel.text = (chatType === "group")
                ? (chatName + " • " + senderName)
                : chatName
            toastPreviewLabel.text = previewText

            notificationToast.opacity = 1.0
            toastHideTimer.restart()
        }
    }
}
