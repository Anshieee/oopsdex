#!/usr/bin/env bash
# Posts news in our Discord server. Used by discord.yml, new-tasks.yml, review.yml and
# release.yml in .github/workflows.
#
#   scripts/discord.sh release v0.3.0         a new release, in #announcements
#   scripts/discord.sh merged <from> <to>     what these commits brought: a thank-you in
#                                             #general, new entries in #errors and
#                                             #security-checks
#   scripts/discord.sh task                   an open beginner task, in #general
#   scripts/discord.sh tasks <run>            the beginner tasks that are new since the last
#                                             run of new-tasks.yml, in #general
#   scripts/discord.sh review <number>        a new pull request, in #github-updates. It
#                                             mentions the role in DISCORD_REVIEWERS
#   scripts/discord.sh reviewers              makes the role "Reviewers", gives it to the owner
#                                             of the server and prints its number. Needs
#                                             DISCORD_BOT_TOKEN. It's fine to run it again
#   scripts/discord.sh test                   a short message in each channel
#
# Each channel has a webhook. Its address is a secret, because everybody who knows it
# can post there: DISCORD_ANNOUNCEMENTS, DISCORD_GENERAL, DISCORD_ERRORS,
# DISCORD_SECURITY and DISCORD_GITHUB. Without one, nothing is posted there. DRY_RUN=1 prints the messages
# instead.
set -euo pipefail

repo=${GITHUB_REPOSITORY:-ultradevx/oopsdex}
url=https://github.com/$repo
site=https://${repo%/*}.github.io/${repo#*/}
all_tasks="$url/issues?q=is%3Aopen+label%3A%22good+first+issue%22"

# In each channel, Oopsie has another job, with its own name and picture (docs/oopsie).
# Oopsie Builder is in #github-updates, where GitHub itself posts too.
declare -A jobs=([ANNOUNCEMENTS]=News [GENERAL]=Buddy [ERRORS]=Fixer [SECURITY]=Cyber [GITHUB]=Builder)

