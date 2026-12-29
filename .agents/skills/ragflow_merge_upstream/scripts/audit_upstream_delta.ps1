<#
.SYNOPSIS
  Read-only upstream delta, conflict MRI, migration collision, supersession, and RFX-1 isolation auditor for RAGFlow custom fork.
.DESCRIPTION
  Runs safely on Windows PowerShell 5.1 without modifying the working tree or git branches.
  Part of the workspace skill `.agents/skills/ragflow_merge_upstream`.
#>
[CmdletBinding()]
param(
    [string]$UpstreamRemote = "upstream",
    [string]$TargetRef = "upstream/main",
    [switch]$Fetch,
    [switch]$SkipFetch,
    [switch]$Json,
    [int]$SpineLineThreshold = 15
)

$ErrorActionPreference = "Stop"

function Invoke-Git {
    param([string[]]$GitArgs)
    $prevEAP = $ErrorActionPreference
    $ErrorActionPreference = "Continue"
    try {
        $out = & git @GitArgs 2>&1
        $code = $LASTEXITCODE
    }
    finally {
        $ErrorActionPreference = $prevEAP
    }
    return [PSCustomObject]@{
        ExitCode = $code
        Lines    = @($out | ForEach-Object { $_.ToString() })
    }
}

# 1. Verify repository root
$topRes = Invoke-Git @("rev-parse", "--show-toplevel")
if ($topRes.ExitCode -ne 0) {
    Write-Error "Not inside a git repository."
    exit 2
}
$repoRoot = $topRes.Lines[0].Trim()
Push-Location $repoRoot

