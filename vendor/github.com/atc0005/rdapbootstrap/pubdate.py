#!/usr/bin/python3

# Copyright 2026 Adam Chalkley
#
# https://github.com/atc0005/rdapbootstrap
#
# Licensed under the MIT License. See LICENSE file in the project root for
# full license information.

import json
import sys

if len(sys.argv) < 2:
    print(f"Usage: python {sys.argv[0]} <name>", file=sys.stderr)
    sys.exit(1)

data = json.load(open(sys.argv[1]))
publication = data.get("publication")
print(publication)
