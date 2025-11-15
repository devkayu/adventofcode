#!/bin/bash

if [ "$#" -ne 2 ]; then
    echo "Usage: $0 <year> <file_extension>"
    echo "file_extension must not contain a dot."
    echo "For example, python files must have a 'py' extension"
    exit 1
fi

YEAR=$1
EXTENSION=$2
mkdir -p "$YEAR"

for i in $(seq -w 1 25); do
    DAY_FILE="$YEAR/day$i"
    cp "./template/template.$EXTENSION" "$DAY_FILE.$EXTENSION"
done

echo "Advent of Code structure for $YEAR created with $EXTENSION files"

README_FILE="README.md"
mapfile -t MATCHING_LINES < <(grep '^| \[' README.md)
for i in $(seq -w 1 25); do
    new_line="| [Day $i](./$YEAR/day$i.$EXTENSION) | ❌       | Pending...              |"
    MATCHING_LINES+=("$new_line")
done

sorted_lines=$(
    for line in "${MATCHING_LINES[@]}"; do
        year=$(echo "$line" | grep -oP '\./\K\d{4}')
        day=$(echo "$line"  | grep -oP 'day\K\d{2}')
        printf "%s %s %s\n" "$year" "$day" "$line"
    done | sort -k1,1nr -k2,2n | awk '{ $1=""; $2=""; sub(/^  */, ""); print }'
)
mapfile -t MATCHING_LINES <<< "$sorted_lines"

current_year=""
output=""
declare -A LANGUAGES=(
    ["c"]="C"
    ["cpp"]="C++"
    ["go"]="Golang"
    ["java"]="Java"
    ["jl"]="Julia"
    ["kt"]="Kotlin"
    ["lua"]="Lua"
    ["pl"]="Perl"
    ["py"]="Python"
    ["rb"]="Ruby"
    ["rs"]="Rust"
)

for line in "${MATCHING_LINES[@]}"; do
    year=$(echo "$line" | grep -oP '\./\K\d{4}')
    if [[ "$year" != "$current_year" ]]; then
        if [[ "$current_year" != "" ]]; then
            output+="</details>"
        fi
        current_year="$year"
        ext=$(echo "$line"  | grep -oP '\.\K[^./)]+(?=\))')
        output+="\n\n<details><summary><b>Advent of Code $current_year, using ${LANGUAGES[$ext]}</b></summary>\n\n"
        output+="| Day | Status | Notes |\n"
        output+="|-----|--------|--------|\n"
    fi
    output+="$line\n"
done

: > README.md
printf "%b" "# Advent of Code Progress\n\n" >> README.md
printf "%b" "Welcome to my **Advent of Code** journey! 🎄 Below is my progress for the advent of code. Each day completed is marked with a ✅ (linked to its solution file), and days yet to be done are marked with ❌.\n" >> README.md
printf "%b" "$output" >> README.md