try {
    # 2. Optional safe fetch (--no-tags avoids nightly tag clobber on Windows/upstream)
    if ($Fetch -and -not $SkipFetch) {
        $fRes = Invoke-Git @("fetch", $UpstreamRemote, "--no-tags")
        if ($fRes.ExitCode -ne 0) {
            $fRes = Invoke-Git @("-c", "http.sslBackend=openssl", "fetch", $UpstreamRemote, "--no-tags")
            if ($fRes.ExitCode -ne 0) {
                Write-Error ("Failed to fetch {0}: {1}" -f $UpstreamRemote, ($fRes.Lines -join "`n"))
                exit 2
            }
        }
    }

    # 3. Core refs & commit counts
    $headBranch = (Invoke-Git @("branch", "--show-current")).Lines[0].Trim()
    $headShort  = (Invoke-Git @("rev-parse", "--short", "HEAD")).Lines[0].Trim()
    $headDate   = (Invoke-Git @("show", "-s", "--format=%ad", "--date=short", "HEAD")).Lines[0].Trim()
    $tgtShort   = (Invoke-Git @("rev-parse", "--short", $TargetRef)).Lines[0].Trim()
    $tgtDate    = (Invoke-Git @("show", "-s", "--format=%ad", "--date=short", $TargetRef)).Lines[0].Trim()
    $mbFull     = (Invoke-Git @("merge-base", "HEAD", $TargetRef)).Lines[0].Trim()
    $mbShort    = (Invoke-Git @("rev-parse", "--short", $mbFull)).Lines[0].Trim()
    $mbDate     = (Invoke-Git @("show", "-s", "--format=%ad", "--date=short", $mbFull)).Lines[0].Trim()
    $mbSubj     = (Invoke-Git @("show", "-s", "--format=%s", $mbFull)).Lines[0].Trim()

    $upstreamCommits = [int](Invoke-Git @("rev-list", "--count", "$mbFull..$TargetRef")).Lines[0].Trim()
    $forkCommits     = [int](Invoke-Git @("rev-list", "--count", "$mbFull..HEAD")).Lines[0].Trim()

    # Latest official semver tag on upstream (best effort if network/cache available)
    $latestReleaseTag = ""
    $latestReleaseSha = ""
    $tagRes = Invoke-Git @("tag", "--list", "v*", "--sort=-v:refname")
    if ($tagRes.ExitCode -eq 0 -and $tagRes.Lines.Count -gt 0) {
        $stableTag = $tagRes.Lines | Where-Object { $_ -match '^v\d+\.\d+\.\d+$' } | Select-Object -First 1
        if ($stableTag) {
            $latestReleaseTag = $stableTag.Trim()
            $latestReleaseSha = (Invoke-Git @("rev-parse", "--short", "$latestReleaseTag^{commit}")).Lines[0].Trim()
        }
    }

    # 4. Silent DB Migration Collision Detector (RFX-02)
    $forkMigFiles = (Invoke-Git @("diff", "--name-only", "--diff-filter=A", "$mbFull..HEAD", "--", "internal/migration/")).Lines |
        Where-Object { $_ -match 'internal/migration/v(\d{6})_.+\.go$' -and $_ -notmatch '_test\.go$' }
    $upMigFiles = (Invoke-Git @("diff", "--name-only", "--diff-filter=A", "$mbFull..$TargetRef", "--", "internal/migration/")).Lines |
        Where-Object { $_ -match 'internal/migration/v(\d{6})_.+\.go$' -and $_ -notmatch '_test\.go$' }

    $upMigById = @{}
    foreach ($f in $upMigFiles) {
        if ($f -match 'v(\d{6})_') { $upMigById[$Matches[1]] = $f }
    }
    $migCollisions = @()
    $rfx02Violations = @()
    $cherryPickedMigrations = @()
    foreach ($f in $forkMigFiles) {
        if ($f -match 'v(\d{6})_') {
            $id = $Matches[1]
            if ($upMigById.ContainsKey($id) -and $upMigById[$id] -eq $f) {
                $cherryPickedMigrations += $f
                continue
            }
            $rfx02Violations += $f
            if ($upMigById.ContainsKey($id)) {
                $migCollisions += [PSCustomObject]@{
                    VersionID    = $id
                    ForkFile     = $f
                    UpstreamFile = $upMigById[$id]
                    Severity     = "CRITICAL_INIT_PANIC_AND_SKIP"
                }
            }
        }
    }

    # 5. In-memory 3-way merge-tree conflict MRI
    $mtRes = Invoke-Git @("merge-tree", "--write-tree", "--name-only", "HEAD", $TargetRef)
    $conflictLines = $mtRes.Lines | Where-Object { $_ -match '^CONFLICT ' }
    $conflictsAll  = @()
    $conflictsAdd  = @()
    $conflictsModDel = @()
    $conflictsContent = @()

    foreach ($cl in $conflictLines) {
        if ($cl -match '^CONFLICT \(([^)]+)\):.* in (.+)$') {
            $kind = $Matches[1]
            $path = $Matches[2].Trim()
        } elseif ($cl -match '^CONFLICT \((modify/delete)\): (\S+) ') {
            $kind = $Matches[1]
            $path = $Matches[2].Trim()
        } else {
            $kind = "other"
            $path = $cl
        }
        $entry = [PSCustomObject]@{ Kind = $kind; Path = $path; Raw = $cl }
        $conflictsAll += $entry
        if ($kind -eq "add/add") { $conflictsAdd += $entry }
        elseif ($kind -eq "modify/delete") { $conflictsModDel += $entry }
        else { $conflictsContent += $entry }
    }

    # Estimate upstream-side license/comment-only touches among conflicting files
    $licenseOnlyCount = 0
    $goConflicts = 0
    $webConflicts = 0
    $otherConflicts = 0
    foreach ($c in $conflictsAll) {
        if ($c.Path -like "internal/*" -or $c.Path -like "cmd/*") { $goConflicts++ }
        elseif ($c.Path -like "web/*") { $webConflicts++ }
        else { $otherConflicts++ }

        if ($c.Kind -eq "content" -or $c.Kind -eq "add/add") {
            $upLogs = (Invoke-Git @("log", "--format=%s", "$mbFull..$TargetRef", "--", $c.Path)).Lines
            if ($upLogs.Count -gt 0) {
                $nonCosmetic = $upLogs | Where-Object { $_ -notmatch '(?i)(license header|Apache-2\.0|drop stale Python|drop dead plan|comment|unused variable)' }
                if (-not $nonCosmetic) { $licenseOnlyCount++ }
            }
        }
    }

    # 6. Cherry-pick & Patch-ID Supersession Pre-Scan
    $forkPRLogs = (Invoke-Git @("log", "--format=%h %s", "$mbFull..HEAD")).Lines
    $upPRLogs   = (Invoke-Git @("log", "--format=%h %s", "$mbFull..$TargetRef")).Lines
    $upPRMap = @{}
    foreach ($ul in $upPRLogs) {
        if ($ul -match '\(#(\d{4,6})\)') { $upPRMap[$Matches[1]] = $ul }
    }
    $alreadyCherryPicked = @()
    foreach ($fl in $forkPRLogs) {
        if ($fl -match '\(#(\d{4,6})\)') {
            $pr = $Matches[1]
            if ($upPRMap.ContainsKey($pr)) {
                $alreadyCherryPicked += [PSCustomObject]@{
                    PR           = "#$pr"
                    ForkCommit   = $fl
                    UpstreamLine = $upPRMap[$pr]
                }
            }
        }
    }
    $exactPatchMatches = (Invoke-Git @("cherry", "HEAD", $TargetRef)).Lines | Where-Object { $_ -like "- *" }

    # Detect upstream reverts / churn in last 7 days (stability indicator)
    $revertCommits = $upPRLogs | Where-Object { $_ -match '(?i)\bRevert\b' }

    # 7. Infra & Dependency Breaking-Shift Alerts
    $infraAlerts = @()
    $goModDiff = (Invoke-Git @("diff", "$mbFull..$TargetRef", "--", "go.mod")).Lines
    $gormLines = $goModDiff | Where-Object { $_ -match 'gorm\.io/gorm' }
    if ($gormLines.Count -gt 0) {
        $infraAlerts += "go.mod GORM change: " + ($gormLines -join " | ")
    }
    $dockerDiff = (Invoke-Git @("diff", "$mbFull..$TargetRef", "--", "Dockerfile")).Lines
    if ($dockerDiff | Where-Object { $_ -match '^\+ARG NEED_MIRROR=1' }) {
        $infraAlerts += "Dockerfile changed default ARG NEED_MIRROR=1 (override NEED_MIRROR=0 outside China)"
    }
    if ($dockerDiff | Where-Object { $_ -match '^-.*build\.sh --cpp' }) {
        $infraAlerts += "Dockerfile removed ./build.sh --cpp (switched to prebuilt Infinity dev packages)"
    }
    $envDiff = (Invoke-Git @("diff", "$mbFull..$TargetRef", "--", "docker/.env", "docker/docker-compose-base.yml")).Lines
    $esLine = $envDiff | Where-Object { $_ -match '^\+STACK_VERSION=' }
    if ($esLine) { $infraAlerts += "docker/.env Elasticsearch bump: " + ($esLine -join "") }
    $infLine = $envDiff | Where-Object { $_ -match '^\+\s*image:.*infinity:' }
    if ($infLine) { $infraAlerts += "docker-compose-base.yml Infinity bump: " + ($infLine -join "") }
    if ($upMigFiles.Count -gt 0) {
        $infraAlerts += "Upstream added $($upMigFiles.Count) DB migrations ($($upMigFiles[0]) .. $($upMigFiles[-1]))"
    }

    # 8. RFX-1 Extension Isolation Health Score
    $excludeSpecs = @("--", ".", ":(exclude)_bmad", ":(exclude)_bmad-output", ":(exclude).agents", ":(exclude).claude")
    $forkStatusLines = (Invoke-Git (@("diff", "--name-status", "$mbFull..HEAD") + $excludeSpecs)).Lines
    $addedCount = 0; $modifiedCount = 0
    foreach ($sl in $forkStatusLines) {
        if ($sl -match '^A\s+') { $addedCount++ }
        elseif ($sl -match '^M\s+') { $modifiedCount++ }
    }
    $totalForkFiles = $addedCount + $modifiedCount
    $invasivePct = if ($totalForkFiles -gt 0) { [math]::Round(($modifiedCount * 100.0) / $totalForkFiles, 1) } else { 0.0 }

    $numstatLines = (Invoke-Git (@("diff", "--diff-filter=M", "--numstat", "$mbFull..HEAD") + $excludeSpecs)).Lines
    $heavySpines = @()
    foreach ($nl in $numstatLines) {
        $parts = $nl -split "`t"
        if ($parts.Count -ge 3 -and $parts[0] -match '^\d+$' -and $parts[1] -match '^\d+$') {
            $chg = [int]$parts[0] + [int]$parts[1]
            if ($chg -gt $SpineLineThreshold) {
                $heavySpines += [PSCustomObject]@{
                    File         = $parts[2]
                    Added        = [int]$parts[0]
                    Deleted      = [int]$parts[1]
                    TotalChanged = $chg
                }
            }
        }
    }
    $topSpines = $heavySpines | Sort-Object TotalChanged -Descending | Select-Object -First 15

    # 9. Strategy Decision Engine
    $targetIsReleaseTag = ($TargetRef -match '^v\d+\.\d+\.\d+$') -or ($latestReleaseSha -ne "" -and $latestReleaseSha -eq $tgtShort)
    $recommendedMode = "SELECTIVE_PATCH_BRANCH"
    $suggestedBranch = "patch/upstream-wave-$(Get-Date -Format 'yyyyMMdd')"
    $rationale = @()

    if ($migCollisions.Count -gt 0) {
        $rationale += "CRITICAL BLOCKER: Custom migration collides with upstream sequential ID ($($migCollisions[0].VersionID)). Execute RFX-02 migration isolation BEFORE any merge."
    }
    if ($targetIsReleaseTag -and $revertCommits.Count -eq 0) {
        $recommendedMode = "FULL_MERGE_NEW_BRANCH"
        $tagLabel = if ($TargetRef -match '^v\d+') { $TargetRef } else { $latestReleaseTag }
        $suggestedBranch = "merge/upstream-$($tagLabel -replace '[^a-zA-Z0-9._-]','-')-custom"
        $rationale += "Target matches stable official release tag ($tagLabel) with low churn -> clean full merge on a new branch recommended after Retirement Commit."
    } elseif ($upstreamCommits -eq 0) {
        $recommendedMode = "UP_TO_DATE"
        $suggestedBranch = $headBranch
        $rationale += "Branch is already up to date with $TargetRef."
    } else {
        $rationale += "Target $TargetRef is moving development HEAD ($upstreamCommits commits since $mbShort, $($revertCommits.Count) reverts, no newer stable release tag than '$latestReleaseTag')."
        $rationale += "Prefer selective P0/P1 cherry-pick branch + RFX-1 P0 isolation now, and schedule Full Merge when the next official release tag (e.g., v1.2.0) is cut."
    }

    $report = [PSCustomObject]@{
        Timestamp             = (Get-Date -Format "yyyy-MM-ddTHH:mm:ssK")
        Repository            = $repoRoot
        Branch                = $headBranch
        HeadCommit            = "$headShort ($headDate)"
        TargetRef             = "$TargetRef @ $tgtShort ($tgtDate)"
        MergeBase             = "$mbShort ($mbDate) - $mbSubj"
        LatestLocalReleaseTag = if ($latestReleaseTag) { "$latestReleaseTag ($latestReleaseSha)" } else { "none" }
        CommitDelta           = [PSCustomObject]@{ UpstreamAhead = $upstreamCommits; ForkAhead = $forkCommits; UpstreamReverts = $revertCommits.Count }
        MigrationAudit        = [PSCustomObject]@{ RFX02Violations = $rfx02Violations; UpstreamNewMigrations = $upMigFiles.Count; Collisions = $migCollisions }
        ConflictMRI           = [PSCustomObject]@{
            TotalConflicts      = $conflictsAll.Count
            ContentConflicts    = $conflictsContent.Count
            AddAddConflicts     = $conflictsAdd.Count
            ModifyDelete        = $conflictsModDel.Count
            CosmeticHeaderEst   = $licenseOnlyCount
            GoConflicts         = $goConflicts
            WebConflicts        = $webConflicts
            OtherConflicts      = $otherConflicts
        }
        SupersessionPreScan   = [PSCustomObject]@{
            AlreadyCherryPickedPRs = $alreadyCherryPicked
            ExactPatchIdMatches    = $exactPatchMatches.Count
        }
        InfraAlerts           = $infraAlerts
        RFX1IsolationHealth   = [PSCustomObject]@{
            TotalForkFiles        = $totalForkFiles
            AddedFiles            = $addedCount
            ModifiedCoreFiles     = $modifiedCount
            InvasiveRatioPercent  = $invasivePct
            SpineFilesOverThresh  = $heavySpines.Count
            Top15SpineHotspots    = $topSpines
        }
        Recommendation        = [PSCustomObject]@{
            Mode            = $recommendedMode
            SuggestedBranch = $suggestedBranch
            Rationale       = $rationale
        }
    }

    if ($Json) {
        $report | ConvertTo-Json -Depth 6
    } else {
        Write-Output "================================================================="
        Write-Output " RAGFlow Upstream Merge & RFX-1 Extension Audit"
        Write-Output "================================================================="
        Write-Output "Branch       : $($report.Branch) @ $($report.HeadCommit)"
        Write-Output "Target       : $($report.TargetRef)"
        Write-Output "Merge-Base   : $($report.MergeBase)"
        Write-Output "Latest Tag   : $($report.LatestLocalReleaseTag)"
        Write-Output "Commit Delta : Upstream +$upstreamCommits | Fork +$forkCommits | Upstream Reverts: $($revertCommits.Count)"
        Write-Output ""
        Write-Output "--- [1] DB MIGRATION AUDIT (RFX-02) ---"
        Write-Output "Upstream new migrations : $($upMigFiles.Count)"
        Write-Output "RFX-02 custom slot violations : $($rfx02Violations.Count)"
        if ($migCollisions.Count -gt 0) {
            foreach ($mc in $migCollisions) {
                Write-Output "  [CRITICAL] ID $($mc.VersionID): FORK '$($mc.ForkFile)' COLLIDES WITH UPSTREAM '$($mc.UpstreamFile)'!"
            }
        } else {
            Write-Output "  [OK] Zero migration ID collisions."
        }
        Write-Output ""
        Write-Output "--- [2] 3-WAY MERGE-TREE CONFLICT MRI ---"
        Write-Output "Total Conflicts : $($conflictsAll.Count) (Go: $goConflicts | Web: $webConflicts | Other: $otherConflicts)"
        Write-Output "  Content (M/M) : $($conflictsContent.Count) | Add/Add: $($conflictsAdd.Count) | Modify/Delete: $($conflictsModDel.Count)"
        Write-Output "  Cosmetic/License-header-only est. : $licenseOnlyCount"
        Write-Output ""
        Write-Output "--- [3] SUPERSESSION & CHERRY-PICK PRE-SCAN ---"
        Write-Output "Already cherry-picked PRs matched in target : $($alreadyCherryPicked.Count)"
        foreach ($cp in $alreadyCherryPicked) {
            Write-Output "  $($cp.PR) -> Fork: $($cp.ForkCommit)"
        }
        Write-Output "Exact git patch-id matches : $($exactPatchMatches.Count)"
        Write-Output ""
        Write-Output "--- [4] INFRASTRUCTURE & BREAKING-SHIFT ALERTS ---"
        if ($infraAlerts.Count -eq 0) { Write-Output "  [OK] No major infra/dep shifts detected." }
        else { foreach ($a in $infraAlerts) { Write-Output "  [WARN] $a" } }
        Write-Output ""
        Write-Output "--- [5] RFX-1 EXTENSION ISOLATION HEALTH ---"
        Write-Output "Total custom files : $totalForkFiles (Added: $addedCount | Modified Core: $modifiedCount | Invasive Ratio: $invasivePct%)"
        Write-Output "Core spine files modified > $SpineLineThreshold lines : $($heavySpines.Count)"
        Write-Output "Top 10 Modified Core Hotspots:"
        foreach ($sp in ($topSpines | Select-Object -First 10)) {
            Write-Output ("  {0,5} lines (+{1}/-{2})  {3}" -f $sp.TotalChanged, $sp.Added, $sp.Deleted, $sp.File)
        }
        Write-Output ""
        Write-Output "--- [6] STRATEGY RECOMMENDATION ---"
        Write-Output "Mode             : $recommendedMode"
        Write-Output "Suggested Branch : $suggestedBranch"
        foreach ($r in $rationale) { Write-Output "  * $r" }
        Write-Output "================================================================="
    }
}
finally {
    Pop-Location
}
