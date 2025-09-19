#include <iostream>
#include <string>

void part1(const std::string& filepath) {
    std::cout << "Hello world" << std::endl;
}

void part2(const std::string& filepath) {
    std::cout << "Hello world" << std::endl;
}

int main(int argc, char** argv) {
    if (argc < 2 || argv[1] == "-h" || argv[1] == "--help") {
        std::cout << "USAGE: g++ -o <name> <file> && ./<name> <input-file>" << std::endl;
    } else {
        part1(argv[1]);
        part2(argv[1]);
    }
    return 0;
}
