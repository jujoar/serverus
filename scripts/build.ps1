# Builds dist\Serverus.exe with the web UI, icon and version info embedded.
# -Installer also builds dist\Serverus-Setup-<version>.exe (needs Inno Setup 6).
# Both write dist\SHA256SUMS.txt for this version's exes.
param(
    [switch]$Installer,
    [string]$Version = '1.5.0'
)
$ErrorActionPreference = 'Stop'
$root = Split-Path -Parent $PSScriptRoot
$exe = Join-Path $root 'dist\Serverus.exe'

function Invoke-Step([string]$name, [scriptblock]$command) {
    Write-Host "==> $name"
    & $command
    if ($LASTEXITCODE -ne 0) { throw "$name failed (exit code $LASTEXITCODE)" }
}

function Find-Iscc {
    $command = Get-Command ISCC.exe -ErrorAction SilentlyContinue
    if ($command) { return $command.Source }
    ${env:ProgramFiles(x86)}, $env:ProgramFiles, (Join-Path $env:LOCALAPPDATA 'Programs') |
        ForEach-Object { Join-Path $_ 'Inno Setup 6\ISCC.exe' } |
        Where-Object { Test-Path $_ } |
        Select-Object -First 1
}

# Checked before the build, so a missing Inno Setup fails fast.
if ($Installer) {
    $iscc = Find-Iscc
    if (-not $iscc) {
        throw 'Inno Setup 6 not found. Install it from https://jrsoftware.org/isdl.php (or: winget install JRSoftware.InnoSetup), then run again.'
    }
}

$saved = @{ GOOS = $env:GOOS; GOARCH = $env:GOARCH; CGO_ENABLED = $env:CGO_ENABLED }
try {
    Push-Location (Join-Path $root 'web')
    try {
        if (-not (Test-Path 'node_modules')) { Invoke-Step 'npm ci' { npm ci } }
        Invoke-Step 'npm run build' { npm run build }
    } finally { Pop-Location }

    # The .syso with the icon and version info is amd64 only.
    $env:GOOS = 'windows'
    $env:GOARCH = 'amd64'
    $env:CGO_ENABLED = '0'
    Push-Location $root
    try {
        # windowsgui: Serverus never opens a terminal window.
        Invoke-Step 'go build' { go build -trimpath -ldflags='-s -w -H=windowsgui' -o $exe ./cmd/serverus }
    } finally { Pop-Location }
} finally {
    foreach ($name in $saved.Keys) { Set-Item "env:$name" $saved[$name] }
}

$file = Get-Item $exe
Write-Host ""
Write-Host ("Built {0} ({1:N1} MiB)" -f $file.FullName, ($file.Length / 1MB))
$file.VersionInfo | Format-List ProductName, FileDescription, CompanyName, LegalCopyright,
    OriginalFilename, InternalName, FileVersion, ProductVersion

if ($Installer) {
    Invoke-Step 'Inno Setup' { & $iscc /Qp "/DAppVersion=$Version" (Join-Path $PSScriptRoot 'installer.iss') }
    $setup = Get-Item (Join-Path $root "dist\Serverus-Setup-$Version.exe")
    Write-Host ("Built {0} ({1:N1} MiB)" -f $setup.FullName, ($setup.Length / 1MB))
}

# sha256sum format with LF endings and no BOM, so `sha256sum -c` reads it anywhere.
$dist = Join-Path $root 'dist'
# Installers of earlier versions left in dist are not part of this release.
$sums = Get-ChildItem $dist -Filter *.exe |
    Where-Object { $_.Name -in 'Serverus.exe', "Serverus-Setup-$Version.exe" } |
    Sort-Object Name | ForEach-Object {
    '{0}  {1}' -f (Get-FileHash $_.FullName -Algorithm SHA256).Hash.ToLowerInvariant(), $_.Name
}
[System.IO.File]::WriteAllText((Join-Path $dist 'SHA256SUMS.txt'), (($sums -join "`n") + "`n"),
    (New-Object System.Text.UTF8Encoding $false))
Write-Host ""
Write-Host "SHA-256 (dist\SHA256SUMS.txt):"
$sums | ForEach-Object { Write-Host $_ }
