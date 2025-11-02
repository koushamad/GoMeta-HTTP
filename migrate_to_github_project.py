#!/usr/bin/env python3
"""
Migrate GoMeta tasks to GitHub Project
Reads all PO-*.md files and creates GitHub issues with full metadata
"""

import os
import re
import json
import subprocess
from pathlib import Path
from typing import Dict, List, Optional

# Configuration
TASKS_DIR = "/Users/kousha/Sites/Local/GoMeta/tasks"
REPO = "iRavenIO/GoMeta-HTTP"
PROJECT_NUMBER = 4
ORG = "iRavenIO"

def parse_frontmatter(content: str) -> Dict:
    """Extract YAML frontmatter from markdown"""
    match = re.search(r'^---\n(.*?)\n---', content, re.DOTALL)
    if not match:
        return {}

    frontmatter = {}
    yaml_content = match.group(1)

    # Simple YAML parsing (enough for our needs)
    for line in yaml_content.split('\n'):
        if ':' in line and not line.startswith(' '):
            key, value = line.split(':', 1)
            frontmatter[key.strip()] = value.strip().strip("'\"")

    return frontmatter

def parse_task_file(filepath: str) -> Dict:
    """Parse a task markdown file and extract all metadata"""
    with open(filepath, 'r') as f:
        content = f.read()

    frontmatter = parse_frontmatter(content)

    # Extract main content
    body_match = re.search(r'---\n---\n\n(.*)', content, re.DOTALL)
    body = body_match.group(1) if body_match else content

    # Extract task ID and title from filename
    filename = os.path.basename(filepath)
    task_id_match = re.search(r'(PO-\d+)', filename)
    task_id = task_id_match.group(1) if task_id_match else "Unknown"

    # Extract status, priority, phase from content
    status_match = re.search(r'\*\*Status\*\*:\s*([^\n]+)', body)
    priority_match = re.search(r'\*\*Priority\*\*:\s*([^\n]+)', body)
    phase_match = re.search(r'\*\*Phase\*\*:\s*([^\n]+)', body)
    effort_match = re.search(r'\*\*Estimated Effort\*\*:\s*([^\n]+)', body)
    actual_effort_match = re.search(r'\*\*Actual Effort\*\*:\s*([^\n]+)', body)
    score_match = re.search(r'\*\*Score\*\*:\s*([^\n]+)', body)

    # Extract dependencies
    deps_match = re.search(r'## Dependencies\n(.*?)(?=\n##|\Z)', body, re.DOTALL)
    dependencies = []
    if deps_match:
        dep_text = deps_match.group(1)
        dependencies = re.findall(r'PO-\d+', dep_text)

    # Extract PRs
    pr_match = re.search(r'## Related Pull Requests\n(.*?)(?=\n##|\Z)', body, re.DOTALL)
    prs = []
    if pr_match:
        pr_text = pr_match.group(1)
        prs = re.findall(r'#(\d+)', pr_text)

    return {
        'task_id': task_id,
        'title': frontmatter.get('title', filename),
        'description': frontmatter.get('description', ''),
        'status': status_match.group(1).strip() if status_match else 'Unknown',
        'priority': priority_match.group(1).strip() if priority_match else 'P2',
        'phase': phase_match.group(1).strip() if phase_match else 'Unknown',
        'estimated_effort': effort_match.group(1).strip() if effort_match else 'Unknown',
        'actual_effort': actual_effort_match.group(1).strip() if actual_effort_match else 'N/A',
        'score': score_match.group(1).strip() if score_match else 'N/A',
        'dependencies': dependencies,
        'prs': prs,
        'body': body,
        'filepath': filepath
    }

def create_issue_body(task: Dict) -> str:
    """Create formatted GitHub issue body"""
    body = f"""# {task['task_id']} - {task['title']}

## Metadata
- **Status**: {task['status']}
- **Priority**: {task['priority']}
- **Phase**: {task['phase']}
- **Estimated Effort**: {task['estimated_effort']}
- **Actual Effort**: {task['actual_effort']}
- **Score**: {task['score']}

## Dependencies
"""

    if task['dependencies']:
        for dep in task['dependencies']:
            body += f"- {dep}\n"
    else:
        body += "- None\n"

    body += "\n## Related Pull Requests\n"
    if task['prs']:
        for pr in task['prs']:
            body += f"- #{pr}\n"
    else:
        body += "- None yet\n"

    body += "\n---\n\n"
    body += task['body']

    return body

