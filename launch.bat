@echo off
chcp 65001 >nul
title larp-NVIDIA Launcher

rem ============ optimized environment variables ============
set "LARP_PRELOAD_THREADS=4"
set "LARP_KEPT_MIPS_MB=384"
set "LARP_OWNERLESS_VIEWS=65536"
set "LARP_DSTORAGE_CACHE_GB=32"
set "LARP_FG_BACKEND=streamline"
set "LARP_NO_TEARING=1"
set "LARP_RESOLUTION=1920x1080"
set "LARP_UPSCALER=dlss"
set "LARP_UPSCALER_SCALE=quality"
set "LARP_FRAME_GENERATION=3x"
set "LARP_FRAME_GENERATOR=dlss"
set "LARP_TEXTURE_DETAIL=1 level down"
set "LARP_SHARPENING=0.4"

rem ============ mouse & keyboard (PC-friendly bindings) ============
set "LARP_CONTROLS=mnk"
set "LARP_CONTROLS_INI=%~dp0controls.ini"

echo.
echo ============================================================
echo        larp-NVIDIA  one-click launcher
echo ============================================================
echo.
echo  [1/2] Checking required files...
echo.

set "MISSING=0"

rem ---- core program ----
if not exist "%~dp0larp.exe" (
    echo        [MISSING] larp.exe
    set "MISSING=1"
)
if not exist "%~dp0game_scarlett_master.exe" (
    echo        [MISSING] game_scarlett_master.exe  ^(game files^)
    set "MISSING=1"
)
if not exist "%~dp0controls.ini" (
    echo        [MISSING] controls.ini  ^(key bindings^)
    set "MISSING=1"
)

rem ---- DLSS / Streamline components ----
if not exist "%~dp0dlss\nvngx_dlss.dll"    (echo        [MISSING] dlss\nvngx_dlss.dll & set "MISSING=1")
if not exist "%~dp0dlss\nvngx_dlssg.dll"   (echo        [MISSING] dlss\nvngx_dlssg.dll & set "MISSING=1")
if not exist "%~dp0dlss\sl.interposer.dll" (echo        [MISSING] dlss\sl.interposer.dll & set "MISSING=1")
if not exist "%~dp0dlss\sl.common.dll"     (echo        [MISSING] dlss\sl.common.dll & set "MISSING=1")
if not exist "%~dp0dlss\sl.dlss_g.dll"     (echo        [MISSING] dlss\sl.dlss_g.dll & set "MISSING=1")
if not exist "%~dp0dlss\sl.reflex.dll"     (echo        [MISSING] dlss\sl.reflex.dll & set "MISSING=1")
if not exist "%~dp0dlss\sl.pcl.dll"        (echo        [MISSING] dlss\sl.pcl.dll & set "MISSING=1")

rem ---- shader replacements ----
set "HAS_DXIL="
for %%f in ("%~dp0shader-replace\*.dxil") do set "HAS_DXIL=1"
if not defined HAS_DXIL (
    echo        [MISSING] shader-replace\*.dxil files
    set "MISSING=1"
)

echo.

if "%MISSING%"=="1" (
    echo ============================================================
    echo    Missing files detected. Cannot launch.
    echo    Download the full package from GitHub Releases:
    echo    https://github.com/zhu120212-dot/larp-NVIDIA/releases
    echo ============================================================
    echo.
    pause
    exit /b 1
)

echo  [2/2] All checks passed. Launching game...
echo.

"%~dp0larp.exe" run --console series-s --stream-budget 2000 --card-budget 7168 --execute "%~dp0game_scarlett_master.exe"

echo.
echo  Exit code: %ERRORLEVEL%
pause
