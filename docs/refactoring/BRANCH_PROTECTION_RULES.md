---
title: "Branch Protection Rules - Phase 1"
phase: 1
type: "configuration"
version: "1.0"
last_updated: "2025-11-07"
---

# Branch Protection Rules for Phase 1

This document records the branch protection rules configured for Phase 1 refactoring branches.

## Protected Branch Pattern

**Branch**: `phase-1/core-refactoring`

Future Phase 1 branches will follow the same pattern and require similar protection.

---

## Protection Rules Applied

### Required Pull Request Reviews
- ✅ **Require pull request before merging**: Enabled
- ✅ **Required approving review count**: 1
- ❌ **Dismiss stale reviews**: Disabled (allow iterative reviews)
- ❌ **Require code owner reviews**: Disabled (single maintainer project)
- ❌ **Require last push approval**: Disabled

### Required Status Checks
- ✅ **Require status checks to pass**: Enabled
- ✅ **Require branches to be up to date before merging**: Enabled (strict mode)
- **Required checks**:
  - `build-test` - Build and test suite must pass
  - `lint-vet` - Linting and vetting must pass
  - `vulnerability-scan` - Security scan must pass

### Additional Protections
- ✅ **Block force pushes**: Enabled (prevent history rewriting)
- ✅ **Block branch deletions**: Enabled (prevent accidental deletion)
- ❌ **Require linear history**: Disabled (allow merge commits)
- ❌ **Require signed commits**: Disabled (not enforced yet)
- ❌ **Require conversation resolution**: Disabled (implicit in review)
- ❌ **Lock branch**: Disabled (development continues)
- ❌ **Enforce for admins**: Disabled (allow emergency fixes)

---

## Configuration Details

### Applied Via GitHub API

```bash
gh api repos/iRavenIO/GoMeta-HTTP/branches/phase-1/core-refactoring/protection \
  --method PUT \
  --input branch_protection.json
```

### JSON Configuration

```json
{
  "required_status_checks": {
    "strict": true,
    "contexts": ["build-test", "lint-vet", "vulnerability-scan"]
  },
  "enforce_admins": false,
  "required_pull_request_reviews": {
    "required_approving_review_count": 1,
    "dismiss_stale_reviews": false,
    "require_code_owner_reviews": false
  },
  "restrictions": null,
  "allow_force_pushes": false,
  "allow_deletions": false,
  "required_linear_history": false,
  "allow_fork_syncing": true
}
```

---

## Verification

### Current Protection Status

```bash
gh api repos/iRavenIO/GoMeta-HTTP/branches/phase-1/core-refactoring/protection \
  --jq '{
    "required_pr": .required_pull_request_reviews.required_approving_review_count,
    "required_checks": .required_status_checks.contexts,
    "force_push_allowed": .allow_force_pushes.enabled,
    "delete_allowed": .allow_deletions.enabled,
    "strict_status_checks": .required_status_checks.strict
  }'
```

**Output**:
```json
{
  "delete_allowed": false,
  "force_push_allowed": false,
  "required_checks": [
    "build-test",
    "lint-vet",
    "vulnerability-scan"
  ],
  "required_pr": 1,
  "strict_status_checks": true
}
```

### Test Protection

```bash
# This should FAIL with "protected branch" error
git checkout phase-1/core-refactoring
echo "test" > test.txt
git add test.txt
git commit -m "test: direct push attempt"
git push origin phase-1/core-refactoring

# Expected error:
# remote: error: GH006: Protected branch update failed
# To https://github.com/iRavenIO/GoMeta-HTTP.git
#  ! [remote rejected] phase-1/core-refactoring -> phase-1/core-refactoring (protected branch hook declined)
```

**Correct workflow**:
```bash
# Create PR instead
gh pr create --base main --head phase-1/core-refactoring \
  --title "Phase 1: Core Foundation Refactoring" \
  --body "Complete Phase 1 refactoring implementation"

# Wait for CI checks to pass
gh pr checks

# Request review
gh pr review --approve <PR_NUMBER>

# Merge after approval + green CI
gh pr merge <PR_NUMBER>
```

---

## Impact on Workflow

### Before Branch Protection
1. Direct push to `phase-1/core-refactoring` ✅
2. Force push allowed ✅
3. No review required ✅
4. CI checks optional ✅

### After Branch Protection
1. Direct push to `phase-1/core-refactoring` ❌ (requires PR)
2. Force push allowed ❌ (blocked)
3. Review required ✅ (1 approval minimum)
4. CI checks required ✅ (must be green)

### New Workflow

```
Commit → Push to branch → Create PR → CI checks run → Request review →
Approval received → Merge to main
```

**Key change**: All Phase 1 changes now go through PR review process, ensuring:
- Code quality via review
- Test coverage via CI
- No accidental force-pushes
- Clear merge history

---

## Troubleshooting

### Issue: Direct push rejected

**Error**:
```
remote: error: GH006: Protected branch update failed
! [remote rejected] phase-1/core-refactoring -> phase-1/core-refactoring (protected branch hook declined)
```

**Solution**: Create a PR instead of pushing directly:
```bash
gh pr create --base main --head phase-1/core-refactoring
```

### Issue: PR blocked by failing checks

**Error**: "Required status check 'build-test' is failing"

**Solution**: Fix the failing tests locally:
```bash
go test ./...  # Fix until all pass
git add .
git commit -m "fix: resolve test failures"
git push origin phase-1/core-refactoring  # Updates PR
```

### Issue: PR blocked by missing review

**Error**: "Review required but not provided"

**Solution**: Request review from maintainer:
```bash
gh pr review <PR_NUMBER> --request-reviewer @koushamad
```

### Issue: Need emergency fix bypassing protection

**Solution**: Admin can temporarily disable "Enforce for admins" in GitHub UI:
1. Go to: https://github.com/iRavenIO/GoMeta-HTTP/settings/branches
2. Edit `phase-1/core-refactoring` protection
3. Uncheck "Include administrators"
4. Make emergency fix
5. Re-enable "Include administrators"

---

## Future Branches

When creating new Phase 1 branches (e.g., `phase-1/module-extraction`), apply the same protection:

```bash
# For new branch: phase-1/new-feature
gh api repos/iRavenIO/GoMeta-HTTP/branches/phase-1/new-feature/protection \
  --method PUT \
  --input /tmp/branch_protection.json
```

Or use GitHub UI:
1. Go to: https://github.com/iRavenIO/GoMeta-HTTP/settings/branches
2. Click "Add branch protection rule"
3. Branch name pattern: `phase-1/*` (wildcard for all Phase 1 branches)
4. Enable same settings as documented above

---

## Related Documentation

- **PHASE_1_KICKOFF.md** - Phase 1 overview and timeline
- **PHASE_1_MIGRATION_CHECKLIST.md** - Migration process
- **DUAL_REPO_GIT_WORKFLOW.md** - Git workflow guidelines
- **CLAUDE.md** - Development patterns

---

## Summary

✅ Branch protection enabled for `phase-1/core-refactoring`
✅ Requires 1 approval before merge
✅ Requires 3 CI checks to pass (build-test, lint-vet, vulnerability-scan)
✅ Blocks force pushes and deletions
✅ Enforces up-to-date branches (strict mode)

**Result**: All Phase 1 changes go through proper review and CI validation.

---

**Document Version**: 1.0
**Last Updated**: 2025-11-07
**Applied To**: phase-1/core-refactoring
**Applied By**: Claude Code (Task #271)

Generated with [Claude Code](https://claude.com/claude-code)

Co-Authored-By: Claude <noreply@anthropic.com>
