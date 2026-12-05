#!/bin/sh
# Keeps one GitHub issue, labelled nightly-failure, in step with the nightly
# tier (.github/workflows/nightly.yml):
#
#   - a nightly run with a failed job opens that issue, or comments on it if
#     it is already open, naming the failed jobs, the commit and the run;
#   - a nightly run in which every job passed comments on the open issue, if
#     there is one, and closes it.
#
#   NEEDS='<toJSON(needs) from the workflow>' scripts/ci/nightly-report.sh
#
# Needs gh with GH_TOKEN (issues: write), GITHUB_REPOSITORY, GITHUB_SHA,
# GITHUB_SERVER_URL and GITHUB_RUN_ID. Only job names and results go into the
# issue: nothing from the logs.
set -eu

label=nightly-failure
repo=$GITHUB_REPOSITORY
run_url="$GITHUB_SERVER_URL/$repo/actions/runs/$GITHUB_RUN_ID"
short=$(printf '%s' "$GITHUB_SHA" | cut -c1-7)

failed=$(printf '%s' "$NEEDS" | jq -r 'to_entries[] | select(.value.result == "failure") | .key')
skipped=$(printf '%s' "$NEEDS" | jq -r 'to_entries[] | select(.value.result != "success" and .value.result != "failure") | .key')

open=$(gh api "repos/$repo/issues?labels=$label&state=open&per_page=1" --jq '.[0].number // empty')

if [ -n "$failed" ]; then
	# The backticks are Markdown code spans in the issue, not command
	# substitutions, so the single quotes are meant (SC2016).
	# shellcheck disable=SC2016
	list=$(printf '%s\n' "$failed" | sed 's/^/- `/; s/$/`/')
	# shellcheck disable=SC2016
	body=$(printf 'The nightly checks failed on `main` at %s.\n\nFailed jobs:\n%s\n\nRun: %s\n\nRe-run the failed jobs from the run once fixed, or run **Actions → Nightly → Run workflow** on `main`. A release will not build until a nightly run passes on the commit it releases. This issue closes itself when a nightly run passes.' \
		"$GITHUB_SHA" "$list" "$run_url")
	if [ -n "$open" ]; then
		gh api "repos/$repo/issues/$open/comments" -f body="$body" --jq '.html_url'
	else
		# Creating the label first: it may not exist yet (422 if it does).
		gh api "repos/$repo/labels" -f name="$label" -f color=d73a4a \
			-f description='The nightly CI tier failed on main' >/dev/null 2>&1 || true
		gh api "repos/$repo/issues" -f title="Nightly checks failed on main ($short)" \
			-f body="$body" -f "labels[]=$label" --jq '.html_url'
	fi
	exit 0
fi

if [ -n "$skipped" ]; then
	# Cancelled or skipped jobs say nothing either way; leave the issue alone.
	echo "not every nightly job finished: $(printf '%s' "$skipped" | tr '\n' ' ')"
	exit 0
fi

if [ -n "$open" ]; then
	gh api "repos/$repo/issues/$open/comments" \
		-f body="Every nightly check passed on \`main\` at $GITHUB_SHA ($run_url). Closing." --jq '.html_url'
	gh api -X PATCH "repos/$repo/issues/$open" -f state=closed -f state_reason=completed --jq '.html_url'
else
	echo "every nightly job passed; no open $label issue"
fi
