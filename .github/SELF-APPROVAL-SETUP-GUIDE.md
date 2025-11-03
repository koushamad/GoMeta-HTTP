---
title: "Self-Assignment and Self-Approval Configuration"
type: "Guide"
description: "Configuration guide for enabling self-assignment and self-approval of pull requests in GoMeta-HTTP repository"
status: "published"
created: "2025-10-30"
updated: "2025-10-30"
tags:
  - "github"
  - "workflow"
  - "permissions"
  - "configuration"
audience:
  - "maintainers"
  - "repository-admins"
complexity: "intermediate"
---

# Self-Assignment and Self-Approval Configuration Guide

**Repository:** GoMeta-HTTP
**Last Updated:** October 30, 2025
**Purpose:** Configure repository to allow self-assignment and self-approval of pull requests

---

## Current Status

✅ **Auto-assign configuration created** (`.github/auto_assign.yml`)
⚠️ **Self-approval requires repository settings changes**

---

## Part 1: Self-Assignment (Already Configured)

### Configuration File Created

File: `.github/auto_assign.yml`

```yaml
# Configuration for kentaro-m/auto-assign-action
addReviewers: true
addAssignees: true

# Automatically assign @koushamad as reviewer and assignee
reviewers:
  - koushamad
assignees:
  - koushamad

numberOfReviewers: 0  # Add all reviewers
numberOfAssignees: 0  # Add all assignees
```

**Result:** Every PR will automatically assign you (@koushamad) as both reviewer and assignee.

---

## Part 2: Self-Approval Configuration

GitHub has two modes for self-approval:

### Option A: Allow Self-Approval (Recommended for Solo/Small Teams)

**Steps to Configure:**

1. **Go to Repository Settings:**
   ```
   https://github.com/iRavenIO/GoMeta-HTTP/settings
   ```

2. **Navigate to Branches:**
   - Click "Branches" in the left sidebar
   - Find the `main` branch protection rule
   - Click "Edit" button

3. **Modify Branch Protection Rules:**

   **Current Settings (Strict):**
   - ✅ Require a pull request before merging
   - ✅ Require approvals: 1
   - ✅ Dismiss stale pull request approvals when new commits are pushed
   - ✅ Require review from Code Owners
   - ❌ **Require approval from someone other than the last pusher** (DISABLE THIS)

   **Recommended Settings for Self-Approval:**
   - ✅ Require a pull request before merging
   - ✅ Require approvals: 1
   - ✅ Dismiss stale pull request approvals when new commits are pushed
   - ✅ Require review from Code Owners
   - ❌ **UNCHECK:** "Require approval from someone other than the last pusher"
   - ✅ Do not allow bypassing the above settings

4. **Save Changes:**
   - Scroll to bottom
   - Click "Save changes"

**Result:** You can now approve your own PRs as long as you're a code owner.

### Option B: Bypass Branch Protection (Not Recommended)

If you want to bypass all protections:

1. Go to branch protection settings
2. Under "Rules applied to everyone including administrators"
3. ✅ Check "Allow specified actors to bypass required pull requests"
4. Add yourself (@koushamad) to the list

**Warning:** This removes all protection, including CI/CD checks. Not recommended.

---

## Part 3: CODEOWNERS Configuration

Ensure you're listed as a code owner:

**File:** `.github/CODEOWNERS`

```
# Global owner for all files
* @koushamad

# Specific patterns (if needed)
*.md @koushamad
*.go @koushamad
.github/ @koushamad
```

**Verify CODEOWNERS:**
```bash
# Check if file exists and you're listed
cat .github/CODEOWNERS
```

---

## Part 4: Testing Self-Approval

### Test the Configuration:

1. **Create a test PR:**
   ```bash
   git checkout -b test/self-approval
   echo "# Test" >> TEST.md
   git add TEST.md
   git commit -m "test: verify self-approval configuration"
   git push -u origin test/self-approval
   gh pr create --title "Test: Self-approval" --body "Testing self-approval configuration"
   ```

