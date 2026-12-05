#!/bin/sh
# What the nightly tier (.github/workflows/nightly.yml) has done for a commit.
#
#   scripts/ci/nightly-status.sh ran    <sha>   exit 0 if a finished nightly run
#                                                tested <sha>, pass or fail
#   scripts/ci/nightly-status.sh passed <sha>   exit 0 if one tested it and every
#                                                test job passed
#
# Anything else exits 1. nightly.yml asks `ran` so that a night on which main
# has not changed tests nothing; release.yml asks `passed` so that a release
# is never built from a commit the nightly tier has not passed. A run that
# skipped its tests (main had not changed) or was cancelled counts as neither.
#
# Needs gh with GH_TOKEN and GITHUB_REPOSITORY set, and a token that may read
# Actions (`permissions: actions: read`).
set -eu

mode=${1:-}
sha=${2:-}
case "$mode" in ran | passed) ;; *) echo "usage: $0 ran|passed <sha>" >&2; exit 2 ;; esac
[ -n "$sha" ] || { echo "usage: $0 ran|passed <sha>" >&2; exit 2; }

# The decision and reporting jobs do not test anything, so they do not count.
gate='Has main changed?'
report='Report to GitHub Issues'

if ! ids=$(gh api "repos/$GITHUB_REPOSITORY/actions/workflows/nightly.yml/runs?head_sha=$sha&status=completed&per_page=50" \
	--jq '.workflow_runs[].id'); then
	echo "could not list the nightly runs for $sha" >&2
	exit 1
fi

for id in $ids; do
	# The latest attempt of each job (a re-run replaces a failed attempt).
	conclusions=$(gh api "repos/$GITHUB_REPOSITORY/actions/runs/$id/jobs?filter=latest&per_page=100" \
		--jq ".jobs[] | select(.name != \"$gate\" and .name != \"$report\") | .conclusion") || continue
	[ -n "$conclusions" ] || continue
	case "$mode" in
	ran)
		# Every test job finished with a result: none was skipped or cancelled.
		if ! printf '%s\n' "$conclusions" | grep -qvxE 'success|failure'; then
			echo "nightly run $id tested $sha"
			exit 0
		fi
		;;
	passed)
		if ! printf '%s\n' "$conclusions" | grep -qvx 'success'; then
			echo "nightly run $id passed on $sha"
			exit 0
		fi
		;;
	esac
done

case "$mode" in
ran) echo "no finished nightly run has tested $sha" ;;
passed) echo "no finished nightly run has passed on $sha" ;;
esac
exit 1
