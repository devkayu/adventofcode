function part1(filepath)
    print("Hello world")
end

function part2(filepath)
    print("Hello world")
end

if #arg < 1 or arg[1] == "-h" or arg[1] == "--help" then
    print("USAGE: lua <file> <input-file>")
else
    part1(arg[1])
    part2(arg[1])
end
