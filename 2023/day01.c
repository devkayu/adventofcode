#include <string.h>
#include <stdio.h>

/*
** EPITECH PROJECT, 2024
** libs
** File description:
** slice
*/

#include <stdlib.h>
#include <string.h>
#include <stdbool.h>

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