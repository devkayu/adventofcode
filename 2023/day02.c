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

static int count_words(char const *str, int len)
{
    int result = 0;

    for (int i = 0; i < len; i++) {
        if (str[i] == '\0')
            continue;
        result++;
        while (str[i] != '\0')
            i++;
    }
    return result;
}

static char *copy_str(const char *str, int len)
{
    char *result = malloc(sizeof(char) * (len + 1));

    strcpy(result, str);
    return result;
}

static void replace_chars(char *str, char const *separators, bool inverted)
{
    for (int i = 0; str[i] != '\0'; i++) {
        if (inverted)
            str[i] = !strchr(separators, str[i]) ? '\0' : str[i];
        else
            str[i] = strchr(separators, str[i]) ? '\0' : str[i];
    }
}

char **slice(char const *str, char const *separators, bool inverted)
{
    int index = 0;
    int nb_words = 0;
    int len = strlen(str);
    char *copy = strdup(str);
    char **result = NULL;

    replace_chars(copy, separators, inverted);
    nb_words = count_words(copy, len);
    result = malloc(sizeof(char *) * (nb_words + 1));
    for (int i = 0; i < len; i++) {
        if (copy[i] == '\0')
            continue;
        result[index] = copy_str(&copy[i], strlen(&copy[i]));
        index++;
        i += strlen(&copy[i]);
    }
    result[index] = NULL;
    free(copy);
    return result;
}

void free_2d_array(char **array)
{
    for (int i = 0; array[i] != NULL; i++)
        free(array[i]);
    free(array);
}

void part1(char *filepath)
{
    char *file = load_file_in_mem(filepath);
    char **games = slice(file, "\n", false);
    char **line = NULL;
    char **tmp = NULL;
    int result = 0;
    int gameID = 0;
    int red = 0, blue = 0, green = 0;

    for (int i = 0; games[i] != NULL; i++) {
        line = slice(games[i], ";:", false);
        tmp = slice(line[0], " :", false);
        gameID = atoi(tmp[1]);
        free_2d_array(tmp);
        for (int j = 1; line[j] != NULL; j++) {
            tmp = slice(line[j], ", ", false);
            for (int k = 0; tmp[k] != NULL; k += 2) {
                if (strcmp("blue", tmp[k + 1]) == 0 && atoi(tmp[k]) > blue)
                    blue =  atoi(tmp[k]);
                if (strcmp("red", tmp[k + 1]) == 0 && atoi(tmp[k]) > red)
                    red =  atoi(tmp[k]);
                if (strcmp("green", tmp[k + 1]) == 0 && atoi(tmp[k]) > green)
                    green =  atoi(tmp[k]);
            }
            free_2d_array(tmp);
        }
        free_2d_array(line);
        if (red <= 12 && green <= 13 && blue <= 14)
            result += gameID;
        blue = 0;
        green = 0;
        red = 0;
    }
    printf("%d\n", result);
    free_2d_array(games);
    free(file);
}

void part2(char *filepath)
{
    char *file = load_file_in_mem(filepath);
    char **games = slice(file, "\n", false);
    char **line = NULL;
    char **tmp = NULL;
    int result = 0;
    int gameID = 0;
    int red = 0, blue = 0, green = 0;

    for (int i = 0; games[i] != NULL; i++) {
        line = slice(games[i], ";:", false);
        tmp = slice(line[0], " :", false);
        gameID = atoi(tmp[1]);
        free_2d_array(tmp);
        for (int j = 1; line[j] != NULL; j++) {
            tmp = slice(line[j], ", ", false);
            for (int k = 0; tmp[k] != NULL; k += 2) {
                if (strcmp("blue", tmp[k + 1]) == 0 && atoi(tmp[k]) > blue)
                    blue =  atoi(tmp[k]);
                if (strcmp("red", tmp[k + 1]) == 0 && atoi(tmp[k]) > red)
                    red =  atoi(tmp[k]);
                if (strcmp("green", tmp[k + 1]) == 0 && atoi(tmp[k]) > green)
                    green =  atoi(tmp[k]);
            }
            free_2d_array(tmp);
        }
        free_2d_array(line);
        result += red * green * blue;
        blue = 0;
        green = 0;
        red = 0;
    }
    printf("%d\n", result);
    free_2d_array(games);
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
