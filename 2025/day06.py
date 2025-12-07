import sys

def part1(filepath):
    result = 0
    lines = []
    for line in open(filepath, 'r'):
        lines.append(line.strip().split(" "))
    for i in range(0, len(lines)):
        lines[i] = list(filter(None, lines[i]))
    for i in range(0, len(lines[0])):
        total = 1 if lines[-1][i] == "*" else 0
        for j in range(0, len(lines) - 1):
            total = total * int(lines[j][i]) if lines[-1][i] == "*" else total + int(lines[j][i])
        result += total
    print(result)

def part2(filepath):
    result = 0
    lines = []
    for line in open(filepath, 'r'):
        lines.append(line.replace("\n", ""))
    spreadsheet = []
    line = []
    operator = ''
    for i in range(0, len(lines[0])):
        number = ""
        for j in range(0, len(lines) - 1):
            if lines[j][i] != ' ':
                number += lines[j][i]
            if lines[-1][i] != ' ':
                operator = lines[-1][i]
        if i == len(lines[0]) - 1:
            line.append(number)
        if number.strip() == "" or i == len(lines[0]) - 1:
            line.append(operator)
            spreadsheet.append(line)
            line = []
        else:
            line.append(number)
    for column in spreadsheet:
        total = 1 if column[-1] == "*" else 0
        for i in range(0, len(column) - 1):
            total = total * int(column[i]) if column[-1] == "*" else total + int(column[i])
        result += total
    print(result)

def main():
    if len(sys.argv) < 2 or sys.argv[1] in ("-h", "--help"):
        print("USAGE: python <file> <input-file>")
    else:
        part1(sys.argv[1])
        part2(sys.argv[1])

if __name__ == "__main__":
    main()
