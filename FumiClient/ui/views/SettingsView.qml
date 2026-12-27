import QtQuick
import QtQuick.Controls
import QtQuick.Layouts
import "../components"
import "../styles"

ModalOverlay {
    id: settingsOverlay
    title: "Налаштування"
    cardWidth: 440

    property string statusText: ""
    property bool isError: false

    onVisibleChanged: {
        if (visible) groupField.text = networkManager.myGroup
    }

    onClosed: {
        statusText = ""
        clearFields()
    }

    function clearFields() {
        oldPasswordField.clear()
        newPasswordField.clear()
        repeatPasswordField.clear()
    }

    function showStatus(text, error) {
        statusText = text
        isError = error
    }

    function changePassword() {
        if (oldPasswordField.text === "") {
            showStatus("Введіть поточний пароль", true)
        } else if (newPasswordField.text.length < 8) {
            showStatus("Новий пароль має містити щонайменше 8 символів", true)
        } else if (newPasswordField.text !== repeatPasswordField.text) {
            showStatus("Паролі не збігаються", true)
        } else {
            showStatus("", false)
            networkManager.changePassword(oldPasswordField.text, newPasswordField.text)
        }
    }

    Connections {
        target: networkManager
        function onPasswordChanged() {
            settingsOverlay.clearFields()
            settingsOverlay.showStatus("Пароль змінено", false)
        }
        function onStudyGroupChanged() {
            settingsOverlay.showStatus("Групу змінено", false)
        }
        function onStudyGroupError(message) {
            settingsOverlay.showStatus(message, true)
        }
        function onPasswordError(message) {
            settingsOverlay.showStatus(message, true)
        }
    }

    Text {
        text: "Навчальна група"
        color: Theme.textSecondary
        font.pixelSize: 12
        font.bold: true
    }

    RowLayout {
        Layout.fillWidth: true
        spacing: 10

        AppTextField {
            id: groupField
            Layout.fillWidth: true
            placeholderText: "Номер групи"
            maximumLength: 20
        }

        AppButton {
            text: "Змінити"
            implicitHeight: 40
            enabled: groupField.text.trim() !== "" && groupField.text.trim() !== networkManager.myGroup
            onClicked: networkManager.changeStudyGroup(groupField.text.trim())
        }
    }

    Text {
        text: "Зміна пароля"
        color: Theme.textSecondary
        font.pixelSize: 12
        font.bold: true
    }

    AppTextField {
        id: oldPasswordField
        Layout.fillWidth: true
        placeholderText: "Поточний пароль"
        echoMode: TextInput.Password
    }

    AppTextField {
        id: newPasswordField
        Layout.fillWidth: true
        placeholderText: "Новий пароль (від 8 символів)"
        echoMode: TextInput.Password
    }

    AppTextField {
        id: repeatPasswordField
        Layout.fillWidth: true
        placeholderText: "Повторіть новий пароль"
        echoMode: TextInput.Password
        onAccepted: settingsOverlay.changePassword()
    }

    Text {
        Layout.fillWidth: true
        visible: text !== ""
        text: settingsOverlay.statusText
        color: settingsOverlay.isError ? Theme.danger : Theme.mintSoft
        font.pixelSize: 12
        wrapMode: Text.Wrap
    }

    AppButton {
        text: "Змінити пароль"
        Layout.fillWidth: true
        onClicked: settingsOverlay.changePassword()
    }

    Rectangle {
        Layout.fillWidth: true
        height: 1
        color: Theme.border
    }

    AppButton {
        text: "Вийти з акаунту"
        kind: "danger"
        Layout.fillWidth: true
        onClicked: {
            settingsOverlay.close()
            networkManager.logout()
        }
    }
}
