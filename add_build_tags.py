#!/usr/bin/env python3
"""Add //go:build ignore tags to all .go files in .disabled directories"""

import os
import glob

# Find all .go files in .disabled directories
disabled_dirs = [
    "plugins/examples/validator.disabled",
    "sdk/examples.disabled",
    "sdk/plugin.disabled"
]

for disabled_dir in disabled_dirs:
    if not os.path.exists(disabled_dir):
        continue

    go_files = glob.glob(f"{disabled_dir}/**/*.go", recursive=True)

    for filepath in go_files:
        # Read the file
        with open(filepath, 'r') as f:
            content = f.read()

        # Check if build tag already exists
        if content.startswith("//go:build"):
            print(f"Skipping (already has tag): {filepath}")
            continue

        # Add build tag at the beginning
        new_content = "//go:build ignore\n\n" + content

        # Write back
        with open(filepath, 'w') as f:
            f.write(new_content)

        print(f"Added build tag to: {filepath}")

print("\nDone!")
