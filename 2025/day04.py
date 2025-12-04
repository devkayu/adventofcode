import sys

def part1(filepath):
    result = 0
    with open(filepath, 'r') as file:
        diagram = file.read().splitlines()
        dirs = [[-1, -1], [-1, 0], [-1, 1], [0, -1], [0, 1], [1, -1], [1, 0], [1, 1]]
        for x in range(0, len(diagram)):
            for y in range(0, len(diagram[x])):
                if diagram[x][y] != '@':
                    continue
                adjacentRolls = 0
                for dir in dirs:
                    if x + dir[0] < 0 or x + dir[0] >= len(diagram):
                        continue
                    if y + dir[1] < 0 or y + dir[1] >= len(diagram[x]):
                        continue
                    if diagram[x + dir[0]][y + dir[1]] == '@':
                        adjacentRolls += 1
                if adjacentRolls < 4:
                    result += 1
    print(result)

def part2(filepath):
    result = 0
    with open(filepath, 'r') as file:
        diagram = file.read().splitlines()
        dirs = [[-1, -1], [-1, 0], [-1, 1], [0, -1], [0, 1], [1, -1], [1, 0], [1, 1]]
        rollsFound = True
        while rollsFound is True:
            rollsFound = False
            for x in range(0, len(diagram)):
                for y in range(0, len(diagram[x])):
                    if diagram[x][y] != '@':
                        continue
                    adjacentRolls = 0
                    for dir in dirs:
                        if x + dir[0] < 0 or x + dir[0] >= len(diagram):
                            continue
                        if y + dir[1] < 0 or y + dir[1] >= len(diagram[x]):
                            continue
                        if diagram[x + dir[0]][y + dir[1]] == '@':
                            adjacentRolls += 1
                    if adjacentRolls < 4:
                        result += 1
                        rollsFound = True
                        diagram[x] = diagram[x][:y] + "." + diagram[x][y + 1:]
    print(result)

def main():
    if len(sys.argv) < 2 or sys.argv[1] in ("-h", "--help"):
        print("USAGE: python <file> <input-file>")
    else:
        part1(sys.argv[1])
        part2(sys.argv[1])

if __name__ == "__main__":
    main()
