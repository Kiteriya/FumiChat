import QtQuick
import QtQuick.Controls
import QtQuick.Layouts
import "../styles"

ModalOverlay {
    id: dialogOverlay
    title: "Новий груповий чат"
    cardWidth: 380
    cardHeight: 450

    property var selectedMemberIds: []

    function open() {
        groupNameField.clear()
        selectedMemberIds = []
        networkManager.loadFriends()
        visible = true
        forceActiveFocus()
    }

    function toggleMember(userId) {
        var idx = selectedMemberIds.indexOf(userId)
        var copy = selectedMemberIds.slice()
        if (idx === -1) copy.push(userId)
        else copy.splice(idx, 1)
        selectedMemberIds = copy
    }

    AppTextField {
        id: groupNameField
        Layout.fillWidth: true
        placeholderText: "Назва групи..."
    }

    Text {
        text: "Виберіть учасників (" + dialogOverlay.selectedMemberIds.length + "):"
        color: Theme.textSecondary
        font.pixelSize: 12
        font.bold: true
    }

    ListView {
        id: friendsSelectList
        Layout.fillWidth: true
        Layout.fillHeight: true
        clip: true
        spacing: 6
        model: networkManager.friends

        delegate: UserListItem {
            id: memberRow
            width: friendsSelectList.width
            user: modelData
            highlighted: dialogOverlay.selectedMemberIds.indexOf(modelData.id) !== -1
            clickable: true
            onClicked: dialogOverlay.toggleMember(modelData.id)

            Rectangle {
                width: 20
                height: 20
                radius: 6
                color: memberRow.highlighted ? Theme.mint : Theme.bgBase
                border.color: memberRow.highlighted ? Theme.mint : Theme.borderStrong
                border.width: 1

                Text {
                    visible: memberRow.highlighted
                    anchors.centerIn: parent
                    text: "✓"
                    color: Theme.textOnMint
                    font.pixelSize: 12
                    font.bold: true
                }
            }
        }
    }

    RowLayout {
        Layout.fillWidth: true
        spacing: 10

        AppButton {
            text: "Скасувати"
            kind: "secondary"
            Layout.fillWidth: true
            onClicked: dialogOverlay.close()
        }

        AppButton {
            text: "Створити групу"
            Layout.fillWidth: true
            enabled: groupNameField.text.trim().length > 0 && dialogOverlay.selectedMemberIds.length > 0
            onClicked: {
                networkManager.createGroup(groupNameField.text.trim(), dialogOverlay.selectedMemberIds)
                dialogOverlay.close()
            }
        }
    }
}
