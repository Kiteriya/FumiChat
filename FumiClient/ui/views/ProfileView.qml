import QtQuick
import QtQuick.Controls
import QtQuick.Layouts
import QtQuick.Dialogs
import "../components"
import "../styles"

ModalOverlay {
    id: profileOverlay
    title: isEditing ? "Редагування профілю" : "Профіль"
    cardWidth: 440

    property bool isEditing: false
    property string statusMessage: ""
    property bool statusIsError: false

    readonly property var profile: networkManager.currentProfile || ({})
    readonly property string profileId: profile.id || ""
    readonly property string profileName: profile.name || ""
    readonly property string profileUsername: profile.username || ""
    readonly property string profileBio: profile.bio || ""
    readonly property string profileAvatarUrl: profile.avatar_url || ""
    readonly property string friendStatus: profile.friend_status || "none"
    readonly property bool isOwnProfile: profileId === networkManager.currentUserId

    onClosed: {
        isEditing = false
        statusMessage = ""
    }

    function startEditing() {
        bioEdit.text = profileBio
        statusMessage = ""
        statusIsError = false
        isEditing = true
    }

    Connections {
        target: networkManager
        function onProfileSaved(message) {
            profileOverlay.isEditing = false
            profileOverlay.statusMessage = message
            profileOverlay.statusIsError = false
            clearStatusTimer.restart()
        }
        function onAvatarSaved(message) {
            profileOverlay.statusMessage = message
            profileOverlay.statusIsError = false
            clearStatusTimer.restart()
        }
        function onProfileSaveError(error) {
            profileOverlay.statusMessage = error
            profileOverlay.statusIsError = true
        }
    }

    FileDialog {
        id: avatarDialog
        title: "Виберіть аватар"
        nameFilters: ["Зображення (*.png *.jpg *.jpeg)"]
        onAccepted: {
            profileOverlay.statusMessage = ""
            networkManager.uploadAvatar(selectedFile)
        }
    }

    Timer {
        id: clearStatusTimer
        interval: 3000
        onTriggered: {
            if (!profileOverlay.statusIsError) {
                profileOverlay.statusMessage = ""
            }
        }
    }

    RowLayout {
        Layout.fillWidth: true
        spacing: 14

        Avatar {
            size: 56
            name: profileOverlay.profileName
            url: profileOverlay.profileAvatarUrl
            color: Theme.mint
            textColor: Theme.textOnMint
        }

        ColumnLayout {
            Layout.fillWidth: true
            spacing: 2

            Text {
                text: profileOverlay.profileName || "Користувач"
                textFormat: Text.PlainText
                color: Theme.textPrimary
                font.pixelSize: 17
                font.bold: true
                elide: Text.ElideRight
                Layout.fillWidth: true
            }

            Text {
                text: "@" + profileOverlay.profileUsername
                    + (profileOverlay.profile.group ? " • " + profileOverlay.profile.group : "")
                    + (profileOverlay.profile.email ? "\n" + profileOverlay.profile.email : "")
                textFormat: Text.PlainText
                color: Theme.textSecondary
                font.pixelSize: 12
            }
        }
    }

    ColumnLayout {
        Layout.fillWidth: true
        spacing: 10
        visible: !profileOverlay.isEditing

        Text {
            text: "Про себе"
            color: Theme.textSecondary
            font.pixelSize: 12
            font.bold: true
        }

        Rectangle {
            Layout.fillWidth: true
            implicitHeight: Math.max(54, bioReadText.implicitHeight + 20)
            radius: 10
            color: Theme.bgElevated
            border.color: Theme.border
            border.width: 1

            Text {
                id: bioReadText
                anchors.fill: parent
                anchors.margins: 10
                text: profileOverlay.profileBio || "Інформація не вказана"
                textFormat: Text.PlainText
                color: profileOverlay.profileBio ? Theme.textPrimary : Theme.textMuted
                font.pixelSize: 14
                wrapMode: Text.Wrap
            }
        }

        RowLayout {
            Layout.fillWidth: true
            Layout.topMargin: 4
            spacing: 10

            AppButton {
                text: "Редагувати"
                visible: profileOverlay.isOwnProfile
                Layout.fillWidth: true
                onClicked: profileOverlay.startEditing()
            }

            AppButton {
                text: "Написати"
                visible: !profileOverlay.isOwnProfile
                Layout.fillWidth: true
                onClicked: {
                    networkManager.selectUser(profileOverlay.profileId, profileOverlay.profileName)
                    profileOverlay.close()
                }
            }

            AppButton {
                text: {
                    switch (profileOverlay.friendStatus) {
                        case "accepted":         return "У друзях"
                        case "pending_sent":     return "Заявку надіслано"
                        case "pending_received": return "Прийняти заявку"
                        default:                 return "Додати в друзі"
                    }
                }
                kind: "secondary"
                visible: !profileOverlay.isOwnProfile
                enabled: profileOverlay.friendStatus === "none" || profileOverlay.friendStatus === "pending_received"
                Layout.fillWidth: true
                onClicked: networkManager.addFriend(profileOverlay.profileId)
            }
        }
    }

    ColumnLayout {
        Layout.fillWidth: true
        spacing: 10
        visible: profileOverlay.isEditing

        RowLayout {
            Layout.fillWidth: true

            Text {
                text: "Про себе"
                color: Theme.textSecondary
                font.pixelSize: 12
                font.bold: true
                Layout.fillWidth: true
            }

            Text {
                text: bioEdit.text.length + " / 255"
                color: bioEdit.text.length > 255 ? Theme.danger : Theme.textMuted
                font.pixelSize: 11
            }
        }

        ScrollView {
            Layout.fillWidth: true
            Layout.preferredHeight: 96

            TextArea {
                id: bioEdit
                placeholderText: "Розкажіть про себе..."
                placeholderTextColor: Theme.textMuted
                color: Theme.textPrimary
                wrapMode: TextEdit.Wrap
                selectByMouse: true

                background: Rectangle {
                    color: Theme.bgElevated
                    radius: 10
                    border.color: bioEdit.text.length > 255
                        ? Theme.danger
                        : (bioEdit.activeFocus ? Theme.mint : Theme.border)
                    border.width: 1
                }
            }
        }

        AppButton {
            text: "Змінити аватар (PNG або JPG, до 3 МБ)"
            kind: "secondary"
            Layout.fillWidth: true
            onClicked: avatarDialog.open()
        }

        RowLayout {
            Layout.fillWidth: true
            Layout.topMargin: 4
            spacing: 10

            AppButton {
                text: "Скасувати"
                kind: "secondary"
                Layout.fillWidth: true
                onClicked: {
                    profileOverlay.isEditing = false
                    profileOverlay.statusMessage = ""
                }
            }

            AppButton {
                text: "Зберегти"
                enabled: bioEdit.text.length <= 255
                Layout.fillWidth: true
                onClicked: {
                    profileOverlay.statusMessage = ""
                    networkManager.updateProfile(bioEdit.text)
                }
            }
        }
    }

    Text {
        Layout.fillWidth: true
        text: profileOverlay.statusMessage
        textFormat: Text.PlainText
        color: profileOverlay.statusIsError ? Theme.danger : Theme.mintSoft
        font.pixelSize: 12
        wrapMode: Text.Wrap
        visible: profileOverlay.statusMessage.length > 0
    }
}
