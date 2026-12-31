# Writes a version's GitHub release notes: its section of CHANGELOG.md, or else
# the commit subjects since the previous release, followed by the download list
# and the comparison link. release.yml runs it, and so can you:
#   .\scripts\release-notes.ps1 -Version 1.3.0 -OutFile notes.md
# The app shows the notes as plain text, so they hold no tables or code blocks.
param(
    [Parameter(Mandatory)][string]$Version,
    [Parameter(Mandatory)][string]$OutFile,
    # The commit the release is built from.
    [string]$Ref = 'HEAD'
)
$ErrorActionPreference = 'Stop'
$root = Split-Path -Parent $PSScriptRoot

function Invoke-Git {
    $output = & git -C $root @args
    if ($LASTEXITCODE -ne 0) { throw "git $args failed (exit code $LASTEXITCODE)" }
    $output
}

# git writes UTF-8, which Windows PowerShell would otherwise misread.
$encoding = [Console]::OutputEncoding
[Console]::OutputEncoding = [System.Text.Encoding]::UTF8
try {
    # The highest earlier release in this history. Needs the tags (fetch-depth: 0).
    $previous = Invoke-Git 'tag' '--merged' $Ref |
        Where-Object { $_ -match '^v\d+\.\d+\.\d+$' -and [version]$_.Substring(1) -lt [version]$Version } |
        Sort-Object { [version]$_.Substring(1) } |
        Select-Object -Last 1

    # From "## [<version>]" to the next "## " heading.
    $inside = $false
    $section = foreach ($line in Get-Content (Join-Path $root 'CHANGELOG.md') -Encoding UTF8) {
        if ($line -match '^## ') { $inside = $line -match "^## \[$([regex]::Escape($Version))\]"; continue }
        # The comparison link is added below, once.
        if ($inside -and $line -notmatch '^\**Full Changelog') { $line }
    }
    $body = ($section -join "`n").Trim()

    if (-not $body) {
        Write-Host "CHANGELOG.md has no section for $Version; listing the commits instead."
        $groups = [ordered]@{ 'Features' = @(); 'Fixes' = @(); 'Other changes' = @() }
        $range = if ($previous) { "$previous..$Ref" } else { $Ref }
        foreach ($subject in Invoke-Git 'log' '--no-merges' '--format=%s' $range) {
            if ($subject -match '^Merge ') { continue }
            $group = 'Other changes'
            if ($subject -match '^(feat|fix)(\([^)]*\))?!?:\s*(.+)$') {
                $group = if ($Matches[1] -eq 'feat') { 'Features' } else { 'Fixes' }
                $subject = $Matches[3].Substring(0, 1).ToUpper() + $Matches[3].Substring(1)
            }
            $groups[$group] += "- $subject"
        }
        $body = ($groups.Keys | Where-Object { $groups[$_] } |
            ForEach-Object { "### $_`n" + ($groups[$_] -join "`n") }) -join "`n`n"
        if (-not $body) { $body = '- No changes recorded.' }
    }
} finally {
    [Console]::OutputEncoding = $encoding
}

$downloads = @'
### Downloads & Verification
- `Serverus-Setup-<version>.exe`: Windows installer (recommended).
- `Serverus.exe`: portable, no installation needed.
- `SHA256SUMS.txt`: SHA-256 checksums of both.

To verify a download, run `(Get-FileHash .\Serverus-Setup-<version>.exe -Algorithm SHA256).Hash.ToLower()` and compare the result with its line in `SHA256SUMS.txt`. The files are not code-signed, so Windows shows "Unknown publisher".
'@ -replace '<version>', $Version

$notes = @($body, $downloads)
if ($previous) { $notes += "**Full Changelog**: https://github.com/jujoar/serverus/compare/$previous...v$Version" }
# UTF-8 without BOM and with LF endings.
$path = $ExecutionContext.SessionState.Path.GetUnresolvedProviderPathFromPSPath($OutFile)
[System.IO.File]::WriteAllText($path, (($notes -join "`n`n") -replace "`r", '') + "`n",
    (New-Object System.Text.UTF8Encoding $false))
