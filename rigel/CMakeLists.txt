# Prototype de la nouvelle interface tactile du NanoKVM Go+.
# Compile LVGL 9.2 (même commit que kvm_ui : 933b2352) avec le lv_conf.h du
# boîtier, puis les pages, et produit un exécutable qui rend chaque page en PNG.
cmake_minimum_required(VERSION 3.25)
project(ui2 C CXX)
set(CMAKE_CXX_STANDARD 20)
set(CMAKE_C_STANDARD 11)

set(LVGL_DIR "" CACHE PATH "Racine du dépôt LVGL au commit épinglé")
if(NOT LVGL_DIR)
	message(FATAL_ERROR "Passer -DLVGL_DIR=<chemin vers lvgl>")
endif()

file(GLOB_RECURSE LVGL_SRC ${LVGL_DIR}/src/*.c ${LVGL_DIR}/src/*.cpp)
add_library(lvgl STATIC ${LVGL_SRC})
target_include_directories(lvgl PUBLIC ${LVGL_DIR} ${CMAKE_SOURCE_DIR}/config)
target_compile_definitions(lvgl PUBLIC LV_CONF_INCLUDE_SIMPLE)
if(RIGEL_APPAREIL)
	target_compile_options(lvgl PRIVATE -O2)
endif()

file(GLOB FONTS ${CMAKE_SOURCE_DIR}/fonts/*.c)
set(INTERFACE src/pages.cpp src/app.cpp src/i18n.cpp src/journal.cpp src/applis.cpp icons/icons.c icons/orion_logo.c ${FONTS})

option(RIGEL_APPAREIL "Programmes du boîtier (rigel_ui, rigel_garde) au lieu de l'outil de rendu" OFF)
if(RIGEL_APPAREIL)
	# Liés statiquement : aucune dépendance à la version de la glibc ou de
	# libstdc++ du système de Sipeed (inconnue tant qu'elle n'est pas mesurée).
	add_executable(rigel_ui src/appareil/main_appareil.cpp src/appareil/materiel.cpp ${INTERFACE})
	target_include_directories(rigel_ui PRIVATE ${LVGL_DIR})
	target_compile_options(rigel_ui PRIVATE -O2)
	target_link_options(rigel_ui PRIVATE -static)
	target_link_libraries(rigel_ui PRIVATE lvgl m pthread)
	add_executable(rigel_garde src/appareil/rigel_garde.c)
	target_compile_options(rigel_garde PRIVATE -Os -Wall -Wextra)
	# Où le garde trouve rigel_ui : /var/lib/rigel/rigel_ui quand Rigel est
	# installé à côté du firmware de Sipeed (installer.sh) ; /kvmcomm/ui/rigel_ui
	# quand il fait partie du paquet kvmcomm (firmware Rigel complet, build.py).
	set(RIGEL_CHEMIN_UI "/var/lib/rigel/rigel_ui" CACHE STRING "Chemin de rigel_ui sur le boîtier")
	target_compile_definitions(rigel_garde PRIVATE RIGEL="${RIGEL_CHEMIN_UI}")
	target_link_options(rigel_garde PRIVATE -static)
	# Gardien du démarrage d'Orion (24/12), lancé par orion-garde.service.
	add_executable(orion_garde src/appareil/orion_garde.c)
	target_compile_options(orion_garde PRIVATE -Os -Wall -Wextra)
	target_link_options(orion_garde PRIVATE -static)
	target_link_libraries(orion_garde PRIVATE pthread)
else()
	add_executable(ui2_rendu src/main.cpp ${INTERFACE})
	target_include_directories(ui2_rendu PRIVATE /usr/include/stb ${LVGL_DIR})
	target_link_libraries(ui2_rendu PRIVATE lvgl m pthread)
endif()
