# Usage: .\implement.ps1 20
# Fetches GitHub issue/PR #<n> of this repo, creates (or reuses) a git worktree
# for it, and starts Vibe there with the issue text as initial prompt.
#
# Worktree: <repo>\..\<reponame>-worktrees\issue-<n>-<slug-of-title>
# Branch:   vibe/issue-<n>-<slug>, based on origin/main.
#
# NOTE: the worktree is created here with plain git and Vibe is started with
# --workdir, NOT with `vibe --worktree`: on this machine vibe's own worktree
# preparation hangs (its spawned `git config` subprocess never returns), which
# leaves a half-created claim and an empty worktree dir and the TUI then sits
# at "Generating..." forever with 0 context.
#
# Vibe is expected to read the issue, plan, and wait for a go-ahead before
# implementing (see AGENT.md, "Issue-driven work"). Runs with --yolo so tool
# calls are auto-approved; the plan-then-wait workflow is enforced via the
# prompt and AGENT.md, not via approval prompts.
param(
    [Parameter(Mandatory = $true, Position = 0)]
    [ValidateRange(1, [int]::MaxValue)]
    [int]$IssueNo
)

$ErrorActionPreference = 'Stop'
Set-Location $PSScriptRoot   # main checkout of the repo

# --- repo coordinates (owner/name) from the origin remote -------------------
$remoteUrl = git remote get-url origin
if ($remoteUrl -match 'github\.com[:/](?<owner>[^/]+)/(?<repo>[^/]+?)(?:\.git)?/?$') {
    $owner = $Matches.owner
    $repo  = $Matches.repo
} else {
    $owner, $repo = 'hauti123', 'go-jv-1080'   # fallback
}
$apiBase = "https://api.github.com/repos/$owner/$repo"

# --- fetch the issue (title + body + comments) ------------------------------
$headers = @{ 'Accept' = 'application/vnd.github+json'; 'User-Agent' = 'implement.ps1' }
if ($env:GITHUB_TOKEN) { $headers['Authorization'] = "Bearer $env:GITHUB_TOKEN" }  # higher rate limit, optional

function Invoke-GitHubApi([string]$Url) {
    try {
        return Invoke-RestMethod -Uri $Url -Headers $headers -Method Get
    } catch {
        $status = $_.Exception.Response.StatusCode.value__
        if ($status -eq 404) { Write-Error "Not found: $Url -- issue/PR #$IssueNo does not exist (or is private)."; exit 1 }
        if ($status -eq 403) { Write-Error "GitHub API denied access to $Url (rate limit?). Set GITHUB_TOKEN for a higher limit."; exit 1 }
        throw
    }
}

$issueData = Invoke-GitHubApi "$apiBase/issues/$IssueNo"
$comments = @()
try { $comments = @(Invoke-GitHubApi "$apiBase/issues/$IssueNo/comments") } catch { }

$kind = 'issue'
if ($issueData.pull_request) { $kind = 'pull request' }

# --- worktree/branch name: issue-<n>-<slug of title> -------------------------
$slug = ($issueData.title.ToLowerInvariant() -replace '[^a-z0-9]+', '-').Trim('-')
$slug = ((@($slug -split '-' | Where-Object { $_ } | Select-Object -First 6)) -join '-')
if ($slug.Length -gt 40) { $slug = $slug.Substring(0, 40).Trim('-') }
if (-not $slug) { $slug = "issue-$IssueNo" }
$worktreeName = "issue-$IssueNo-$slug"
$branch  = "vibe/$worktreeName"
$wtRoot  = Join-Path (Split-Path $PSScriptRoot -Parent) "$((Get-Item $PSScriptRoot).Name)-worktrees"
$wtPath  = Join-Path $wtRoot $worktreeName

# --- create (or reuse) the worktree with plain git ---------------------------
New-Item -ItemType Directory -Force -Path $wtRoot | Out-Null
git worktree prune                                   # drop stale registrations
git fetch origin 2>$null                            # best effort: base = origin/main

if (Test-Path $wtPath) {
    if (-not (Test-Path "$wtPath\.git")) {
        Write-Error "$wtPath exists but is not a git worktree. Remove it manually and retry."; exit 1
    }
    Write-Host "Reusing existing worktree: $wtPath"
} else {
    $branchExists = git rev-parse --verify --quiet "refs/heads/$branch"
    if ($branchExists) {
        git worktree add "$wtPath" "$branch"
    } else {
        git worktree add -b "$branch" "$wtPath" origin/main
    }
    if ($LASTEXITCODE -ne 0) { Write-Error "git worktree add failed (exit $LASTEXITCODE)."; exit 1 }
    Write-Host "Created worktree: $wtPath (branch $branch, base origin/main)"
}

# --- build the initial prompt (single line, double quotes stripped so the
# --- native argument survives PowerShell quoting) ---------------------------
function Sanitize([string]$Text) {
    if (-not $Text) { return '' }
    $t = $Text -replace "`r`n", ' ' -replace "`r", ' ' -replace "`n", ' ' -replace '"', "'" -replace '\s+', ' '
    return $t.Trim()
}
$body = Sanitize $issueData.body
if ($body.Length -gt 3000) { $body = $body.Substring(0, 3000) + ' ...' }

$prompt = "Work on GitHub $kind #$IssueNo of this repo: '$($issueData.title)' ($($issueData.html_url)). Issue text: $body."
if ($comments.Count -gt 0) {
    $c = (@($comments | ForEach-Object { '- ' + (Sanitize $_.body) } | Select-Object -First 10)) -join ' '
    $prompt += " Comments: $c."
}
$prompt += " Read the issue, explore the relevant code, then present a short plan and WAIT for my go-ahead (or further instructions) before implementing anything. If the issue text is very limited or unclear, ask your clarifying questions first instead of assuming. Immediately create a PR for this branch (base: the repo's default branch) and push your commits to it. Follow AGENT.md (no code changes or commits without my confirmation)."

Write-Host "Issue:   [$kind #$IssueNo] $($issueData.title)"
Write-Host "URL:     $($issueData.html_url)"
Write-Host "Worktree: $wtPath"
Write-Host "Branch:   $branch"
Write-Host 'Starting Vibe ...'
vibe --workdir $wtPath --trust --yolo $prompt
