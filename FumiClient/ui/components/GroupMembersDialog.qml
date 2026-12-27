import QtQuick
import QtQuick.Controls
import QtQuick.Layouts
import "../styles"

ModalOverlay {
    id: dialogOverlay
    title: "Учасники групи"
    cardWidth: 420
    cardHeight: 520

    readonly property var members: networkManager.activeGroupMembers
    readonly property var memberIds: members.map(member => member.id)
    readonly property bool isOwner: members.some(
        member => member.id === networkManager.currentUserId && member.role === "owner")
    readonly property var candidates: networkManager.friends.filter(
        friend => memberIds.indexOf(friend.id) === -1)

    function open() {
        networkManager.loadGroupMembers(networkManager.activeChatId)
        networkManager.loadFriends()
        visible = true
        forceActiveFocus()
    }

    Connections {
        target: networkManager
        function onActiveChatChanged() { dialogOverlay.visible = false }
    }

    ListView {
        id: membersList
        Layout.fillWidth: true
        Layout.fillHeight: true
        clip: true
        spacing: 6
        model: dialogOverlay.members

        delegate: UserListItem {
            width: membersList.width
            user: modelData
            subtitle: "@" + modelData.username + (modelData.role === "owner" ? " • власник" : "")

            AppButton {
                text: "Вилучити"
                kind: "danger"
                implicitHeight: 30
                visible: dialogOverlay.isOwner && modelData.id !== networkManager.currentUserId
                onClicked: networkManager.removeGroupMember(networkManager.activeChatId, modelData.id)
            }
        }
    }

    Text {
        text: "Додати друзів"
        color: Theme.textSecondary
        font.pixelSize: 12
        font.bold: true
        visible: dialogOverlay.candidates.length > 0 && !networkManager.isStudyGroupChat
    }

    ListView {
        id: candidatesList
        Layout.fillWidth: true
        Layout.preferredHeight: Math.min(contentHeight, 150)
        visible: dialogOverlay.candidates.length > 0 && !networkManager.isStudyGroupChat
        clip: true
        spacing: 6
        model: dialogOverlay.candidates

        delegate: UserListItem {
            width: candidatesList.width
            user: modelData

            AppButton {
                text: "Додати"
                kind: "secondary"
                implicitHeight: 30
                onClicked: networkManager.addGroupMembers(networkManager.activeChatId, [modelData.id])
            }
        }
    }

    AppButton {
        visible: !networkManager.isStudyGroupChat
        text: dialogOverlay.isOwner ? "Вийти та видалити групу" : "Вийти з групи"
        kind: "danger"
        Layout.fillWidth: true
        onClicked: networkManager.removeGroupMember(networkManager.activeChatId, networkManager.currentUserId)
    }
}