def create_github_issue(task: Dict) -> Optional[int]:
    """Create a GitHub issue using gh CLI"""
    title = f"[{task['task_id']}] {task['title']}"
    body = create_issue_body(task)

    # Determine labels based on status and priority
    labels = []

    # Status labels
    if '✅' in task['status'] or 'COMPLETED' in task['status'].upper():
        labels.append('status:completed')
    elif 'PROGRESS' in task['status'].upper():
        labels.append('status:in-progress')
    else:
        labels.append('status:todo')

    # Priority labels
    if 'P0' in task['priority']:
        labels.append('priority:critical')
    elif 'P1' in task['priority']:
        labels.append('priority:high')
    elif 'P2' in task['priority']:
        labels.append('priority:normal')
    else:
        labels.append('priority:low')

    # Phase labels
    phase_num = re.search(r'(\d+)', task['phase'])
    if phase_num:
        labels.append(f"phase-{phase_num.group(1)}")

    # Create issue using gh CLI
    cmd = [
        'gh', 'issue', 'create',
        '--repo', REPO,
        '--title', title,
        '--body', body,
        '--label', ','.join(labels)
    ]

    try:
        result = subprocess.run(cmd, capture_output=True, text=True, check=True)
        # Extract issue number from output
        issue_url = result.stdout.strip()
        issue_num = issue_url.split('/')[-1]
        print(f"✅ Created issue #{issue_num}: {task['task_id']}")
        return int(issue_num)
    except subprocess.CalledProcessError as e:
        print(f"❌ Failed to create issue for {task['task_id']}: {e.stderr}")
        return None

def add_issue_to_project(issue_number: int, task: Dict):
    """Add issue to GitHub Project"""
    cmd = [
        'gh', 'project', 'item-add', str(PROJECT_NUMBER),
        '--owner', ORG,
        '--url', f"https://github.com/{REPO}/issues/{issue_number}"
    ]

    try:
        subprocess.run(cmd, capture_output=True, text=True, check=True)
        print(f"  📋 Added to project: Issue #{issue_number}")
    except subprocess.CalledProcessError as e:
        print(f"  ❌ Failed to add to project: {e.stderr}")

def main():
    """Main execution"""
    print("🚀 Starting GoMeta Task Migration to GitHub Project\n")

    # Find all task files
    task_files = []
    for phase_dir in Path(TASKS_DIR).glob('phase-*'):
        task_files.extend(phase_dir.glob('PO-*.md'))

    task_files = sorted(task_files)
    print(f"📁 Found {len(task_files)} task files\n")

    # Parse all tasks
    tasks = []
    for filepath in task_files:
        try:
            task = parse_task_file(str(filepath))
            tasks.append(task)
        except Exception as e:
            print(f"⚠️  Error parsing {filepath}: {e}")

    print(f"✅ Successfully parsed {len(tasks)} tasks\n")
    print("="*60)
    print("\nCreating GitHub Issues...\n")

    # Create issues
    created_issues = {}
    for i, task in enumerate(tasks, 1):
        print(f"\n[{i}/{len(tasks)}] Processing {task['task_id']}...")

        issue_num = create_github_issue(task)
        if issue_num:
            created_issues[task['task_id']] = issue_num
            add_issue_to_project(issue_num, task)

        # Rate limiting - be nice to GitHub API
        if i % 10 == 0:
            print("\n⏸️  Pausing 5 seconds to respect rate limits...")
            import time
            time.sleep(5)

    print("\n" + "="*60)
    print("\n📊 Migration Summary:")
    print(f"  Total tasks: {len(tasks)}")
    print(f"  Issues created: {len(created_issues)}")
    print(f"  Failures: {len(tasks) - len(created_issues)}")

    # Save mapping
    with open('/Users/kousha/Sites/Local/GoMeta/task_to_issue_mapping.json', 'w') as f:
        json.dump(created_issues, f, indent=2)

    print(f"\n💾 Saved mapping to task_to_issue_mapping.json")
    print("\n✨ Migration complete!")

if __name__ == '__main__':
    main()
