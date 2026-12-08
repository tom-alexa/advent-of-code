from time import perf_counter
from math import ceil

SEED_CHANGE = 100000000000000


def main() -> None:
    start = perf_counter()

    password_config = parse()

    solution1 = part1(password_config)
    solution2 = part2(password_config)

    print(f"Part 1: {solution1}")
    print(f"Part 2: {solution2}")

    t = perf_counter() - start

    print(f"\nTime: {t*1000:.3f} ms")


def parse() -> tuple[str, int, int]:
    with open("input.txt") as f:
        lines = f.read().split("\n")
        parts1 = lines[0].split(": ")
        seed = parts1[1]
        parts2 = lines[1].split(": ")
        start = int(parts2[1])
        parts3 = lines[2].split(": ")
        length = int(parts3[1])
    return seed, start, length


def part1(p: tuple[str, int, int]) -> str:
    return solve(p)


def part2(p: tuple[str, int, int]) -> str:
    p = (p[0], p[1] + SEED_CHANGE, p[2])
    return solve(p)


def solve(p: tuple[str, int, int]) -> str:
    password = ""
    for index in range(p[1], p[1] + p[2]):
        seedIndex = findSeedIndex(index, len(p[0]))
        password += p[0][seedIndex - 1]
    return password


def findSeedIndex(p: int, length: int) -> int:
    while p > length:
        p -= length
        c = ceil(((1 + 8 * p) ** 0.5 - 1) / 2)
        p = c * (c + 1) // 2 - p + c
    return p


if __name__ == "__main__":
    main()