2. **Verify Auto-Assignment:**
   - Check that you're automatically assigned as reviewer
   - Check that you're automatically assigned as assignee

3. **Attempt Self-Approval:**
   - Go to the PR page
   - Click "Add your review"
   - Select "Approve"
   - Click "Submit review"

4. **Expected Results:**
   - ✅ Auto-assign workflow succeeds (adds you as reviewer/assignee)
   - ✅ You can approve your own PR
   - ✅ All CI/CD checks still run and must pass
   - ✅ You can merge after approval + CI/CD pass

5. **Clean Up:**
   ```bash
   # Close the test PR
   gh pr close <PR_NUMBER>
   git checkout main
   git branch -D test/self-approval
   git push origin --delete test/self-approval
   ```

---

## Part 5: Workflow for Self-Approved PRs

### Recommended Process:

1. **Create Feature Branch:**
   ```bash
   git checkout -b feature/your-feature
   # Make changes
   git add .
   git commit -m "feat: your feature"
   git push -u origin feature/your-feature
   ```

2. **Create PR:**
   ```bash
   gh pr create --title "feat: Your feature" --body "Description"
   ```

3. **Auto-Assignment Happens:**
   - Workflow automatically assigns you as reviewer
   - Workflow automatically assigns you as assignee

4. **Wait for CI/CD:**
   - ⏳ Wait for all 4 checks to complete:
     - Build & Test
     - Lint & Vet
     - Vulnerability Scan
     - Check Dockerfile Exists

5. **Self-Approve (After CI/CD Passes):**
   ```bash
   # Approve via CLI
   gh pr review <PR_NUMBER> --approve --body "Changes look good. All checks passing."

   # Or approve via web UI
   # Go to PR page → Files changed → Review changes → Approve → Submit
   ```

6. **Merge:**
   ```bash
   # Merge via CLI
   gh pr merge <PR_NUMBER> --squash --delete-branch

   # Or merge via web UI
   # Go to PR page → Squash and merge → Confirm
   ```

---

## Part 6: Current PR (#8) - Special Case

Since PR #8 was created before the configuration:

### Option 1: Manual Assignment

```bash
# Assign yourself manually
gh pr edit 8 --add-reviewer koushamad
gh pr edit 8 --add-assignee koushamad
```

### Option 2: Trigger Re-Run

```bash
# Close and reopen to trigger auto-assign
gh pr close 8
gh pr reopen 8
```

### Option 3: Direct Approval (If Settings Changed)

Once you've changed branch protection settings:

```bash
# Approve PR #8
gh pr review 8 --approve --body "Self-approval after configuration. All validation checks passed in comprehensive testing."

# Merge after CI/CD passes
gh pr merge 8 --squash --delete-branch
```

---

## Part 7: Repository Settings Summary

### Navigate to Settings:
```
https://github.com/iRavenIO/GoMeta-HTTP/settings
```

### Key Settings to Configure:

1. **General → Pull Requests**
   - ✅ Allow merge commits
   - ✅ Allow squash merging (recommended)
   - ✅ Allow rebase merging
   - ✅ Automatically delete head branches

2. **Branches → main protection**
   - ✅ Require a pull request before merging
   - ✅ Require approvals: 1
   - ❌ **UNCHECK:** "Require approval from someone other than the last pusher"
   - ✅ Require status checks to pass before merging
   - ✅ Require branches to be up to date before merging
   - ✅ Required checks:
     - Build & Test
     - Lint & Vet
     - Vulnerability Scan
     - Check Dockerfile Exists

3. **Code security and analysis**
   - ✅ Dependency graph
   - ✅ Dependabot alerts
   - ✅ Dependabot security updates

---

## Part 8: Verification Checklist

After making changes, verify everything works:

- [ ] `.github/auto_assign.yml` exists and contains your username
- [ ] `.github/CODEOWNERS` lists you as owner
- [ ] Branch protection allows self-approval (unchecked "require approval from someone other than last pusher")
- [ ] Create test PR and verify auto-assignment works
- [ ] Verify you can approve your own test PR
- [ ] Verify CI/CD checks still run
- [ ] Verify you can merge after approval + CI/CD pass
- [ ] Clean up test PR

