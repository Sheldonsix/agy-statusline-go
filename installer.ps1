$ErrorActionPreference = "Stop"

$AppName = "agy-statusline-go"
$Repo = "Sheldonsix/agy-statusline-go"
$InstallDir = if ($env:AGY_STATUSLINE_INSTALL_DIR) { $env:AGY_STATUSLINE_INSTALL_DIR } else { Join-Path $HOME ".local\bin" }
$Artifact = "$AppName-windows-amd64.zip"
$Url = "https://github.com/$Repo/releases/latest/download/$Artifact"

$TempDir = Join-Path ([System.IO.Path]::GetTempPath()) ("agy-statusline-" + [System.Guid]::NewGuid().ToString("N"))
New-Item -ItemType Directory -Force -Path $TempDir | Out-Null

try {
    $ZipPath = Join-Path $TempDir $Artifact
    Write-Host "Downloading $Url..."
    Invoke-WebRequest -Uri $Url -OutFile $ZipPath

    Expand-Archive -Path $ZipPath -DestinationPath $TempDir -Force
    New-Item -ItemType Directory -Force -Path $InstallDir | Out-Null
    Copy-Item -Path (Join-Path $TempDir "$AppName.exe") -Destination (Join-Path $InstallDir "$AppName.exe") -Force

    $ConfigDir = Join-Path $env:APPDATA "agy-statusline"
    $ConfigPath = Join-Path $ConfigDir "config.json"
    New-Item -ItemType Directory -Force -Path $ConfigDir | Out-Null
    if (-not (Test-Path $ConfigPath)) {
        Copy-Item -Path (Join-Path $TempDir "examples\config.json") -Destination $ConfigPath
        Write-Host "Created default config: $ConfigPath"
    } else {
        Write-Host "Config already exists: $ConfigPath"
    }

    $UserPath = [Environment]::GetEnvironmentVariable("Path", "User")
    $PathItems = if ($UserPath) { $UserPath.Split(";") } else { @() }
    if ($PathItems -notcontains $InstallDir) {
        $NewPath = if ($UserPath) { "$UserPath;$InstallDir" } else { $InstallDir }
        [Environment]::SetEnvironmentVariable("Path", $NewPath, "User")
        Write-Host "Added to user PATH: $InstallDir"
        Write-Host "Restart your terminal to use $AppName.exe from PATH."
    }

    Write-Host "Installed: $(Join-Path $InstallDir "$AppName.exe")"
    Write-Host "Antigravity statusline command:"
    Write-Host "  $(Join-Path $InstallDir "$AppName.exe")"
} finally {
    if (Test-Path $TempDir) {
        Remove-Item -Recurse -Force $TempDir
    }
}
