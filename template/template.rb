#!/usr/bin/env ruby

def part1(filepath)
  puts "Hello world"
end

def part2(filepath)
  puts "Hello world"
end

if ARGV.length < 1 || ["-h", "--help"].include?(ARGV[0])
  puts "USAGE: ruby <file> <input-file>"
else
  part1(ARGV[0])
  part2(ARGV[0])
end
