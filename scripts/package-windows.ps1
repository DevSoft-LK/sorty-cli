# Run from the repository root. The ZIP contains only explicitly selected files.
$ErrorActionPreference = 'Stop'
if (!(Test-Path 'cmd/sorty/main.go')) { throw 'Run from the Sorty CLI root.' }
if (Select-String -Path LICENSE -Pattern '^(<<<<<<<|=======|>>>>>>>)') { throw 'Resolve LICENSE first.' }
$version = [regex]::Match((Get-Content internal/config/metadata.go -Raw), 'AppVersion\s*=\s*"([\d.]+)"').Groups[1].Value
if (!$version) { throw 'Missing Sorty version.' }
$name = "Sorty-CLI-v$version-windows-amd64"
$stage = "dist/$name-$([guid]::NewGuid().ToString('N'))"
$zip = "dist/$name.zip"
$old = $env:CGO_ENABLED, $env:GOOS, $env:GOARCH
try {
    $env:CGO_ENABLED = '0'
    $env:GOOS = 'windows'
    $env:GOARCH = 'amd64'
    New-Item -ItemType Directory -Path $stage | Out-Null
    go build -mod=readonly -trimpath -buildvcs=false -ldflags '-s -w' -o "$stage/sorty.exe" ./cmd/sorty
    if ($LASTEXITCODE) { throw 'Windows build failed.' }
    & "$PSScriptRoot/set-windows-icon.ps1" -Executable "$stage/sorty.exe" -Icon 'assets/Sorty-CLI.ico'
    $metadata = go version -m "$stage/sorty.exe"
    if ($LASTEXITCODE -or !($metadata -match 'CGO_ENABLED=0')) { throw 'Packaged Go metadata check failed.' }
    Copy-Item LICENSE "$stage/LICENSE.txt"
    Copy-Item docs/commands/reference.md "$stage/COMMANDS.md"
    Copy-Item docs/release/START-HERE.txt $stage
    $modules = go list -buildvcs=false -mod=readonly -deps -f '{{with .Module}}{{if not .Main}}{{.Path}}@{{.Version}}|{{.Dir}}{{end}}{{end}}' ./cmd/sorty
    if ($LASTEXITCODE) { throw 'Could not list linked modules.' }
    $goRoot = go env GOROOT
    $notices = "$stage/THIRD-PARTY.txt"
    Get-Content -Raw "$goRoot/LICENSE" | Set-Content -Encoding utf8 $notices
    foreach ($module in ($modules | Sort-Object -Unique)) {
        if (!$module) { continue }
        $label, $dir = $module -split '\|', 2
        $licenses = Get-ChildItem -LiteralPath $dir -File | Where-Object Name -Match '^(LICENSE|COPYING|NOTICE)'
        if (!$licenses) { throw "Missing license for $label" }
        foreach ($file in $licenses) {
            Add-Content -Encoding utf8 $notices "`n--- $label / $($file.Name) ---`n"
            Get-Content -LiteralPath $file.FullName -Raw -Encoding utf8 | Add-Content -Encoding utf8 $notices
        }
    }
    Compress-Archive -Path "$stage/*" -DestinationPath $zip -Force
    $hash = (Get-FileHash $zip -Algorithm SHA256).Hash.ToLowerInvariant()
    "$hash  $name.zip" | Set-Content -Encoding ascii "$zip.sha256"
    Write-Output "$zip  $hash"
} finally {
    $env:CGO_ENABLED, $env:GOOS, $env:GOARCH = $old
}
