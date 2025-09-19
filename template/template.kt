fun part1(filepath: String) {
    println("Hello world")
}

fun part2(filepath: String) {
    println("Hello world")
}

fun main(args: Array<String>) {
    if (args.isEmpty() || args[0] == "-h" || args[0] == "--help") {
        println("USAGE: kotlinc <file> -include-runtime -d <name>.jar && java -jar <name>.jar <input-file>")
    } else {
        part1(args[0])
        part2(args[0])
    }
}
