# Builds dist\Serverus.exe with the web UI, icon and version info embedded.
$ErrorActionPreference = 'Stop'
$root = Split-Path -Parent $PSScriptRoot
$exe = Join-Path $root 'dist\Serverus.exe'

function Invoke-Step([string]$name, [scriptblock]$command) {
    Write-Host "==> $name"
    & $command
    if ($LASTEXITCODE -ne 0) { throw "$name failed (exit code $LASTEXITCODE)" }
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
        Invoke-Step 'go build' { go build -trimpath -ldflags='-s -w' -o $exe ./cmd/serverus }
    } finally { Pop-Location }
} finally {
    foreach ($name in $saved.Keys) { Set-Item "env:$name" $saved[$name] }
}

$file = Get-Item $exe
Write-Host ""
Write-Host ("Built {0} ({1:N1} MiB)" -f $file.FullName, ($file.Length / 1MB))
$file.VersionInfo | Format-List ProductName, FileDescription, CompanyName, LegalCopyright,
    OriginalFilename, InternalName, FileVersion, ProductVersion
