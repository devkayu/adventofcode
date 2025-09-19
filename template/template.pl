#!/usr/bin/perl
use strict;
use warnings;

sub part1 {
    my ($filepath) = @_;
    print "Hello world\n";
}

sub part2 {
    my ($filepath) = @_;
    print "Hello world\n";
}

if (@ARGV < 1 || $ARGV[0] eq '-h' || $ARGV[0] eq '--help') {
    print "USAGE: perl <file> <input-file>\n";
} else {
    part1($ARGV[0]);
    part2($ARGV[0]);
}
