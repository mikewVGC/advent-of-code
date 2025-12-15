
import re

shapes = []
regions =[]

with open("2025/input/day12-example", "r") as file:
    lines = file.read().splitlines()

    mode = ""

    current_shape = []
    for line in lines:
        if mode == "" and re.match(r"[0-9]+:", line):
            mode = "shape"
            continue

        if mode == "" and re.match(r"^[0-9]+x[0-9]+:", line):
            hunks = line.split(": ")
            current_region = {}
            current_region["w"], current_region["h"] = list(map(lambda x: int(x), hunks[0].split('x')))
            current_region["shapes_needed"] = list(map(lambda x: int(x), hunks[1].split(' ')))
            regions.append(current_region)
            continue

        if mode == "shape" and len(line) > 0:
            current_shape.append(line)
            continue

        if mode == "shape" and len(line) == 0:
            shapes.append(current_shape)
            current_shape = []
            mode = ""
            continue
            
