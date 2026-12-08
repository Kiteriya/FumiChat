cmake_minimum_required(VERSION 4.3)

project(FumiClient LANGUAGES CXX)

set(CMAKE_CXX_STANDARD 20)
set(CMAKE_CXX_STANDARD_REQUIRED ON)

find_package(Qt6 REQUIRED COMPONENTS Quick Network WebSockets Sql)
qt_policy(SET QTP0001 NEW)
qt_policy(SET QTP0004 NEW)

qt_standard_project_setup()

qt_add_executable(FumiClient
        src/main.cpp
        src/networkManager/httpClient.h
        src/networkManager/httpClient.h
        src/networkManager/httpClient.cpp
        src/networkManager/DTO/userAuth_DTO.h
        src/networkManager/wsClient.cpp
        src/networkManager/wsClient.h
        src/networkManager/networkManager.cpp
        src/networkManager/networkManager.h
        src/models/messageListModel.cpp
        src/models/messageListModel.h
        src/database/localDatabase.cpp
        src/database/localDatabase.h
)

qt_add_qml_module(FumiClient
        URI FumiClient
        VERSION 1.0
        QML_FILES
        ui/Main.qml
        ui/components/TitleBar.qml
        ui/views/AuthView.qml
        ui/views/MessengerView.qml
        ui/views/ProfileView.qml
        ui/components/SideToolBar.qml
        ui/components/ChatArea.qml
)

target_link_libraries(FumiClient
        PRIVATE Qt6::Quick
        PRIVATE Qt6::Network
        PRIVATE Qt6::WebSockets
        PRIVATE Qt6::Sql
)