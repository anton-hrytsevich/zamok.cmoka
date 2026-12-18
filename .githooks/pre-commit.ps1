#!/usr/bin/env pwsh
# pre-commit for zamok.cmoka — fail closed.
# Test use: pre-commit <message-file> [source-file ...]
# Commit use (no args): .git/COMMIT_EDITMSG + staged diff.

$ErrorActionPreference = 'Stop'

if ($PSScriptRoot) {
    $repoRoot = Split-Path -Parent $PSScriptRoot
} else {
    $repoRoot = (Get-Location).Path
}
$fail = [System.Collections.Generic.List[string]]::new()

# Resolve the commit message source.
if ($args.Count -ge 1) {
    $msgPath = $args[0]
} else {
    $msgPath = Join-Path $repoRoot '.git/COMMIT_EDITMSG'
}

$message = $null
if (Test-Path -LiteralPath $msgPath) {
    $message = Get-Content -LiteralPath $msgPath -Raw
} else {
    $fail.Add('MSG: no commit message source found')
}
if ($null -ne $message -and $message.Trim().Length -eq 0) {
    $fail.Add('MSG: empty commit message')
}

# Shape: <= 2 lines, <= 40 chars per line, no trailers.
if ($message -and $message.Trim().Length -gt 0) {
    $body = $message -replace "`r", ''
    $body = $body -replace '\s+$', ''
    $lines = $body -split "`n"
    if ($lines.Count -gt 2) {
        $fail.Add("MSG: $($lines.Count) lines; max 2")
    }
    for ($i = 0; $i -lt $lines.Count; $i++) {
        $n = $lines[$i].Length
        if ($n -gt 40) {
            $fail.Add("MSG: line $($i + 1) is $n chars; max 40")
        }
    }
    $attrib = '(?i)(co-authored-by\s*:|\bclaude\b|\banthropic\b)'
    if ($message -match $attrib) {
        $fail.Add('MSG: agent attribution or Co-Authored-By trailer')
    }
}

# Conservative secret-like patterns (gitleaks optional).
$secretPatterns = @(
    '(?i)gh[pousr]_[A-Za-z0-9]{20,}',
    '(?i)AKIA[0-9A-Z]{16}',
    '(?i)-----BEGIN[^-]*PRIVATE KEY-----',
    '(?i)\b(pass(word|wd)?|secret|token|api[_-]?key)\b\s*[:=]\s*["'']?[A-Za-z0-9_\-/+]{8,}'
)

# Scan text: message, optional source files, staged diff.
$scan = [System.Collections.Generic.List[string]]::new()
$scan.Add($message)
for ($i = 1; $i -lt $args.Count; $i++) {
    if (Test-Path -LiteralPath $args[$i]) {
        $scan.Add([string](Get-Content -LiteralPath $args[$i] -Raw))
    }
}
if ($args.Count -eq 0) {
    try {
        $gitleaks = Get-Command gitleaks -ErrorAction SilentlyContinue
        if ($gitleaks) {
            $out = & gitleaks protect --staged --redact 2>&1
            if ($LASTEXITCODE -ne 0) {
                $fail.Add('SCAN: gitleaks flagged staged content')
            }
        } else {
            $staged = & git -C $repoRoot diff --cached --no-ext-diff
            if ($LASTEXITCODE -eq 0) {
                $scan.Add(($staged -join "`n"))
            } else {
                $fail.Add('SCAN: staged diff unavailable; fail closed')
            }
        }
    } catch {
        $fail.Add('SCAN: staged scan failed; fail closed')
    }
}

foreach ($text in $scan) {
    if (-not $text) { continue }
    foreach ($p in $secretPatterns) {
        if ($text -match $p) {
            $fail.Add("SCAN: secret-like pattern: $p")
        }
    }
}

# Identity warnings (restored from shell hook).
$signingKey = ''
$author = ''
try {
    $signingKey = (& git -C $repoRoot config user.signingkey 2>$null | Out-String).Trim()
} catch { $signingKey = '' }
try {
    $author = (& git -C $repoRoot config --get user.name 2>$null | Out-String).Trim()
} catch { $author = '' }
if ([string]::IsNullOrWhiteSpace($signingKey)) {
    Write-Host 'WARNING: No signing key configured. Commit as palac8cmoka with ssh-sign.'
}
if ($author -ne 'palac8cmoka') {
    Write-Host "WARNING: Git user.name is '$author', should be 'palac8cmoka'"
}

# go vet on staged .go files (restored hard failure).
if ($args.Count -eq 0) {
    try {
        $stagedGo = & git -C $repoRoot diff --cached --name-only --diff-filter=ACM 2>$null
        $stagedGo = @($stagedGo) | Where-Object { $_ -match '\.go$' }
        foreach ($f in $stagedGo) {
            $full = Join-Path $repoRoot $f
            if (Test-Path -LiteralPath $full) {
                & go vet $full 2>$null
                if ($LASTEXITCODE -ne 0) {
                    $fail.Add("VET: go vet failed on $f")
                }
            }
        }
    } catch {
        $fail.Add('VET: staged go vet check failed; fail closed')
    }
}

if ($fail.Count -gt 0) {
    Write-Host 'pre-commit: BLOCKED'
    foreach ($f in $fail) { Write-Host "  - $f" }
    exit 1
}
Write-Host 'pre-commit: ok'
exit 0
