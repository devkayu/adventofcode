#include <string.h>
#include <stdio.h>

void part1(char *filepath)
{
    printf("Hello world\n");
}

void part2(char *filepath)
{
    printf("Hello world\n");
}

int main(int argc, char **argv)
{
    if (argc < 2 || !strcmp(argv[1], "-h") || !strcmp(argv[1], "--help")) {
        printf("USAGE: gcc -o <name> <file> && ./<name> <input-file>\n");
    } else {
        part1(argv[1]);
        part2(argv[1]);
    }
    return 0;
}
