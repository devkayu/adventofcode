#include <stdlib.h>
#include <string.h>
#include <stdbool.h>
#include <stdio.h>
#include <fcntl.h>
#include <unistd.h>
#include <sys/stat.h>

char **load_file_in_mem(char const *filepath)
{
    char **lines = NULL;
    size_t count = 0;
    char buffer[1024];
    FILE *fp = fopen(filepath, "r");

    if (!fp)
        return NULL;
    while (fgets(buffer, sizeof(buffer), fp)) {
        lines = realloc(lines, sizeof(char*) * (count + 2));
        lines[count] = strdup(buffer);
        lines[count][strlen(lines[count]) - 1] = '\0';
        count++;
    }
    if (lines)
        lines[count] = NULL;
    fclose(fp);
    return lines;
}

void part1(char *filepath)
{
    char **file = load_file_in_mem(filepath);
    int result = 0;

    for (int i = 0; file[i] != NULL; i++) {
        printf("%s\n", file[i]);
    }

    printf("%d\n", result);
    free(file);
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
        // part2(argv[1]);
    }
    return 0;
}
