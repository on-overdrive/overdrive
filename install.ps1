# overdrive installer for Windows.
#
#   irm https://raw.githubusercontent.com/on-overdrive/overdrive-app/main/install.ps1 | iex
#
# It downloads the installer of a release, checks it against the published
# SHA256SUMS and runs it silently: overdrive lands in
# %LOCALAPPDATA%\Programs\overdrive, with Start menu and desktop shortcuts, an
# entry in Installed apps and the WebView2 runtime when it is missing. The
# installation needs no administrator rights, which lets overdrive update
# itself later on.
#
# Downloaded first, the script also takes options:
#   .\install.ps1 -Version v1.2.3     Install a specific version.
#   .\install.ps1 -Uninstall          Remove overdrive.
#
# Environment variables, for the one-line install:
#   OVERDRIVE_VERSION   Version to install, such as v1.2.3 (default: latest).

[CmdletBinding()]
param(
  [string]$Version = $env:OVERDRIVE_VERSION,
  [switch]$Uninstall
)

$ErrorActionPreference = 'Stop'
$ProgressPreference = 'SilentlyContinue'

$Repository = 'on-overdrive/overdrive-app'
$ProductName = 'overdrive'
$ProcessName = 'overdrive'
$InstallerAsset = 'overdrive-windows-amd64-installer.exe'
$UninstallKeys = @(
  'HKCU:\Software\Microsoft\Windows\CurrentVersion\Uninstall\*',
  'HKLM:\Software\Microsoft\Windows\CurrentVersion\Uninstall\*'
)

function Say([string]$Message) { Write-Host $Message }
# Throws rather than exits: run through iex, exit would close the window.
function Fail([string]$Message) { throw "error: $Message" }

# Windows PowerShell 5.1 negotiates TLS 1.0 by default, which GitHub refuses.
[Net.ServicePointManager]::SecurityProtocol = [Net.ServicePointManager]::SecurityProtocol -bor
  [Net.SecurityProtocolType]::Tls12

function Get-Installation {
  Get-ItemProperty -Path $UninstallKeys -ErrorAction SilentlyContinue |
    Where-Object { $_.DisplayName -eq $ProductName } |
    Select-Object -First 1
}

# Installing over a running copy would fail on the locked executable, and
# closing it would cut the running agent sessions: the user decides when.
function Assert-NotRunning {
  if (Get-Process -Name $ProcessName -ErrorAction SilentlyContinue) {
    Fail "$ProductName is running. Close it once your agent sessions are done, then run this script again."
  }
}

function Get-Sha256([string]$Path) {
  (Get-FileHash -Algorithm SHA256 -Path $Path).Hash.ToLowerInvariant()
}

function Test-Checksum([string]$Path, [string]$Asset, [string]$ReleaseUrl, [string]$Directory) {
  $sums = Join-Path $Directory 'SHA256SUMS'
  try {
    Invoke-WebRequest -UseBasicParsing -Uri "$ReleaseUrl/SHA256SUMS" -OutFile $sums
  } catch {
    Write-Warning 'checksum file unavailable; skipping verification'
    return
  }
  $expected = Get-Content $sums |
    ForEach-Object { $fields = $_ -split '\s+', 2; if ($fields.Count -eq 2 -and $fields[1].TrimStart('*') -eq $Asset) { $fields[0] } } |
    Select-Object -First 1
  if (-not $expected) {
    Write-Warning "no checksum published for $Asset; skipping verification"
    return
  }
  $actual = Get-Sha256 $Path
  if ($expected.ToLowerInvariant() -ne $actual) {
    Fail "checksum mismatch for $Asset (expected $expected, got $actual)"
  }
  Say "Verified $Asset"
}

function Uninstall-Overdrive {
  $installation = Get-Installation
  if (-not $installation) {
    Say "$ProductName is not installed."
    return
  }
  Assert-NotRunning
  $uninstaller = ($installation.UninstallString -replace '"', '').Trim()
  if (-not (Test-Path $uninstaller)) {
    Fail "the uninstaller of $ProductName is missing: $uninstaller"
  }
  $process = Start-Process -FilePath $uninstaller -ArgumentList '/S' -Wait -PassThru
  if ($process.ExitCode -ne 0) {
    Fail "the uninstaller exited with code $($process.ExitCode)"
  }
  Say "Removed $ProductName."
}

function Install-Overdrive {
  if (-not [Environment]::Is64BitOperatingSystem) {
    Fail "$ProductName needs a 64-bit Windows."
  }
  Assert-NotRunning

  if ($Version) {
    if (-not $Version.StartsWith('v')) { $Version = "v$Version" }
    $releaseUrl = "https://github.com/$Repository/releases/download/$Version"
    $label = $Version
  } else {
    # Always the newest release, without going through the rate-limited API.
    $releaseUrl = "https://github.com/$Repository/releases/latest/download"
    $label = 'the latest version'
  }

  $directory = Join-Path ([IO.Path]::GetTempPath()) ("overdrive-" + [Guid]::NewGuid().ToString('N'))
  New-Item -ItemType Directory -Path $directory | Out-Null
  try {
    $installer = Join-Path $directory $InstallerAsset
    Say "Downloading $ProductName ($label)..."
    try {
      Invoke-WebRequest -UseBasicParsing -Uri "$releaseUrl/$InstallerAsset" -OutFile $installer
    } catch {
      Fail "could not download $InstallerAsset from $releaseUrl"
    }
    Test-Checksum $installer $InstallerAsset $releaseUrl $directory

    Say "Installing $ProductName..."
    $process = Start-Process -FilePath $installer -ArgumentList '/S' -Wait -PassThru
    if ($process.ExitCode -ne 0) {
      Fail "the installer exited with code $($process.ExitCode)"
    }
  } finally {
    Remove-Item -Recurse -Force $directory -ErrorAction SilentlyContinue
  }

  $installation = Get-Installation
  $where = if ($installation) { Split-Path ($installation.UninstallString -replace '"', '') } else { "$env:LOCALAPPDATA\Programs\$ProductName" }
  Say "Installed $ProductName to $where"
  if (-not (Get-Command git -ErrorAction SilentlyContinue)) {
    Write-Warning "git was not found; $ProductName runs each agent in a git worktree and needs git (winget install Git.Git)"
  }
  Say "Open it from the Start menu. It then updates itself, never in the middle of a running session."
}

if ($Uninstall) {
  Uninstall-Overdrive
} else {
  Install-Overdrive
}
