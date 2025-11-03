#!/usr/bin/env python3
"""
Add all GoMeta issues to GitHub Project
Reads the task-to-issue mapping and adds each issue to the project
"""

import json
import subprocess
import time

# Configuration
REPO = "iRavenIO/GoMeta-HTTP"
PROJECT_NUMBER = 4
ORG = "iRavenIO"
MAPPING_FILE = "/Users/kousha/Sites/Local/GoMeta/task_to_issue_mapping.json"

def add_issue_to_project(issue_number: int, task_id: str) -> bool:
    """Add an issue to the GitHub Project"""
    cmd = [
        'gh', 'project', 'item-add', str(PROJECT_NUMBER),
        '--owner', ORG,
        '--url', f"https://github.com/{REPO}/issues/{issue_number}"
    ]

    try:
        subprocess.run(cmd, capture_output=True, text=True, check=True)
        print(f"✅ Added issue #{issue_number} ({task_id}) to project")
        return True
    except subprocess.CalledProcessError as e:
        print(f"❌ Failed to add issue #{issue_number} ({task_id}): {e.stderr.strip()}")
        return False

def main():
    """Main execution"""
    print("🚀 Adding GoMeta Issues to GitHub Project #4\n")

    # Load mapping
    with open(MAPPING_FILE, 'r') as f:
        mapping = json.load(f)

    print(f"📁 Found {len(mapping)} issues to add\n")
    print("="*60)
    print()

    success_count = 0
    fail_count = 0

    for i, (task_id, issue_number) in enumerate(mapping.items(), 1):
        print(f"[{i}/{len(mapping)}] Processing {task_id} (Issue #{issue_number})...")

        if add_issue_to_project(issue_number, task_id):
            success_count += 1
        else:
            fail_count += 1

        # Rate limiting - be nice to GitHub API
        if i % 10 == 0:
            print("\n⏸️  Pausing 2 seconds to respect rate limits...\n")
            time.sleep(2)

    print("\n" + "="*60)
    print("\n📊 Summary:")
    print(f"  Total issues: {len(mapping)}")
    print(f"  Successfully added: {success_count}")
    print(f"  Failed: {fail_count}")
    print("\n✨ Done!")

if __name__ == '__main__':
    main()
