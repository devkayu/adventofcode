import sys

def part1(filepath):
    result = 0
    for line in open(filepath, 'r'):
        batteries = [int(i) for i in line.strip()]
        joltage = 0
        for i in range(0, len(batteries)):
            if batteries[i] > joltage // 10 and i < len(batteries) - 1:
                joltage = batteries[i] * 10
            elif batteries[i] > joltage % 10:
                joltage -= joltage % 10
                joltage += batteries[i]
        result += joltage
    print(result)

def part2(filepath):
    result = 0
    for line in open(filepath, 'r'):
        line = line.strip()
        joltage = []
        remove = len(line) - 12
        for battery in line:
            while joltage and remove > 0 and joltage[-1] < battery:
                joltage.pop()
                remove -= 1
            joltage.append(battery)
        joltage = joltage[:12]
        result += int("".join(joltage))
    print(result)

def main():
    if len(sys.argv) < 2 or sys.argv[1] in ("-h", "--help"):
        print("USAGE: python <file> <input-file>")
    else:
        part1(sys.argv[1])
        part2(sys.argv[1])

if __name__ == "__main__":
    main()
