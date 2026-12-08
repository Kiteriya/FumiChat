import QtQuick
import QtQuick.Controls
import QtQuick.Layouts

Rectangle {
    id: root
    required property ApplicationWindow window
    implicitHeight: 38
    color: "#181825"

    DragHandler {
        onActiveChanged: if (active) root.window.startSystemMove()
    }

    TapHandler {
        onDoubleTapped: {
                root.window.visibility === Window.Maximized
                ? root.window.showNormal()
                : root.window.showMaximized()
        }
    }

    RowLayout {
        anchors.fill: parent
        anchors.leftMargin: 14
        spacing: 0

        // Логотип и Название
        RowLayout {
            spacing: 8
            Rectangle {
                width: 18; height: 18; radius: 5
                color: "#5865f2"
                Text {
                    text: "F"
                    color: "#ffffff"
                    font.bold: true
                    font.pixelSize: 11
                    anchors.centerIn: parent
                }
            }
            Label {
                text: "FumiChat"
                color: "#cdd6f4"
                font.pixelSize: 13
                font.bold: true
            }
        }

        Item { Layout.fillWidth: true }

        // Кнопки управления окном
        Row {
            Layout.fillHeight: true

            Rectangle {
                width: 46; height: parent.height
                color: minBtnHandler.hovered ? "#313244" : "transparent"
                Text { text: "─"; color: "#a6adc8"; font.pixelSize: 10; anchors.centerIn: parent }
                HoverHandler { id: minBtnHandler }
                TapHandler { onTapped: root.window.showMinimized() }
            }

            Rectangle {
                width: 46; height: parent.height
                color: maxBtnHandler.hovered ? "#313244" : "transparent"
                Text {
                    text: root.window.visibility === Window.Maximized ? "❐" : "☐"
                    color: "#a6adc8"; font.pixelSize: 12; anchors.centerIn: parent
                }
                HoverHandler { id: maxBtnHandler }
                TapHandler {
                    onTapped: {
                            root.window.visibility === Window.Maximized
                            ? root.window.showNormal()
                            : root.window.showMaximized()
                    }
                }
            }

            Rectangle {
                width: 46; height: parent.height
                color: closeBtnHandler.hovered ? "#f38ba8" : "transparent"
                Text {
                    text: "✕"
                    color: closeBtnHandler.hovered ? "#11111b" : "#a6adc8"
                    font.pixelSize: 12; font.bold: true; anchors.centerIn: parent
                }
                HoverHandler { id: closeBtnHandler }
                TapHandler { onTapped: root.window.close() }
            }
        }
    }
}