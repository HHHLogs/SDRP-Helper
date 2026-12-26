Unicode true
!include MUI2.nsh
Name "San Diego Helper"
OutFile "dist/SanDiegoHelper-Setup.exe"
RequestExecutionLevel user
InstallDir "$LOCALAPPDATA\Programs\SanDiegoHelper"
Icon "icon.ico"
!define MUI_FINISHPAGE_RUN "$INSTDIR\SanDiegoHelper.exe"
!insertmacro MUI_PAGE_WELCOME
!insertmacro MUI_PAGE_DIRECTORY
!insertmacro MUI_PAGE_INSTFILES
!insertmacro MUI_PAGE_FINISH
!insertmacro MUI_UNPAGE_CONFIRM
!insertmacro MUI_UNPAGE_INSTFILES
!insertmacro MUI_LANGUAGE "Russian"
Section
 SetOutPath "$INSTDIR"
 File "dist/SanDiegoHelper.exe"
 File "THIRD_PARTY.txt"
 WriteUninstaller "$INSTDIR\Uninstall.exe"
 CreateShortcut "$SMPROGRAMS\San Diego Helper.lnk" "$INSTDIR\SanDiegoHelper.exe"
 WriteRegStr HKCU "Software\Microsoft\Windows\CurrentVersion\Uninstall\SanDiegoHelper" "DisplayName" "San Diego Helper"
 WriteRegStr HKCU "Software\Microsoft\Windows\CurrentVersion\Uninstall\SanDiegoHelper" "UninstallString" '"$INSTDIR\Uninstall.exe"'
SectionEnd
Section "Uninstall"
 Delete "$SMPROGRAMS\San Diego Helper.lnk"
 Delete "$INSTDIR\SanDiegoHelper.exe"
 Delete "$INSTDIR\THIRD_PARTY.txt"
 Delete "$INSTDIR\Uninstall.exe"
 RMDir "$INSTDIR"
 DeleteRegKey HKCU "Software\Microsoft\Windows\CurrentVersion\Uninstall\SanDiegoHelper"
 DeleteRegValue HKCU "Software\Microsoft\Windows\CurrentVersion\Run" "SanDiegoHelper"
SectionEnd
