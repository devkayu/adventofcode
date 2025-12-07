import sys

def part1(filepath):
    result = 0
    for line in open(filepath, 'r'):
        if "S" in line:
            splits = [0] * len(line)
            splits[line.index("S")] = 1
        if "^" in line:
            new_splits = [0] * len(line)
            for i in range(0, len(line)):
                if line[i] == '^':
                    new_splits[i-1] += splits[i]
                    new_splits[i+1] += splits[i]
                    if splits[i]:
                        result += 1
                else:
                    new_splits[i] += splits[i]
            splits = new_splits
    print(result)

def part2(filepath):
    splits = []
    for line in open(filepath, 'r'):
        if "S" in line:
            splits = [0] * len(line)
            splits[line.index("S")] = 1
        if "^" in line:
            new_splits = [0] * len(line)
            for i in range(0, len(line)):
                if line[i] == '^':
                    new_splits[i-1] += splits[i]
                    new_splits[i+1] += splits[i]
                else:
                    new_splits[i] += splits[i]
            splits = new_splits
    print(sum(splits))

def main():
    if len(sys.argv) < 2 or sys.argv[1] in ("-h", "--help"):
        print("USAGE: python <file> <input-file>")
    else:
        part1(sys.argv[1])
        part2(sys.argv[1])

if __name__ == "__main__":
    main()
