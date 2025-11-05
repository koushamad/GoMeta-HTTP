#!/bin/bash

# Comprehensive PR Merge Loop
# Handles: branch updates, conflict resolution, pipeline failures, and merging

REPO="iRavenIO/GoMeta-HTTP"
PRS=(223 224 225)
MAX_RETRIES=3
WAIT_TIME=60

echo "🚀 Starting PR Merge Loop"
echo "=========================="

for PR in "${PRS[@]}"; do
    echo ""
    echo "📋 Processing PR #$PR"
    echo "-------------------"

    RETRY_COUNT=0
    MERGED=false

    while [ $RETRY_COUNT -lt $MAX_RETRIES ] && [ "$MERGED" = false ]; do
        echo "🔄 Attempt $((RETRY_COUNT + 1))/$MAX_RETRIES"

        # Get PR details
        PR_INFO=$(gh pr view $PR --repo $REPO --json number,title,headRefName,state,mergeable,mergeStateStatus 2>&1)

        if echo "$PR_INFO" | grep -q '"state":"MERGED"'; then
            echo "✅ PR #$PR already merged"
            MERGED=true
            break
        fi

        BRANCH=$(echo "$PR_INFO" | jq -r '.headRefName')
        echo "📌 Branch: $BRANCH"

        # Step 1: Update branch with main
        echo "🔄 Updating branch with main..."
        git checkout main > /dev/null 2>&1
        git pull origin main > /dev/null 2>&1
        git checkout "$BRANCH" > /dev/null 2>&1

        # Check if merge is needed
        git fetch origin main > /dev/null 2>&1
        BEHIND=$(git rev-list --count HEAD..origin/main)

        if [ "$BEHIND" -gt 0 ]; then
            echo "⚠️  Branch is $BEHIND commits behind main, merging..."
            if git merge origin/main -m "Merge main into $BRANCH" > /dev/null 2>&1; then
                echo "✅ Merged main successfully"
                git push origin "$BRANCH" > /dev/null 2>&1
                echo "⏳ Waiting ${WAIT_TIME}s for CI to start..."
                sleep $WAIT_TIME
            else
                echo "❌ Merge conflict detected"
                git merge --abort > /dev/null 2>&1
                RETRY_COUNT=$((RETRY_COUNT + 1))
                continue
            fi
        else
            echo "✅ Branch is up to date"
        fi

        # Step 2: Wait for CI to complete
        echo "⏳ Waiting for CI checks to complete..."
        CI_COMPLETE=false
        CI_WAIT=0
        MAX_CI_WAIT=300  # 5 minutes

        while [ $CI_WAIT -lt $MAX_CI_WAIT ] && [ "$CI_COMPLETE" = false ]; do
            CHECKS=$(gh pr checks $PR --repo $REPO 2>&1)

            if echo "$CHECKS" | grep -q "pending"; then
                echo "⏳ CI still running... (${CI_WAIT}s/${MAX_CI_WAIT}s)"
                sleep 30
                CI_WAIT=$((CI_WAIT + 30))
            else
                CI_COMPLETE=true
                echo "✅ CI checks completed"
            fi
        done

        # Step 3: Check for failures
        CHECKS=$(gh pr checks $PR --repo $REPO 2>&1)

        if echo "$CHECKS" | grep -q "fail"; then
            echo "❌ CI checks failed"

            # Check if it's the Integration Tests flaky test
            if echo "$CHECKS" | grep -q "Integration Tests.*fail"; then
                echo "🔄 Integration Tests failed (possibly flaky), triggering re-run..."

                # Get the run ID
                RUN_ID=$(echo "$CHECKS" | grep "Integration Tests.*fail" | grep -o 'runs/[0-9]*' | head -1 | cut -d'/' -f2)

                if [ ! -z "$RUN_ID" ]; then
                    echo "🔄 Re-running workflow $RUN_ID..."
                    gh run rerun $RUN_ID --failed --repo $REPO > /dev/null 2>&1
                    echo "⏳ Waiting for re-run to complete..."
                    sleep 120
                fi
            else
                echo "❌ Non-flaky test failure detected"
                RETRY_COUNT=$((RETRY_COUNT + 1))
                continue
            fi
        fi

        # Step 4: Final check before merge
        CHECKS=$(gh pr checks $PR --repo $REPO 2>&1)
        FAIL_COUNT=$(echo "$CHECKS" | grep -c "fail" || true)
        PASS_COUNT=$(echo "$CHECKS" | grep -c "pass" || true)

        echo "📊 Final CI Status: $PASS_COUNT passing, $FAIL_COUNT failing"

        if [ $FAIL_COUNT -eq 0 ] && [ $PASS_COUNT -ge 7 ]; then
            echo "✅ All checks passing, attempting merge..."

            if gh pr merge $PR --squash --repo $REPO 2>&1; then
                echo "🎉 PR #$PR merged successfully!"
                MERGED=true

                # Update main after merge
                git checkout main > /dev/null 2>&1
                git pull origin main > /dev/null 2>&1

                break
            else
                echo "❌ Merge failed, retrying..."
                RETRY_COUNT=$((RETRY_COUNT + 1))
                sleep 10
            fi
        else
            echo "⚠️  CI checks not ready ($PASS_COUNT passing, $FAIL_COUNT failing)"
            RETRY_COUNT=$((RETRY_COUNT + 1))

            if [ $RETRY_COUNT -lt $MAX_RETRIES ]; then
                echo "⏳ Waiting 60s before retry..."
                sleep 60
            fi
        fi
    done

    if [ "$MERGED" = false ]; then
        echo "❌ Failed to merge PR #$PR after $MAX_RETRIES attempts"
        echo "⚠️  Manual intervention required"
    fi
done

echo ""
echo "=========================="
echo "✅ Merge Loop Complete"
echo "=========================="

# Final status report
git checkout main > /dev/null 2>&1
gh pr list --state open --repo $REPO
