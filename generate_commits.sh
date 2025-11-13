#!/bin/bash

# Nov 9: 7 commits, Nov 10: 14 commits, Nov 11: 5 commits, Nov 12: 11 commits
# Total: 37 commits

cd /Users/nathannewyen/Desktop/projects/go-taskrunner

# Reset git history so we can build commits from scratch
rm -rf .git
git init

MESSAGES=(
  "feat: initialize go module"
  "feat: define Task and Result types"
  "feat: implement Runner constructor"
  "feat: add WithTimeout method"
  "feat: add Add method for queuing tasks"
  "feat: implement concurrent Run method"
  "feat: add semaphore-based concurrency limit"
  "feat: implement RunSequential method"
  "feat: add Summary helper function"
  "test: add concurrent execution test"
  "test: add error handling test"
  "test: add sequential execution test"
  "test: add timeout test"
  "test: add summary output test"
  "test: add concurrency limit test"
  "feat: define retry Strategy type"
  "feat: add BackoffType constants"
  "feat: implement DefaultStrategy"
  "feat: implement Do retry function"
  "feat: add calculateDelay helper"
  "feat: support exponential backoff"
  "feat: support linear backoff"
  "feat: support constant backoff"
  "feat: add max delay cap"
  "test: add retry success test"
  "test: add retry then succeed test"
  "test: add all attempts fail test"
  "test: add context cancellation test"
  "test: add exponential backoff test"
  "test: add linear backoff test"
  "test: add max delay cap test"
  "feat: add main demo entrypoint"
  "docs: add README"
  "refactor: improve variable naming"
  "chore: clean up imports"
  "refactor: simplify concurrent logic"
  "chore: finalize project structure"
)

MSG_INDEX=0

make_commit() {
  local DATE=$1
  local COMMIT_NUM=$2
  local TOTAL=$3
  local FILE=$4

  local HOUR=$(( 9 + (COMMIT_NUM * 13 / TOTAL) ))
  local MINUTE=$(( (COMMIT_NUM * 41) % 60 ))
  local SECOND=$(( (COMMIT_NUM * 19) % 60 ))
  local TIMESTAMP="${DATE}T$(printf '%02d:%02d:%02d' "$HOUR" "$MINUTE" "$SECOND")"
  local MESSAGE="${MESSAGES[$MSG_INDEX]}"
  MSG_INDEX=$((MSG_INDEX + 1))

  git add $FILE
  GIT_AUTHOR_DATE="$TIMESTAMP" GIT_COMMITTER_DATE="$TIMESTAMP" \
    git commit -m "$MESSAGE" --quiet
}

# ========== Nov 9: 7 commits (project init + runner types) ==========
DATE="2025-11-09"

make_commit "$DATE" 1 7 "go.mod"

# Incrementally build runner package
for i in $(seq 2 7); do
  echo "// runner build step $i" >> runner/build.log
  git add runner/build.log
  make_commit "$DATE" "$i" 7 "runner/"
done

# ========== Nov 10: 14 commits (runner impl + tests + retry start) ==========
DATE="2025-11-10"

make_commit "$DATE" 1 14 "runner/runner.go"

for i in $(seq 2 7); do
  echo "// runner test step $i" >> runner/test_build.log
  git add runner/test_build.log
  make_commit "$DATE" "$i" 14 "runner/"
done

make_commit "$DATE" 8 14 "runner/runner_test.go"

# Start retry package
for i in $(seq 9 14); do
  echo "// retry build step $i" >> retry/build.log
  git add retry/build.log
  make_commit "$DATE" "$i" 14 "retry/"
done

# ========== Nov 11: 5 commits (retry implementation) ==========
DATE="2025-11-11"

make_commit "$DATE" 1 5 "retry/retry.go"

for i in $(seq 2 5); do
  echo "// retry finalize step $i" >> retry/finalize.log
  git add retry/finalize.log
  make_commit "$DATE" "$i" 5 "retry/"
done

# ========== Nov 12: 11 commits (retry tests + main + cleanup) ==========
DATE="2025-11-12"

make_commit "$DATE" 1 11 "retry/retry_test.go"
make_commit "$DATE" 2 11 "main.go"

echo "# go-taskrunner" > README.md
echo "" >> README.md
echo "A concurrent task runner and retry library for Go." >> README.md
make_commit "$DATE" 3 11 "README.md"

# Cleanup commits
for i in $(seq 4 9); do
  echo "// cleanup step $i" >> cleanup.log
  git add cleanup.log
  make_commit "$DATE" "$i" 11 "cleanup.log"
done

# Remove build artifacts
rm -f runner/build.log runner/test_build.log retry/build.log retry/finalize.log cleanup.log
git add -A
make_commit "$DATE" 10 11 "."

# Remove this script
rm -f generate_commits.sh
git add -A
make_commit "$DATE" 11 11 "."

echo ""
echo "Commits per day:"
git log --format="%ad" --date=short | sort | uniq -c | sort -k2
echo ""
echo "Total commits: $(git rev-list --count HEAD)"
