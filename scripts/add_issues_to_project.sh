#!/bin/bash

# Script to add issues to GitHub Project #4

REPO="iRavenIO/GoMeta-HTTP"
PROJECT_NUMBER=4
START_ISSUE=266
END_ISSUE=587

echo "🚀 Adding issues #${START_ISSUE}-#${END_ISSUE} to Project #${PROJECT_NUMBER}"
echo "━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━"

total=0
success=0
failed=0

for issue_num in $(seq $START_ISSUE $END_ISSUE); do
    total=$((total + 1))

    # Add issue to project
    if gh project item-add $PROJECT_NUMBER --owner iRavenIO --url "https://github.com/${REPO}/issues/${issue_num}" 2>/dev/null; then
        success=$((success + 1))
        echo "  ✅ Added issue #${issue_num}"
    else
        failed=$((failed + 1))
        echo "  ❌ Failed to add issue #${issue_num}"
    fi

    # Rate limiting: small delay every 10 issues
    if [ $((total % 10)) -eq 0 ]; then
        echo "  ⏸️  Pausing 2 seconds (processed ${total}/${END_ISSUE-START_ISSUE+1})"
        sleep 2
    fi
done

echo "━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━"
echo "📈 Summary:"
echo "  ✅ Successfully added: ${success} issues"
echo "  ❌ Failed: ${failed} issues"
echo "  📊 Total: ${total} issues"
echo "━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━"
