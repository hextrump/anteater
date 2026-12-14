param(
    [string]$Code = "GM13"
)
$c = $Code.ToLower()
$envFile = "C:\Users\mimi\Documents\code\Ant-Browser\docker-agy\env\$c.env"
$proxyLine = Get-Content $envFile | Where-Object { $_ -like 'HTTP_PROXY=*' } | Select-Object -First 1
$proxy = $proxyLine -replace '^HTTP_PROXY=', ''
$emu = "$env:LOCALAPPDATA\Android\Sdk\emulator\emulator.exe"
Write-Host "Starting Pixel_9_Pro paired with $Code ($proxy)..."
& $emu -avd Pixel_9_Pro -writable-system -no-snapshot-load -http-proxy $proxy -timezone America/Los_Angeles
