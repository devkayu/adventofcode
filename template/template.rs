use std::env;

#[allow(unused_variables)]
fn part1(filepath: &str) {
    println!("Hello world");
}

#[allow(unused_variables)]
fn part2(filepath: &str) {
    println!("Hello world");
}

fn main() {
    let args: Vec<String> = env::args().collect();

    if args.len() < 2 || args[1] == "-h" || args[1] == "--help" {
        println!("USAGE: rustc <file> && ./<name> <input-file>");
    } else {
        part1(&args[1]);
        part2(&args[1]);
    }
}
