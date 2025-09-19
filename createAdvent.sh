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