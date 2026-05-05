param(
    [string]$Year,
    [string]$Days
)

if (-not $Year -or -not $Days) {
    Write-Host "Usage: .\script.ps1 <year> <days>"
    exit 1
}

New-Item -ItemType Directory -Path $Year -Force | Out-Null

for ($i = 1; $i -le $Days; $i++) {
    $day = $i.ToString("00")
    Copy-Item "template\template.go" "$Year\day$day.go" -Force
}

Write-Host "Advent of Code structure for $Year created with go files."

$README_FILE = "README.md"
$MATCHING_LINES = Select-String -Path $README_FILE -Pattern '^\| \[' | ForEach-Object { $_.Line }

for ($i = 1; $i -le $Days; $i++) {
    $padded = "{0:D2}" -f $i
    $new_line = "| [Day $padded](./$YEAR/day$padded.go) | ❌ |"
    $MATCHING_LINES += $new_line
}

$sorted_lines = $MATCHING_LINES |
    ForEach-Object {
        $year = [regex]::Match($_, '\./(\d{4})').Groups[1].Value
        $day  = [regex]::Match($_, 'day(\d{2})').Groups[1].Value
        [PSCustomObject]@{
            Year = [int]$year
            Day  = [int]$day
            Line = $_
        }
    } |
    Sort-Object -Property @{Expression="Year";Descending=$true}, @{Expression="Day";Descending=$false} |
    ForEach-Object { $_.Line }

$MATCHING_LINES = @($sorted_lines)
$current_year = ""
$output = ""

foreach ($line in $MATCHING_LINES) {
    $year = [regex]::Match($line, '\./(\d{4})').Groups[1].Value
    if ($year -ne $current_year) {
        if ($current_year -ne "") {
            $output += "</details>`n"
        }
        $current_year = $year
        $ext = [regex]::Match($line, '\.([^./)]+)\)').Groups[1].Value
        $output += "`n<details><summary><b>Advent of Code $current_year, using Golang</b></summary>`n`n"
        $output += "| Day | Status |`n"
        $output += "|-----|--------|`n"
    }
    $output += "$line`n"
}
$output += "</details>"

"# Advent of Code Progress`n" | Out-File $README_FILE -Encoding utf8
'Welcome to my **Advent of Code** journey! 🎄 Below is my progress for the advent of code. Each day completed is marked with a ✅ (linked to its solution file), and days yet to be done are marked with ❌.' | Out-File $README_FILE -Append -Encoding utf8
$output | Out-File $README_FILE -Append -Encoding utf8
