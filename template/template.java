public class template {
    public static void part1(String filepath) {
        System.out.println("Hello world");
    }

    public static void part2(String filepath) {
        System.out.println("Hello world");
    }

    public static void main(String[] args) {
        if (args.length < 1 || args[0].equals("-h") || args[0].equals("--help")) {
            System.out.println("USAGE: java <name> <input-file>");
        } else {
            part1(args[0]);
            part2(args[0]);
        }
    }
}
