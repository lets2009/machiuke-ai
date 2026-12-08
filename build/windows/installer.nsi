; Machiuke AI installer (per-user, no administrator rights needed).
; Build: makensis /DVERSION=0.2.0 /DARCH=amd64 /DSRC=<dir with exes> /DOUT=<setup.exe> /DICON=<appicon.ico> installer.nsi
Unicode true
ManifestDPIAware true
RequestExecutionLevel user
SetCompressor /SOLID lzma

!include "MUI2.nsh"
!include "FileFunc.nsh"

!define APPNAME "Machiuke AI"
!define APPEXE "MachiukeAI.exe"
!define UNINSTKEY "Software\Microsoft\Windows\CurrentVersion\Uninstall\MachiukeAI"
; Wails autostart registers this value name under HKCU\...\Run
!define RUNVALUE "machiuke-ai"

Name "${APPNAME}"
OutFile "${OUT}"
InstallDir "$LOCALAPPDATA\Programs\${APPNAME}"
InstallDirRegKey HKCU "${UNINSTKEY}" "InstallLocation"
BrandingText "${APPNAME} ${VERSION}"

VIProductVersion "0.0.0.0"
VIAddVersionKey "ProductName" "${APPNAME}"
VIAddVersionKey "FileDescription" "${APPNAME} Setup"
VIAddVersionKey "ProductVersion" "${VERSION}"
VIAddVersionKey "FileVersion" "${VERSION}"
VIAddVersionKey "LegalCopyright" "Apache License 2.0"

!define MUI_ICON "${ICON}"
!define MUI_UNICON "${ICON}"
!define MUI_ABORTWARNING
!define MUI_FINISHPAGE_RUN "$INSTDIR\${APPEXE}"

!insertmacro MUI_PAGE_WELCOME
!insertmacro MUI_PAGE_DIRECTORY
!insertmacro MUI_PAGE_COMPONENTS
!insertmacro MUI_PAGE_INSTFILES
!insertmacro MUI_PAGE_FINISH
!insertmacro MUI_UNPAGE_CONFIRM
!insertmacro MUI_UNPAGE_INSTFILES

!insertmacro MUI_LANGUAGE "Japanese"
!insertmacro MUI_LANGUAGE "English"

LangString SecApp ${LANG_JAPANESE} "Machiuke AI（必須）"
LangString SecApp ${LANG_ENGLISH} "Machiuke AI (required)"
LangString SecDesktop ${LANG_JAPANESE} "デスクトップにショートカットを作る"
LangString SecDesktop ${LANG_ENGLISH} "Desktop shortcut"
LangString Running ${LANG_JAPANESE} "Machiuke AI が動いています。終了してから続けます（待ち受けも止まります）。"
LangString Running ${LANG_ENGLISH} "Machiuke AI is running. It will be closed (hosts stop too)."

; The language follows the Windows display language (Japanese or English).

!macro StopApp
  nsExec::Exec 'taskkill /IM "${APPEXE}" /T'
  Sleep 1500
  nsExec::Exec 'taskkill /IM "${APPEXE}" /T /F'
  Sleep 500
!macroend

Section "!$(SecApp)" SecMain
  SectionIn RO
  !insertmacro StopApp
  SetOutPath "$INSTDIR"
  File "${SRC}\${APPEXE}"
  File "${SRC}\machiuke.exe"
  File "/oname=appicon.ico" "${ICON}"
  WriteUninstaller "$INSTDIR\Uninstall.exe"

  CreateShortcut "$SMPROGRAMS\${APPNAME}.lnk" "$INSTDIR\${APPEXE}" "" "$INSTDIR\appicon.ico"

  WriteRegStr HKCU "${UNINSTKEY}" "DisplayName" "${APPNAME}"
  WriteRegStr HKCU "${UNINSTKEY}" "DisplayVersion" "${VERSION}"
  WriteRegStr HKCU "${UNINSTKEY}" "Publisher" "Machiuke AI"
  WriteRegStr HKCU "${UNINSTKEY}" "DisplayIcon" "$INSTDIR\appicon.ico"
  WriteRegStr HKCU "${UNINSTKEY}" "InstallLocation" "$INSTDIR"
  WriteRegStr HKCU "${UNINSTKEY}" "URLInfoAbout" "https://github.com/lets2009/machiuke-ai"
  WriteRegStr HKCU "${UNINSTKEY}" "UninstallString" '"$INSTDIR\Uninstall.exe"'
  WriteRegStr HKCU "${UNINSTKEY}" "QuietUninstallString" '"$INSTDIR\Uninstall.exe" /S'
  WriteRegDWORD HKCU "${UNINSTKEY}" "NoModify" 1
  WriteRegDWORD HKCU "${UNINSTKEY}" "NoRepair" 1
  ${GetSize} "$INSTDIR" "/S=0K" $0 $1 $2
  IntFmt $0 "0x%08X" $0
  WriteRegDWORD HKCU "${UNINSTKEY}" "EstimatedSize" "$0"
SectionEnd

Section "$(SecDesktop)" SecDesktopShortcut
  CreateShortcut "$DESKTOP\${APPNAME}.lnk" "$INSTDIR\${APPEXE}" "" "$INSTDIR\appicon.ico"
SectionEnd

Section "Uninstall"
  !insertmacro StopApp
  ; Stop starting at login (the app's own setting), keep the user's settings and logs.
  DeleteRegValue HKCU "Software\Microsoft\Windows\CurrentVersion\Run" "${RUNVALUE}"
  Delete "$SMPROGRAMS\${APPNAME}.lnk"
  Delete "$DESKTOP\${APPNAME}.lnk"
  Delete "$INSTDIR\${APPEXE}"
  Delete "$INSTDIR\machiuke.exe"
  Delete "$INSTDIR\appicon.ico"
  Delete "$INSTDIR\Uninstall.exe"
  RMDir "$INSTDIR"
  DeleteRegKey HKCU "${UNINSTKEY}"
SectionEnd
