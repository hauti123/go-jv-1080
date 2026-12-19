# Usage: .\new-task.ps1 "Fix the GUI knob widget on high-DPI displays"
# Starts Vibe in yolo mode on a new git worktree; the worktree/branch name
# is derived from the task text (branch vibe/<slug>, based on origin/main).
param(
    [Parameter(Mandatory = $true, Position = 0)]
    [string]$Task
)

Set-Location C:\Daten\Development\go-jv-1080   # main checkout of go-jv-1080
vibe $Task --worktree --yolo --trust
