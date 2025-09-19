function part1(filepath::String)
    println("Hello world")
end

function part2(filepath::String)
    println("Hello world")
end

function main()
    if length(ARGS) < 1 || ARGS[1] == "-h" || ARGS[1] == "--help"
        println("USAGE: julia <file> <input-file>")
    else
        part1(ARGS[1])
        part2(ARGS[1])
    end
end

main()
