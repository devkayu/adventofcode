#include <stdlib.h>
#include <string.h>
#include <stdbool.h>
#include <stdio.h>
#include <fcntl.h>
#include <unistd.h>
#include <sys/stat.h>

char *load_file_in_mem(char const *filepath)
{
    struct stat s;
    char *content = NULL;
    int fd = 0;

    stat(filepath, &s);
    content = malloc(sizeof(char) * (s.st_size + 1));
    fd = open(filepath, O_RDONLY);
    read(fd, content, s.st_size);
    close(fd);
    content[s.st_size] = '\0';
    return content;
}

static const char *digits[10] = {
    "one",
    "two",
    "three",
    "four",
    "five",
    "six",
    "seven",
    "eight",
    "nine",
    NULL
};

int check_for_digit(char const *str, int i)
{
    for (int index = 0; digits[index] != NULL; index++) {
        if (strncmp(str + i, digits[index], strlen(digits[index])) == 0)
            return index + 1;
    }
    return -1;
}

void part1(char *filepath)
{
    char *file = NULL;
    int result = 0;
    int tmp = 0;

    file = load_file_in_mem(filepath);
    for (int i = 0; file[i] != '\0'; i++) {
        if (file[i] >= '0' && file[i] <= '9' && tmp < 10)
            tmp = (file[i] - '0') * 10;
        if (file[i] >= '0' && file[i] <= '9' && tmp >= 10) {
            tmp -= (tmp % 10);
            tmp += file[i] - '0';
        }
        if (file[i] == '\n') {
            result += tmp;
            tmp = 0;
        }
    }
    printf("%d\n", result);
    free(file);
}

void part2(char *filepath)
{
    char *file = NULL;
    int result = 0;
    int tmp = 0;

    file = load_file_in_mem(filepath);
    for (int i = 0; file[i] != '\0'; i++) {
        if (tmp < 10) {
            if (file[i] >= '0' && file[i] <= '9') {
                tmp = (file[i] - '0') * 10;
                tmp += file[i] - '0';
            } else if (check_for_digit(file, i) != -1) {
                tmp = check_for_digit(file, i) * 10;
                tmp += check_for_digit(file, i);
            }
        } else {
            if (file[i] >= '0' && file[i] <= '9') {
                tmp -= (tmp % 10);
                tmp += file[i] - '0';
            } else if (check_for_digit(file, i) != -1) {
                tmp -= (tmp % 10);
                tmp += check_for_digit(file, i);
            }
        }
        if (file[i] == '\n' || file[i] == '\0') {
            result += tmp;
            tmp = 0;
        }
    }
    printf("%d\n", result);
    free(file);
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