---

## Part 9: Quick Commands Reference

```bash
# Check current branch protection
gh api repos/iRavenIO/GoMeta-HTTP/branches/main/protection | jq

# Assign yourself to PR
gh pr edit <PR_NUMBER> --add-reviewer koushamad --add-assignee koushamad

# Approve PR
gh pr review <PR_NUMBER> --approve --body "Approved"

# Merge PR (after approval + CI/CD)
gh pr merge <PR_NUMBER> --squash --delete-branch

# Check CODEOWNERS
cat .github/CODEOWNERS

# Check auto_assign config
cat .github/auto_assign.yml

# List workflow runs
gh run list --limit 5

# View workflow run details
gh run view <RUN_ID>
```

---

## Part 10: Troubleshooting

### Issue: "Auto-assign Reviewer" workflow fails

**Cause:** Missing `.github/auto_assign.yml` configuration file

**Solution:** ✅ Already fixed - file created in this guide

**Verify:**
```bash
cat .github/auto_assign.yml
```

### Issue: Cannot approve own PR

**Cause:** Branch protection requires approval from someone other than last pusher

**Solution:**
1. Go to Settings → Branches → Edit `main` protection
2. Uncheck "Require approval from someone other than the last pusher"
3. Save changes

**Verify:** Try approving a test PR

### Issue: Auto-assign doesn't work on old PRs

**Cause:** Workflow only triggers on new PRs (`opened` event)

**Solution:** Manually assign yourself:
```bash
gh pr edit <PR_NUMBER> --add-reviewer koushamad --add-assignee koushamad
```

### Issue: CI/CD checks fail

**Cause:** Branch protection is working correctly - checks must pass

**Solution:** Fix the failing checks before approval:
```bash
# View check status
gh pr checks <PR_NUMBER>

# View check logs
gh run view <RUN_ID> --log
```

---

## Part 11: Recommended Workflow

For solo developer projects, this is the recommended setup:

```yaml
Branch Protection (main):
✅ Require pull requests
✅ Require 1 approval (can be self)
✅ Require CI/CD checks to pass
✅ Require branches to be up to date
❌ Do NOT require approval from someone else
✅ Auto-delete branches after merge

Auto-Assignment:
✅ Auto-assign you as reviewer
✅ Auto-assign you as assignee

Result:
- You create PR
- Auto-assigned as reviewer/assignee
- CI/CD runs automatically
- You can approve your own PR
- You can merge after CI/CD passes
- Branch auto-deletes after merge
```

---

## Summary of Changes Needed

1. **Already Done ✅:**
   - Created `.github/auto_assign.yml`
   - Configuration includes your username

2. **You Need to Do:**
   - Go to repository Settings → Branches
   - Edit `main` branch protection rule
   - **UNCHECK:** "Require approval from someone other than the last pusher"
   - Save changes

3. **For Current PR #8:**
   - Option A: Manually assign yourself
   - Option B: Approve after changing settings
   - Option C: Close and reopen to trigger auto-assign

---

## Next Steps

1. **Commit this configuration:**
   ```bash
   cd /Users/kousha/Sites/Local/GoMeta/GoMeta-HTTP
   git checkout docs/readme-enhancement
   git add .github/auto_assign.yml .github/SELF-APPROVAL-SETUP-GUIDE.md
   git commit -m "chore: configure self-assignment and add self-approval guide"
   git push
   ```

2. **Update branch protection settings:**
   - Follow Part 2 instructions above
   - Uncheck "Require approval from someone other than last pusher"

3. **Test with PR #8:**
   - Manually assign yourself if needed
   - Approve the PR
   - Merge after CI/CD passes

---

**Configuration Status:** ✅ Ready to use (after branch protection update)

**Documentation:** This guide
**Support:** Refer to GitHub docs on branch protection

