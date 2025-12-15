
import re

class Machine():
    def __init__(self, lights, buttons, joltage):
        self.lights = lights
        self.buttons = buttons
        self.joltage = joltage


    def press_button(self, number):
        for light in self.buttons[number]:
            self.lights[light] = 0 if self.lights[light] == 1 else 0

def turn_on_all_lights(machine):
    needed_ops = []
    for i, light in enumerate(machine.lights):
        if light == 1:
            needed_ops.append(0)
        else:
            needed_ops.append(1)

    print(needed_ops)
    # [ 1, 0, 0, 1 ] -- need (1, 2)
    #                -- doesn't exist
    #                -- find combos that result in: (1) (2) (meaning an even number of other items)

    # light you need to remain: even number (on -> off etc)
    # light you need toggled  : odd number (on, on -> off -> on etc)

    for button in machine.buttons:
        print(button)

machines = []

with open("2025/input/day10-example", "r") as file:
    lines = file.read().splitlines()
    for line in lines:
        items = line.split(' ')
        lights = list(map(lambda x: 1 if x == '#' else 0, list(items[0][1:-1])))
        buttons = list(map(lambda x: list(map(lambda x: int(x), x)), list(map(lambda x: x.split(','), list(map(lambda x: x[1:-1], items[1:len(items) - 1]))))))
        joltage = list(map(lambda x: int(x), items[len(items) - 1][1:-1].split(',')))

        machines.append(
            Machine(lights, buttons, joltage)
        )


for machine in machines:
    turn_on_all_lights(machine)
    break
