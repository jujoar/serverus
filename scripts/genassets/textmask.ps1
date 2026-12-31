# Redraws social-text.png, the lettering of docs/social-preview.png, as white on
# black. Go's standard library cannot draw text; run this only to change the
# wording or font, then: go run ./scripts/genassets
$ErrorActionPreference = 'Stop'
Add-Type -AssemblyName System.Drawing

$wordmark = 'SERVERUS'
$tagline = 'Self-hosted Clone Hero library sync, downcharter & living-room hub'

$bitmap = New-Object System.Drawing.Bitmap 1280, 640
$graphics = [System.Drawing.Graphics]::FromImage($bitmap)
$graphics.SmoothingMode = 'AntiAlias'
$graphics.PixelOffsetMode = 'HighQuality'
$graphics.Clear([System.Drawing.Color]::Black)

# Draws text centred on x = 640, as outlines, with tracking pixels between letters.
function Write-Centered($text, $family, $style, $size, $baseline, $tracking) {
    $font = New-Object System.Drawing.FontFamily $family
    $format = [System.Drawing.StringFormat]::GenericTypographic.Clone()
    $format.FormatFlags = $format.FormatFlags -bor [System.Drawing.StringFormatFlags]::MeasureTrailingSpaces
    $measure = New-Object System.Drawing.Font $font, $size, $style, ([System.Drawing.GraphicsUnit]::Pixel)
    $ascent = $size * $font.GetCellAscent($style) / $font.GetEmHeight($style)
    $pieces = @(if ($tracking) { [string[]]$text.ToCharArray() } else { $text })
    $widths = $pieces | ForEach-Object { $graphics.MeasureString($_, $measure, 4000, $format).Width }
    $x = 640 - (($widths | Measure-Object -Sum).Sum + $tracking * ($pieces.Count - 1)) / 2
    $path = New-Object System.Drawing.Drawing2D.GraphicsPath
    for ($i = 0; $i -lt $pieces.Count; $i++) {
        $origin = New-Object System.Drawing.PointF $x, ($baseline - $ascent)
        $path.AddString($pieces[$i], $font, [int]$style, $size, $origin, $format)
        $x += @($widths)[$i] + $tracking
    }
    $graphics.FillPath([System.Drawing.Brushes]::White, $path)
}

Write-Centered $wordmark 'Segoe UI' ([System.Drawing.FontStyle]::Bold) 104 430 14
Write-Centered $tagline 'Segoe UI' ([System.Drawing.FontStyle]::Regular) 32 536 0

$out = Join-Path $PSScriptRoot 'social-text.png'
$bitmap.Save($out, [System.Drawing.Imaging.ImageFormat]::Png)
$graphics.Dispose()
$bitmap.Dispose()
Write-Host "wrote $out"
