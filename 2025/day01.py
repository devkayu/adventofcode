import sys

def part1(filepath):
    numbers = [i for i in range(100)]
    result = 0
    currDist = 50
    for line in open(filepath, 'r'):
        dir = {'L': -1, 'R': +1}[line[0]]
        dist = int(line[1:])
        currDist = numbers[(currDist + (dist * dir)) % len(numbers)]
        if currDist == 0:
            result += 1
    print(result)

def part2(filepath):
    result = 0
    currDist = 50
    distances = []
    for line in open(filepath, 'r'):
        dir = {'L': -1, 'R': +1}[line[0]]
        dist = int(line[1:])
        distances += [dir] * dist
    for dist in distances:
        currDist += dist
        if currDist % 100 == 0:
            result += 1
    print(result)

def main():
    if len(sys.argv) < 2 or sys.argv[1] in ("-h", "--help"):
        print("USAGE: python <file> <input-file>")
    else:
        part1(sys.argv[1])
        part2(sys.argv[1])

if __name__ == "__main__":
    main()
