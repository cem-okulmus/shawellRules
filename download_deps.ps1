# download_deps.ps1
# Downloads DLV and Oxigraph binaries into bin/ for Windows.
# Safe to re-run: existing binaries are left in place unless -Force is passed.

param(
    [switch]$Force
)

$ErrorActionPreference = "Stop"

$ScriptDir = Split-Path -Parent $MyInvocation.MyCommand.Path
$BinDir    = Join-Path $ScriptDir "bin"

if (-not (Test-Path $BinDir)) {
    New-Item -ItemType Directory -Path $BinDir | Out-Null
}

# ------------------------------------------------------------------
# Architecture detection
# ------------------------------------------------------------------
$Arch = switch ($env:PROCESSOR_ARCHITECTURE) {
    "AMD64"  { "x86_64" }
    "ARM64"  { "arm64"  }
    default  { throw "Unsupported architecture: $($env:PROCESSOR_ARCHITECTURE)" }
}

Write-Host "Platform: windows/$Arch"

# ------------------------------------------------------------------
# DLV  (pinned to latest known release 2.1.2)
# ------------------------------------------------------------------
$DlvVersion = "2.1.2"
$DlvBase    = "https://www.mat.unical.it/DLV2/releases/$DlvVersion"
$DlvDest    = Join-Path $BinDir "dlv.exe"

if ($Arch -eq "x86_64") {
    $DlvUrl = "$DlvBase/dlv-$DlvVersion-win64.exe"

    if ((Test-Path $DlvDest) -and -not $Force) {
        Write-Host "DLV:      already present at $DlvDest (use -Force to re-download)"
    } else {
        Write-Host "DLV:      downloading $DlvVersion..."
        # mat.unical.it uses an expired TLS certificate and requires TLS 1.2.
        # Windows PowerShell 5 defaults to TLS 1.0/1.1, so both must be overridden.
        $origCallback = [Net.ServicePointManager]::ServerCertificateValidationCallback
        $origProtocol = [Net.ServicePointManager]::SecurityProtocol
        [Net.ServicePointManager]::ServerCertificateValidationCallback = { $true }
        [Net.ServicePointManager]::SecurityProtocol = [Net.SecurityProtocolType]::Tls12
        try {
            Invoke-WebRequest -Uri $DlvUrl -OutFile $DlvDest -UseBasicParsing
        } finally {
            [Net.ServicePointManager]::ServerCertificateValidationCallback = $origCallback
            [Net.ServicePointManager]::SecurityProtocol = $origProtocol
        }
        Write-Host "          -> $DlvDest"
    }
} else {
    Write-Warning "DLV has no Windows ARM64 binary - skipping DLV download."
}

# ------------------------------------------------------------------
# Oxigraph  (latest release via GitHub API)
# ------------------------------------------------------------------
Write-Host "Oxigraph: querying GitHub for latest release..."
$OxigraphRelease = Invoke-RestMethod -Uri "https://api.github.com/repos/oxigraph/oxigraph/releases/latest"
$OxigraphTag     = $OxigraphRelease.tag_name

if (-not $OxigraphTag) {
    throw "Could not determine latest Oxigraph version from GitHub."
}

$OxigraphDest  = Join-Path $BinDir "oxigraph.exe"
$OxigraphAsset = switch ($Arch) {
    "x86_64" { "oxigraph_${OxigraphTag}_x86_64_windows_msvc.exe" }
    "arm64"  { "oxigraph_${OxigraphTag}_aarch64_windows_msvc.exe" }
}
$OxigraphUrl = "https://github.com/oxigraph/oxigraph/releases/download/$OxigraphTag/$OxigraphAsset"

if ((Test-Path $OxigraphDest) -and -not $Force) {
    Write-Host "Oxigraph: already present at $OxigraphDest (use -Force to re-download)"
} else {
    Write-Host "Oxigraph: downloading $OxigraphTag..."
    Invoke-WebRequest -Uri $OxigraphUrl -OutFile $OxigraphDest -UseBasicParsing
    Write-Host "          -> $OxigraphDest"
}

Write-Host ""
Write-Host "Done. Dependencies ready in $BinDir"
