param(
    [Parameter(Mandatory=$true)]
    [string]$Code,
    [switch]$RunAgy
)
$c = $Code.ToLower()
if ($c -notmatch '^gm\d{2}$') {
    Write-Error "Usage: .\enter-agy.ps1 GM13 [-RunAgy]"
    exit 1
}
$svc = "agy-$c"
$wslDir = "/mnt/c/Users/mimi/Documents/code/Ant-Browser/docker-agy"
wsl -d Ubuntu -- bash -lc "cd '$wslDir' && docker compose up -d $svc"
if ($RunAgy) {
    wsl -d Ubuntu -- bash -lc "docker exec -it $svc agy"
} else {
    wsl -d Ubuntu -- bash -lc "docker exec -it $svc bash"
}
