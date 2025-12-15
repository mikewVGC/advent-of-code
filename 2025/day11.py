
class Node():
    def __init__(self, name):
        self.name = name
        self.terminal = False
        self.connections = {}

    def add_connection(self, node):
        self.connections[node.name] = node

nodes = {}

# uhh does this work? (apparently it does!) ... at least for part 1
def walk_all_to_terminal(node, acc, depth = 0):
    print(f"current depth: {depth}")
    for connection in node.connections.values():
        if connection.terminal == True:
            print(f"terminated! {acc}")
            acc += 1
            continue

        acc = walk_all_to_terminal(connection, acc, depth + 1)

    return acc


with open("2025/input/day11", "r") as file:
    lines = file.read().splitlines()

    for line in lines:
        device, _ = line.split(':')
        nodes[device] = Node(device)

    for line in lines:
        device, outputs_str = line.split(': ')
        outputs = outputs_str.split(' ')

        for output in outputs:
            if output == 'out':
                nodes[device].terminal = True
                continue

            nodes[device].add_connection(nodes[output])


#paths = walk_all_to_terminal(nodes['you'], 0)

#print(f"Part 1: {paths}")

paths = walk_all_to_terminal(nodes['svr'], 0)

print(f"Part 2: {paths}")
