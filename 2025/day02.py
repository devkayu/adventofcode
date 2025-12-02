import sys

def part1(filepath):
    result = 0
    with open(filepath, 'r') as input:
        for ids in input.read().strip().split(","):
            parts = ids.split("-")
            for i in range(int(parts[0]), int(parts[1]) + 1):
                curr = str(i)
                if (len(curr) % 2 == 0) and curr[:len(curr) // 2] == curr[len(curr) // 2:]:
                    result += i
    print(result)

def part2(filepath):
    result = 0
    with open(filepath, 'r') as input:
        for ids in input.read().strip().split(","):
            parts = ids.split("-")
            for i in range(int(parts[0]), int(parts[1]) + 1):
                curr = str(i)
                if (curr in (curr + curr)[1:-1]) is True:
                    result += i
    print(result)

def main():
    if len(sys.argv) < 2 or sys.argv[1] in ("-h", "--help"):
        print("USAGE: python <file> <input-file>")
    else:
        part1(sys.argv[1])
        part2(sys.argv[1])

if __name__ == "__main__":
    main()
