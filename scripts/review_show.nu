#!/usr/bin/env nu
# Print the body of the newest structured PR review on a PR (e.g. the
# review-agent's). Reads the forgejo CLI's JSON output and picks the review
# with the highest id — nu replacement of the previous jq one-liner.

def main [pr: string] {
    let reviews = (
        forgejo --no-hints pr reviews $pr --all -o json
        | complete | get stdout
        | from json
    )
    if ($reviews | is-empty) {
        return ''
    }
    let newest = ($reviews | sort-by -r {|r| $r.id | into int } | first)
    $newest.body? | default ''
}
