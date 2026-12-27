import QtQuick
import QtQuick.Controls
import QtQuick.Layouts
import "../components"
import "../styles"

ModalOverlay {
    id: friendsOverlay
    title: "Друзі та заявки"
    cardWidth: 500
    cardHeight: 540

    function open() {
        networkManager.loadIncomingRequests()
        networkManager.loadFriends()
        visible = true
        forceActiveFocus()
    }

    Text {
        text: "ВХІДНІ ЗАЯВКИ (" + networkManager.incomingRequestsCount + ")"
        color: Theme.mint
        font.pixelSize: 11
        font.bold: true
        visible: networkManager.incomingRequestsCount > 0
    }

    ListView {
        id: requestsListView
        Layout.fillWidth: true
        Layout.preferredHeight: Math.min(contentHeight, 170)
        visible: networkManager.incomingRequestsCount > 0
        clip: true
        spacing: 6
        model: networkManager.incomingRequests

        delegate: UserListItem {
            width: requestsListView.width
            user: modelData

            AppButton {
                text: "Прийняти"
                implicitHeight: 30
                leftPadding: 12
                rightPadding: 12
                onClicked: networkManager.addFriend(modelData.id)
            }

            AppButton {
                text: "Відхилити"
                kind: "danger"
                implicitHeight: 30
                leftPadding: 12
                rightPadding: 12
                onClicked: networkManager.removeFriendOrRequest(modelData.id)
            }
        }
    }

    Text {
        text: "УСІ ДРУЗІ (" + networkManager.friends.length + ")"
        color: Theme.textSecondary
        font.pixelSize: 11
        font.bold: true
    }

    ListView {
        id: friendsListView
        Layout.fillWidth: true
        Layout.fillHeight: true
        clip: true
        spacing: 6
        model: networkManager.friends

        Label {
            anchors.centerIn: parent
            text: "Список друзів порожній"
            color: Theme.textMuted
            visible: friendsListView.count === 0
        }

        delegate: UserListItem {
            width: friendsListView.width
            user: modelData

            AppButton {
                text: "Написати"
                implicitHeight: 30
                leftPadding: 12
                rightPadding: 12
                onClicked: {
                    networkManager.selectUser(modelData.id, modelData.name)
                    friendsOverlay.close()
                }
            }

            AppButton {
                text: "Видалити"
                kind: "secondary"
                implicitHeight: 30
                leftPadding: 12
                rightPadding: 12
                onClicked: networkManager.removeFriendOrRequest(modelData.id)
            }
        }
    }
}
