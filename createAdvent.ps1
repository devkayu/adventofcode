param(
    [string]$Year,
    [string]$Extension
)

if (-not $Year -or -not $Extension) {
    Write-Host "Usage: .\script.ps1 <year> <file_extension>"
    Write-Host "file_extension must not contain a dot."
    exit 1
}

if ($Extension -match '\.') {
    Write-Host "Erreur : l'extension ne doit pas contenir de point (ex: py, js, cs)."
    exit 1
}

New-Item -ItemType Directory -Path $Year -Force | Out-Null

for ($i = 1; $i -le 25; $i++) {
    $day = $i.ToString("00")
    Copy-Item "template\template.$Extension" "$Year\day$day.$Extension" -Force
}

Write-Host "Advent of Code structure for $Year created with $Extension files."
