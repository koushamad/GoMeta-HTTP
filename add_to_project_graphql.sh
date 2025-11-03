#!/bin/bash
# Add all GoMeta issues to GitHub Project using GraphQL API
# This script uses gh api which works with existing token scopes

set -e

REPO_OWNER="iRavenIO"
REPO_NAME="GoMeta-HTTP"
ORG="iRavenIO"
PROJECT_NUMBER=4

echo "🚀 Adding GoMeta Issues to Project #${PROJECT_NUMBER}"
echo ""

# First, get the project ID
echo "📋 Getting project ID..."
PROJECT_ID=$(gh api graphql -f query='
  query($org: String!, $number: Int!) {
    organization(login: $org) {
      projectV2(number: $number) {
        id
      }
    }
  }
' -f org="${ORG}" -F number=${PROJECT_NUMBER} --jq '.data.organization.projectV2.id')

echo "✅ Project ID: ${PROJECT_ID}"
echo ""

# Read the task mapping
MAPPING_FILE="/Users/kousha/Sites/Local/GoMeta/task_to_issue_mapping.json"

if [ ! -f "$MAPPING_FILE" ]; then
    echo "❌ Error: Mapping file not found at $MAPPING_FILE"
    exit 1
fi

# Get total count
TOTAL=$(jq length "$MAPPING_FILE")
echo "📁 Found ${TOTAL} issues to add"
echo ""
echo "============================================================"
echo ""

SUCCESS=0
FAILED=0
COUNT=0

# Process each issue
while IFS= read -r line; do
    TASK_ID=$(echo "$line" | jq -r '.task')
    ISSUE_NUMBER=$(echo "$line" | jq -r '.issue')

    COUNT=$((COUNT + 1))
    echo "[${COUNT}/${TOTAL}] Adding ${TASK_ID} (Issue #${ISSUE_NUMBER})..."

    # Get the issue node ID
    ISSUE_ID=$(gh api graphql -f query='
      query($owner: String!, $repo: String!, $number: Int!) {
        repository(owner: $owner, name: $repo) {
          issue(number: $number) {
            id
          }
        }
      }
    ' -f owner="${REPO_OWNER}" -f repo="${REPO_NAME}" -F number=${ISSUE_NUMBER} --jq '.data.repository.issue.id' 2>/dev/null)

    if [ -z "$ISSUE_ID" ]; then
        echo "  ❌ Failed to get issue ID"
        FAILED=$((FAILED + 1))
        continue
    fi

    # Add issue to project
    RESULT=$(gh api graphql -f query='
      mutation($project: ID!, $content: ID!) {
        addProjectV2ItemById(input: {projectId: $project, contentId: $content}) {
          item {
            id
          }
        }
      }
    ' -f project="${PROJECT_ID}" -f content="${ISSUE_ID}" 2>&1)

    if echo "$RESULT" | grep -q '"item"'; then
        echo "  ✅ Successfully added to project"
        SUCCESS=$((SUCCESS + 1))
    else
        echo "  ❌ Failed to add to project"
        FAILED=$((FAILED + 1))
    fi

    # Rate limiting - pause every 10 items
    if [ $((COUNT % 10)) -eq 0 ]; then
        echo ""
        echo "⏸️  Pausing 2 seconds to respect rate limits..."
        echo ""
        sleep 2
    fi
done < <(jq -r 'to_entries[] | @json | @base64' "$MAPPING_FILE" | while read -r encoded; do
    echo "$encoded" | base64 --decode | jq -c '{task: .key, issue: .value}'
done)

echo ""
echo "============================================================"
echo ""
echo "📊 Summary:"
echo "  Total issues: ${TOTAL}"
echo "  Successfully added: ${SUCCESS}"
echo "  Failed: ${FAILED}"
echo ""
echo "✨ Done!"
