param(
    [string]$Year,
    [string]$Extension,
    [string]$Days
)

if (-not $Year -or -not $Extension -or -not $Days) {
    Write-Host "Usage: .\script.ps1 <year> <file_extension> <days>"
    Write-Host "file_extension must not contain a dot."
    Write-Host "For example, python files must have a 'py' extension"
    exit 1
}

if ($Extension -match '\.') {
    Write-Host "Erreur : l'extension ne doit pas contenir de point (ex: py, js, cs)."
    exit 1
}

New-Item -ItemType Directory -Path $Year -Force | Out-Null

for ($i = 1; $i -le $Days; $i++) {
    $day = $i.ToString("00")
    Copy-Item "template\template.$Extension" "$Year\day$day.$Extension" -Force
}

Write-Host "Advent of Code structure for $Year created with $Extension files."

$README_FILE = "README.md"
$MATCHING_LINES = Select-String -Path $README_FILE -Pattern '^\| \[' | ForEach-Object { $_.Line }

for ($i = 1; $i -le $Days; $i++) {
    $padded = "{0:D2}" -f $i
    $new_line = "| [Day $padded](./$YEAR/day$padded.$EXTENSION) | ❌ |"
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

$LANGUAGES = @{
    "c"   = "C"
    "cpp" = "C++"
    "go"  = "Golang"
    "java"= "Java"
    "jl"  = "Julia"
    "kt"  = "Kotlin"
    "lua" = "Lua"
    "pl"  = "Perl"
    "py"  = "Python"
    "rb"  = "Ruby"
    "rs"  = "Rust"
}

foreach ($line in $MATCHING_LINES) {
    $year = [regex]::Match($line, '\./(\d{4})').Groups[1].Value
    if ($year -ne $current_year) {
        if ($current_year -ne "") {
            $output += "</details>`n"
        }
        $current_year = $year
        $ext = [regex]::Match($line, '\.([^./)]+)\)').Groups[1].Value
        $lang = $LANGUAGES[$ext]
        $output += "`n<details><summary><b>Advent of Code $current_year, using $lang</b></summary>`n`n"
        $output += "| Day | Status |`n"
        $output += "|-----|--------|`n"
    }
    $output += "$line`n"
}
$output += "</details>"

"# Advent of Code Progress`n" | Out-File $README_FILE -Encoding utf8
'Welcome to my **Advent of Code** journey! 🎄 Below is my progress for the advent of code. Each day completed is marked with a ✅ (linked to its solution file), and days yet to be done are marked with ❌.' | Out-File $README_FILE -Append -Encoding utf8
$output | Out-File $README_FILE -Append -Encoding utf8
