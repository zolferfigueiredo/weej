@echo off
rem Merging a new AppVersion to main already releases it, so this is for after a release that failed: it starts
rem .github\workflows\release.yml on main, which builds the exe, zip and installer and publishes the GitHub release.
rem Needs gh, signed in.
setlocal
cd /d "%~dp0.."

set "VALUEPART="
for /f "tokens=1,* delims==" %%a in ('findstr /r /c:"^const AppVersion = " "internal\core\version.go"') do set "VALUEPART=%%b"
set VERSION=%VALUEPART:"=%
set VERSION=%VERSION: =%
if not "%VERSION%"=="" goto have_version
echo Couldn't read AppVersion from internal\core\version.go.
exit /b 1
:have_version

rem What changed, one list of lines per language: the app shows it before it updates, and the release shows the English.
if exist "release-notes\%VERSION%.json" goto have_notes
echo release-notes\%VERSION%.json is missing: what changed in %VERSION%, in every language.
exit /b 1
:have_notes

set "BRANCH="
for /f "delims=" %%b in ('git symbolic-ref --short HEAD 2^>nul') do set "BRANCH=%%b"
if "%BRANCH%"=="main" goto branch_ok
echo Switch to main first.
exit /b 1
:branch_ok

git diff --quiet
if errorlevel 1 goto dirty
git diff --cached --quiet
if errorlevel 1 goto dirty
goto clean
:dirty
echo Commit or stash your changes first.
exit /b 1
:clean

git fetch --quiet origin main
if errorlevel 1 exit /b 1

set "HEADREV="
set "ORIGINREV="
for /f "delims=" %%h in ('git rev-parse HEAD') do set "HEADREV=%%h"
for /f "delims=" %%o in ('git rev-parse origin/main') do set "ORIGINREV=%%o"
if "%HEADREV%"=="%ORIGINREV%" goto up_to_date
echo Push or pull main first.
exit /b 1
:up_to_date

set "TAG=v%VERSION%"
git rev-parse -q --verify "refs/tags/%TAG%" >nul 2>nul
if not errorlevel 1 goto tag_exists
git ls-remote --exit-code origin "refs/tags/%TAG%" >nul 2>nul
if not errorlevel 1 goto tag_exists
goto tag_ok
:tag_exists
echo %TAG% already exists. Raise AppVersion in internal\core\version.go first.
exit /b 1
:tag_ok

gh workflow run release.yml --repo zolferfigueiredo/weej --ref main
if errorlevel 1 exit /b 1

set "RELURL=https://github.com/zolferfigueiredo/weej/releases/download/%TAG%/WeeJ-%VERSION%-x64-setup.exe"

echo GitHub Actions builds and publishes %TAG%:
echo https://github.com/zolferfigueiredo/weej/actions
echo The installers, once they're published:
echo %RELURL%
echo https://github.com/zolferfigueiredo/weej/releases/download/%TAG%/WeeJ-%VERSION%-x86-setup.exe
