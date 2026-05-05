#!/bin/bash

if [ "$#" -ne 2 ]; then
    echo "Usage: $0 <year> <days>"
    exit 1
fi

YEAR=$1
DAYS=$2
mkdir -p "$YEAR"

for i in $(seq -w 1 $DAYS); do
    DAY_FILE="$YEAR/day$i"
    cp "./template/template.go" "$DAY_FILE.go"
done

echo "Advent of Code structure for $YEAR created with go files"

README_FILE="README.md"
mapfile -t MATCHING_LINES < <(grep '^| \[' README.md)
for i in $(seq -w 1 $DAYS); do
    new_line="| [Day $i](./$YEAR/day$i.go) | ❌ |"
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

for line in "${MATCHING_LINES[@]}"; do
    year=$(echo "$line" | grep -oP '\./\K\d{4}')
    if [[ "$year" != "$current_year" ]]; then
        if [[ "$current_year" != "" ]]; then
            output+="</details>\n"
        fi
        current_year="$year"
        ext=$(echo "$line"  | grep -oP '\.\K[^./)]+(?=\))')
        output+="\n<details><summary><b>Advent of Code $current_year, using Golang</b></summary>\n\n"
        output+="| Day | Status |\n"
        output+="|-----|--------|\n"
    fi
    output+="$line\n"
done
output+="</details>"

: > README.md
printf "%b" "# Advent of Code Progress\n\n" >> README.md
printf "%b" "Welcome to my **Advent of Code** journey! 🎄 Below is my progress for the advent of code. Each day completed is marked with a ✅ (linked to its solution file), and days yet to be done are marked with ❌.\n" >> README.md
printf "%b" "$output" >> README.md
