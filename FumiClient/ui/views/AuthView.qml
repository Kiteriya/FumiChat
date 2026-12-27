import QtQuick
import QtQuick.Controls
import QtQuick.Layouts
import "../components"
import "../styles"

Rectangle {
    id: authRoot
    color: Theme.bgBase

    property string errorText: ""
    property bool busy: false

    property bool isRegistration: false

    function check() {
        const email = emailField.text.trim().toLowerCase()
        if (isRegistration) {
            if (firstNameField.text.trim() === "" || lastNameField.text.trim() === "")
                return "Введіть ім'я та прізвище"
            if (usernameField.text.trim().length < 3 || usernameField.text.trim().length > 32)
                return "Логін має містити від 3 до 32 символів"
            if (!/^[a-z0-9._-]+@nure\.ua$/.test(email))
                return "Потрібна пошта, що закінчується на @nure.ua"
            if (!/^[А-ЩЬЮЯІЇЄҐ]{2,12}-\d{2}-\d{1,2}$/.test(groupField.text.trim().toUpperCase()))
                return "Номер групи українськими літерами, наприклад КІУКІ-24-2"
            if (passwordField.text.length < 8)
                return "Пароль має містити щонайменше 8 символів"
        }
        if (email === "" || passwordField.text === "")
            return "Введіть пошту та пароль"
        return ""
    }

    function submit() {
        if (busy) return
        errorText = check()
        if (errorText !== "") return

        busy = true
        if (isRegistration) {
            networkManager.registerUser({
                first_name: firstNameField.text.trim(),
                last_name: lastNameField.text.trim(),
                username: usernameField.text.trim(),
                email: emailField.text.trim(),
                group: groupField.text.trim(),
                password: passwordField.text
            })
        } else {
            networkManager.loginUser(emailField.text.trim(), passwordField.text)
        }
    }

    Connections {
        target: networkManager
        function onAuthError(message) {
            authRoot.busy = false
            authRoot.errorText = message
        }
    }

    Rectangle {
        anchors.centerIn: parent
        width: 360
        height: cardColumn.implicitHeight + 56
        radius: 14
        color: Theme.bgSurface
        border.color: Theme.border
        border.width: 1

        ColumnLayout {
            id: cardColumn
            anchors.fill: parent
            anchors.margins: 28
            spacing: 0

            Rectangle {
                Layout.alignment: Qt.AlignHCenter
                width: 48; height: 48; radius: 12
                color: Theme.mint

                Text {
                    anchors.centerIn: parent
                    text: "F"
                    color: Theme.textOnMint
                    font.pixelSize: 24
                    font.bold: true
                }
            }

            Text {
                Layout.alignment: Qt.AlignHCenter
                Layout.topMargin: 14
                text: "FumiChat"
                color: Theme.textPrimary
                font.pixelSize: 22
                font.bold: true
            }

            Text {
                Layout.alignment: Qt.AlignHCenter
                Layout.topMargin: 4
                text: authRoot.isRegistration ? "Реєстрація студента" : "Вхід в акаунт"
                color: Theme.textSecondary
                font.pixelSize: 13
            }

            RowLayout {
                Layout.fillWidth: true
                Layout.topMargin: 10
                spacing: 10
                visible: authRoot.isRegistration

                AppTextField {
                    id: firstNameField
                    Layout.fillWidth: true
                    Layout.preferredWidth: 1
                    placeholderText: "Ім'я"
                    maximumLength: 50
                }

                AppTextField {
                    id: lastNameField
                    Layout.fillWidth: true
                    Layout.preferredWidth: 1
                    placeholderText: "Прізвище"
                    maximumLength: 50
                }
            }

            RowLayout {
                Layout.fillWidth: true
                Layout.topMargin: 10
                spacing: 10
                visible: authRoot.isRegistration

                AppTextField {
                    id: usernameField
                    Layout.fillWidth: true
                    Layout.preferredWidth: 1
                    placeholderText: "Логін"
                    maximumLength: 32
                }

                AppTextField {
                    id: groupField
                    Layout.fillWidth: true
                    Layout.preferredWidth: 1
                    placeholderText: "Номер групи"
                    maximumLength: 20
                }
            }

            AppTextField {
                id: emailField
                Layout.fillWidth: true
                Layout.topMargin: authRoot.isRegistration ? 10 : 24
                placeholderText: "Пошта @nure.ua"
                onAccepted: passwordField.forceActiveFocus()
            }

            AppTextField {
                id: passwordField
                Layout.fillWidth: true
                Layout.topMargin: 10
                placeholderText: "Пароль"
                echoMode: showPassLabel.shown ? TextInput.Normal : TextInput.Password
                rightPadding: 66
                onAccepted: authRoot.submit()

                Text {
                    id: showPassLabel
                    property bool shown: false
                    anchors.right: parent.right
                    anchors.rightMargin: 12
                    anchors.verticalCenter: parent.verticalCenter
                    text: shown ? "Сховати" : "Показати"
                    color: passHover.hovered ? Theme.mint : Theme.textSecondary
                    font.pixelSize: 11

                    HoverHandler { id: passHover; cursorShape: Qt.PointingHandCursor }
                    TapHandler { onTapped: showPassLabel.shown = !showPassLabel.shown }
                }
            }

            Text {
                Layout.fillWidth: true
                Layout.topMargin: 12
                visible: authRoot.errorText !== ""
                text: authRoot.errorText
                textFormat: Text.PlainText
                color: Theme.danger
                font.pixelSize: 12
                wrapMode: Text.Wrap
            }

            AppButton {
                id: loginBtn
                Layout.fillWidth: true
                Layout.topMargin: 22
                implicitHeight: 42
                text: authRoot.isRegistration ? "Зареєструватися" : "Увійти"
                enabled: !authRoot.busy
                onClicked: authRoot.submit()
            }

            RowLayout {
                Layout.fillWidth: true
                Layout.topMargin: 12
                spacing: 10
                Rectangle { Layout.fillWidth: true; height: 1; color: Theme.border }
                Text { text: "або"; color: Theme.textMuted; font.pixelSize: 11 }
                Rectangle { Layout.fillWidth: true; height: 1; color: Theme.border }
            }

            AppButton {
                Layout.fillWidth: true
                Layout.topMargin: 12
                implicitHeight: 42
                kind: "secondary"
                text: authRoot.isRegistration ? "У мене вже є акаунт" : "Створити акаунт"
                enabled: !authRoot.busy
                onClicked: {
                    authRoot.isRegistration = !authRoot.isRegistration
                    authRoot.errorText = ""
                }
            }
        }
    }

    Component.onCompleted: emailField.forceActiveFocus()
}