# post <channel> <text> [everyone | number of a role] posts as the Oopsie of that channel.
# Names and titles come from other people, so they can't mention anybody
# (allowed_mentions). Only use "everyone" for text that is all ours. With a role, only that
# one can be mentioned.
# Flag 4 hides the link previews.
post() {
  local secret=DISCORD_$1 job=${jobs[$1]} body
  local webhook=${!secret:-}
  body=$(jq -n --arg text "$2" --arg mention "${3:-}" \
    --arg avatar "https://raw.githubusercontent.com/$repo/main/docs/oopsie/${job,,}.png" --arg name "Oopsie $job" '{
    username: $name, avatar_url: $avatar, content: $text[:2000], flags: 4, 
    allowed_mentions: (if $mention | test("^[0-9]+$") then {parse: [], roles: [$mention]}
      else {parse: [$mention | select(. != "")]} end)
  }')
  if [ -n "${DRY_RUN:-}" ]; then
    echo "$1 $body"
    return
  fi
  webhook=$(tr -d '[:space:]' <<<"$webhook")
  if [ -z "$webhook" ]; then
    echo "::notice::The secret $secret is not set, so nothing was posted there."
    return
  fi
  if ! [[ $webhook =~ ^https://(discord|discordapp)\.com/api/webhooks/[0-9]+/[A-Za-z0-9_-]+$ ]]; then
    echo "::error::The secret $secret is not the address of a Discord webhook."
    return 1
  fi
  if ! curl --silent --show-error --fail --retry 3 --max-time 20 --output /dev/null \
    --header 'Content-Type: application/json' --data-binary @- "$webhook" <<<"$body"; then
    echo "::error::Discord didn't accept the message for $secret. Does the webhook still exist?"
    return 1
  fi
  echo "Posted with $secret."
}

# plain makes text from other people safe to show: one line, without formatting.
# Round brackets stay as they are: Discord shows the \ in front of them inside a link.
plain() { tr -s '[:cntrl:]' ' ' <<<"$1" | sed 's/[][\\*_~`|<>#]/\\&/g; s/ *$//'; }

release() {
  post ANNOUNCEMENTS "@everyone **Oopsdex $1 is out** 🎉

What is new, and the download for Windows, macOS and Linux: $url/releases/tag/$1" everyone
}

merged() {
  local commit commits
  commits=$(git rev-list --reverse "$1..$2")
  for commit in $commits; do thank "$commit"; done
  if [ -z "$(git log --format= --name-only --diff-filter=A "$1..$2" -- handbook)" ]; then return; fi
  if ! wait_for_website "$2"; then
    echo "::warning::The website isn't ready, so the news links to the files on GitHub."
    site=''
  fi
  for commit in $commits; do new_entries "$commit"; done
}

# wait_for_website waits until the website with this commit, or a newer one, is published.
# It asks GitHub and not the page: GitHub Pages remembers a "not found" for some time, so
# asking for the page too early would make it worse.
wait_for_website() {
  local published status
  for _ in $(seq "${WAIT_TRIES:-60}"); do
    published=$(gh api "repos/$repo/actions/workflows/website.yml/runs?branch=main&status=success&per_page=1" \
      --jq '.workflow_runs[0].head_sha // empty') || published=''
    if [ -n "$published" ]; then
      status=$(gh api "repos/$repo/compare/$1...$published" --jq .status) || status=''
      if [ "$status" = identical ] || [ "$status" = ahead ]; then return; fi
    fi
    sleep "${WAIT_SECONDS:-10}"
  done
  return 1
}

# thank thanks the author of the pull request that brought a commit.
thank() {
  local pull author number title count
  pull=$(gh api "repos/$repo/commits/$1/pulls" --jq '[.[] | select(.merged_at)][0] // empty')
  if [ -z "$pull" ]; then return; fi
  author=$(jq -r .user.login <<<"$pull")
  number=$(jq -r .number <<<"$pull")
  title=$(plain "$(jq -r .title <<<"$pull")")
  if [ "$author" = "${repo%/*}" ] || [ "$(jq -r .user.type <<<"$pull")" = Bot ]; then return; fi

  local text="**Thank you, $(plain "$author")!** 💛 Your pull request is merged: [$title]($url/pull/$number)"
  # GitHub's search can be a little late, so it finds 0 or 1 for the first one.
  count=$(gh api -X GET search/issues -f q="repo:$repo is:pr is:merged author:$author" --jq .total_count) || count=2
  if [ "$count" -le 1 ]; then
    text+="

It's your first one here, welcome! Write a message in this channel to get the **Contributor** role."
  fi
  post GENERAL "$text"
}

# new_entries tells about the handbook entries that a commit added: security checks in
# #security-checks, all others in #errors.
new_entries() {
  local security=SECURITY
  # Without an address for #security-checks, the news still goes to #errors.
  if [ -z "${DISCORD_SECURITY:-}" ]; then security=ERRORS; fi
  list_entries "$1" ERRORS "New in the handbook" CONTRIBUTING.md 'handbook/*.md' ':!handbook/security/*'
  list_entries "$1" "$security" "New security checks" CONTRIBUTING.md#adding-a-security-check 'handbook/security/*.md'
}

# list_entries <commit> <channel> <headline> <guide> <files...> posts the new files as a list.
list_entries() {
  local commit=$1 channel=$2 headline=$3 guide=$4 file title kind link list='' count=0
  shift 4
  while IFS= read -r file; do
    title=$(git show "$commit:$file" | sed -n "s/^title: *//p" | head -1 | sed "s/^'\(.*\)'$/\1/; s/^\"\(.*\)\"$/\1/")
    link=${file#handbook/}
    link=$site/${link%.md}/
    case $file in
      handbook/security/*) kind='' ;; # the headline says it
      handbook/services/*) kind='**Service:** ' link='' ;; # has no page on the website
      *) kind='**Error:** ' ;;
    esac
    if [ -z "$site" ] || [ -z "$link" ]; then link=$url/blob/main/$file; fi
    count=$((count + 1))
    if [ "$count" -le 8 ]; then list+="
• $kind[$(plain "$title")]($link)"; fi
  done < <(git show --format= --name-only --diff-filter=A "$commit" -- "$@" ':!*/_template.md')
  if [ "$count" -eq 0 ]; then return; fi
  if [ "$count" -gt 8 ]; then list+="
• … and $((count - 8)) more"; fi
  post "$channel" "**$headline** 📖
$list

They are part of the next release. Do you know one that is missing? $url/blob/main/$guide"
}

# task picks one beginner task that nobody works on yet.
task() {
  local issue
  issue=$(gh api "repos/$repo/issues?labels=good%20first%20issue&state=open&assignee=none&per_page=100" \
    --jq '.[] | select(.pull_request | not) | "\(.number) \(.title)"' | shuf -n 1)
  if [ -z "$issue" ]; then
    echo "::notice::There is no open beginner task."
    return
  fi
  post GENERAL "**Beginner task of the week** 🛠️

[$(plain "${issue#* }")]($url/issues/${issue%% *})

It's one small text file, and you don't need Go for it. Want it? Write a comment on the task, and ask in this channel if you get stuck. Here are all tasks: $all_tasks"
}

# tasks lists the new beginner tasks. <run> is the number of this run of new-tasks.yml. It
# looks from the start of the last run that worked to the start of this one, so each task
# comes exactly once, also if Discord wasn't reachable in between.
tasks() {
  local since until new count list
  until=$(gh api "repos/$repo/actions/runs/$1" --jq .created_at)
  since=$(gh api "repos/$repo/actions/workflows/new-tasks.yml/runs?status=success&per_page=1" \
    --jq '.workflow_runs[0].created_at // empty')
  if [ -z "$since" ]; then since=$(date -u -d "$until - 1 hour" +%Y-%m-%dT%H:%M:%SZ); fi
  # Everybody can open an issue, so only the ones of the team count.
  new=$(gh api "repos/$repo/issues?labels=good%20first%20issue&state=open&sort=created&per_page=100" |
    jq --arg since "$since" --arg until "$until" '[.[]
      | select(.pull_request | not) | select(.created_at > $since and .created_at <= $until)
      | select(.author_association | IN("OWNER", "MEMBER", "COLLABORATOR"))
      | {number, title: .title[:100]}]')
  count=$(jq length <<<"$new")
  if [ "$count" -eq 0 ]; then
    echo "::notice::There are no new beginner tasks."
    return
  fi
  list=$(list_tasks "$new")
  if [ "$count" -gt 8 ]; then list+="
• … and $((count - 8)) more"; fi
  local headline="$count new beginner tasks" ask="Want one? Write a comment on it"
  if [ "$count" -eq 1 ]; then headline="A new beginner task" ask="Want it? Write a comment on the task"; fi
  post GENERAL "**$headline** 🛠️

$list

$ask, and ask in this channel if you get stuck. Here are all tasks: $all_tasks"
}

# list_tasks shows up to 8 of the tasks. If there are more, it takes some from the start, the
# middle and the end, because similar ones are usually opened one after the other.
list_tasks() {
  local number title kind
  jq -r 'sort_by(.number) as $all | ($all | length) as $n | [$n, 8] | min as $show
    | range($show) | $all[. * $n / $show | floor] | "\(.number) \(.title)"' <<<"$1" |
    while read -r number title; do
      kind=''
      case $title in
        'Add error: '*) kind='**Error:** ' title=${title#*: } ;;
        'Add security check: '*) kind='**Security:** ' title=${title#*: } ;;
        'Add service: '*) kind='**Service:** ' title=${title#*: } ;;
      esac
      echo "• $kind[$(plain "$title")]($url/issues/$number)"
    done
}

# review asks the reviewers to look at a pull request.
review() {
  local pull title author text role=${DISCORD_REVIEWERS:-}
  pull=$(gh api "repos/$repo/pulls/$1")
  title=$(plain "$(jq -r '.title[:200]' <<<"$pull")")
  author=$(plain "$(jq -r .user.login <<<"$pull")")
  text="**New pull request** 👀 [$title]($url/pull/$1) by $author"
  if jq -e '.author_association | IN("NONE", "FIRST_TIMER", "FIRST_TIME_CONTRIBUTOR")' <<<"$pull" >/dev/null; then
    text+="

It's their first one here! The tests only start when you press **Approve workflows to run** on that page."
  fi
  if [[ $role =~ ^[0-9]+$ ]]; then
    text="<@&$role> $text"
  else
    role=''
    echo "::notice::The variable DISCORD_REVIEWERS isn't the number of a role, so nobody is mentioned."
  fi
  post GITHUB "$text" "$role"
}

# discord <method> <path> [json] asks Discord as our bot. The token goes through a file
# descriptor, so it isn't in the list of running programs.
discord() {
  curl --silent --show-error --fail --retry 3 --max-time 20 --request "$1" \
    --header @<(printf 'Authorization: Bot %s' "$(tr -d '[:space:]' <<<"$DISCORD_BOT_TOKEN")") \
    --header 'Content-Type: application/json' ${3:+--data-binary "$3"} "https://discord.com/api/v10$2"
}

reviewers() {
  local servers server owner role
  if [ -z "${DISCORD_BOT_TOKEN:-}" ]; then
    echo "::error::The secret DISCORD_BOT_TOKEN is not set."
    return 1
  fi
  servers=$(discord GET /users/@me/guilds)
  if [ "$(jq length <<<"$servers")" -ne 1 ]; then
    echo "::error::The bot must be in exactly one server."
    return 1
  fi
  server=$(jq -r '.[0].id' <<<"$servers")
  owner=$(discord GET "/guilds/$server" | jq -r .owner_id)
  role=$(discord GET "/guilds/$server/roles" | jq -r '[.[] | select(.name == "Reviewers")][0].id // empty')
  if [ -z "$role" ]; then
    # No permissions: the role is only there to be mentioned.
    role=$(discord POST "/guilds/$server/roles" '{"name": "Reviewers", "permissions": "0", "color": 15844367}' | jq -r .id)
    echo "Made the role."
  fi
  discord PUT "/guilds/$server/members/$owner/roles/$role" >/dev/null
  echo "::notice::The owner has the role Reviewers. Save its number as the variable DISCORD_REVIEWERS: $role"
}

test_channels() {
  local channel failed=0
  for channel in ANNOUNCEMENTS GENERAL ERRORS SECURITY GITHUB; do
    post "$channel" "Hi, I'm Oopsie ${jobs[$channel]}! 👋 This is a test. From now on, I post news from GitHub here." || failed=1
  done
  return "$failed"
}

case ${1:-} in
  release) release "$2" ;;
  merged) merged "$2" "$3" ;;
  task) task ;;
  tasks) tasks "$2" ;;
  review) review "$2" ;;
  reviewers) reviewers ;;
  test) test_channels ;;
  *) sed -n '2,/^set/p' "$0" | sed '$d; s/^# \{0,1\}//' && exit 1 ;;
esac
