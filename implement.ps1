# Usage: .\implement.ps1 20
# Fetches GitHub issue/PR #<n> of this repo, then starts Vibe in a git worktree
# named issue-<n>-<slug-of-title> (branch vibe/issue-<n>-<slug>, based on
# origin/main). The issue text is passed as the initial prompt; Vibe is
# expected to read it, plan, and wait for a go-ahead before implementing
# (see AGENT.md, "Issue-driven work"). Deliberately no --yolo.
param(
    [Parameter(Mandatory = $true, Position = 0)]
    [ValidateRange(1, [int]::MaxValue)]
    [int]$IssueNo
)

$ErrorActionPreference = 'Stop'
Set-Location $PSScriptRoot   # main checkout of go-jv-1080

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
Write-Host "Worktree/branch: vibe/$worktreeName"
Write-Host 'Starting Vibe ...'
vibe --worktree $worktreeName --trust $prompt
