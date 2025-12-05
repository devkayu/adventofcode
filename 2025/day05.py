import sys

def part1(filepath):
    result = 0
    availableIDs = False
    ingredients = []
    for line in open(filepath, 'r'):
        line = line.strip()
        if line == "":
            availableIDs = True
            continue
        if availableIDs:
            for ingredient in ingredients:
                if int(line) >= ingredient[0] and int(line) <= ingredient[1]:
                    result += 1
                    break
        else:
            ids = line.split("-")
            ingredients.append([int(ids[0]), int(ids[1])])
    print(result)

def part2(filepath):
    result = 0
    ids = []
    for line in open(filepath, 'r'):
        line = line.strip()
        if line == "":
            break
        else:
            parsed = line.split("-")
            ids.append([int(parsed[0]), int(parsed[1])])
    merge = True
    while merge:
        merge = False
        new_ids = []
        for i in ids:
            for j in ids:
                if i == j:
                    continue
                if j[0] <= i[0] and i[0] <= j[1]:
                    merge = True
                    i[0] = j[0]
                if j[0] <= i[1] and i[1] <= j[1]:
                    merge = True
                    i[1] = j[1]
            if i not in new_ids:
                new_ids.append(i)
        ids = new_ids
    for id in ids:
        result += id[1] - id[0] + 1
    print(result)

def main():
    if len(sys.argv) < 2 or sys.argv[1] in ("-h", "--help"):
        print("USAGE: python <file> <input-file>")
    else:
        part1(sys.argv[1])
        part2(sys.argv[1])

if __name__ == "__main__":
    main()
