cmake_minimum_required(VERSION 4.3)

project(FumiClient LANGUAGES CXX)

set(CMAKE_CXX_STANDARD 20)
set(CMAKE_CXX_STANDARD_REQUIRED ON)

find_package(Qt6 REQUIRED COMPONENTS Quick QuickControls2 Network WebSockets Sql)
qt_policy(SET QTP0001 NEW)
qt_policy(SET QTP0004 NEW)

qt_standard_project_setup()

qt_add_executable(FumiClient WIN32
        app.rc
        src/main.cpp
        src/networkManager/httpClient.h
        src/networkManager/httpClient.cpp
        src/networkManager/wsClient.cpp
        src/networkManager/wsClient.h
        src/networkManager/networkManager.cpp
        src/networkManager/networkManager.h
        src/networkManager/networkFactory.h
        src/models/messageListModel.cpp
        src/models/messageListModel.h
        src/database/localDatabase.cpp
        src/database/localDatabase.h
)

set_source_files_properties(ui/styles/Theme.qml
        PROPERTIES QT_QML_SINGLETON_TYPE TRUE
)

qt_add_qml_module(FumiClient
        URI FumiClient
        VERSION 1.0
        QML_FILES
        ui/Main.qml

        ui/styles/Theme.qml

        ui/components/AppButton.qml
        ui/components/AppTextField.qml
        ui/components/Avatar.qml
        ui/components/ChatArea.qml
        ui/components/IconButton.qml
        ui/components/ModalOverlay.qml
        ui/components/SideToolBar.qml
        ui/components/TitleBar.qml
        ui/components/UserListItem.qml
        ui/components/CreateGroupDialog.qml
        ui/components/GroupMembersDialog.qml

        ui/views/AuthView.qml
        ui/views/FriendsView.qml
        ui/views/MessengerView.qml
        ui/views/ProfileView.qml
        ui/views/SettingsView.qml
        RESOURCES
        ui/styles/qmldir
)

target_link_libraries(FumiClient
        PRIVATE Qt6::Quick
        PRIVATE Qt6::Network
        PRIVATE Qt6::WebSockets
        PRIVATE Qt6::Sql
        PRIVATE Qt6::QuickControls2
)

target_compile_definitions(FumiClient
        PRIVATE FUMI_QT_PLUGIN_DIR="${QT6_INSTALL_PREFIX}/${QT6_INSTALL_PLUGINS}"
)
