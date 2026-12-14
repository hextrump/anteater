#!/usr/bin/env python3
"""Wait for Pixel_9_Pro AVD boot, root/remount, inject Pixel 9 Pro props, remove su, reboot, verify."""
import os
import subprocess
import sys
import time

ADB = os.path.join(os.environ["LOCALAPPDATA"], "Android", "Sdk", "platform-tools", "adb.exe")


def run(args, check=False):
    r = subprocess.run([ADB] + args, capture_output=True, text=True, timeout=120)
    out = (r.stdout + "\n" + r.stderr).strip()
    if check and r.returncode != 0:
        raise RuntimeError(f"adb {args} failed ({r.returncode}): {out}")
    return r.returncode, out


def wait_boot(timeout=180):
    print("Waiting for device...", flush=True)
    run(["wait-for-device"])
    deadline = time.time() + timeout
    while time.time() < deadline:
        rc, out = run(["shell", "getprop", "sys.boot_completed"])
        if out.strip() == "1":
            print("BOOT_COMPLETED", flush=True)
            time.sleep(3)
            return
        time.sleep(2)
    raise TimeoutError("AVD did not finish booting in time")


wait_boot()
print("ROOT:", run(["root"]))
time.sleep(2)
rc, remount_out = run(["remount"])
print("REMOUNT_1:", rc, remount_out)
if "reboot" in remount_out.lower() or rc != 0:
    print("Rebooting to complete overlayfs remount...", flush=True)
    run(["reboot"])
    time.sleep(5)
    wait_boot()
    print("ROOT_2:", run(["root"]))
    time.sleep(2)
    print("REMOUNT_2:", run(["remount"]))

inject_cmd = (
    "echo 'ro.product.model=Pixel 9 Pro' >> /system/build.prop && "
    "echo 'ro.product.brand=google' >> /system/build.prop && "
    "echo 'ro.product.name=caiman' >> /system/build.prop && "
    "echo 'ro.product.device=caiman' >> /system/build.prop && "
    "echo 'ro.build.type=user' >> /system/build.prop && "
    "echo 'ro.build.tags=release-keys' >> /system/build.prop && "
    "echo 'ro.build.fingerprint=google/caiman/caiman:15/AP3A.240905.001.A2/12345678:user/release-keys' >> /system/build.prop && "
    "echo 'ro.serialno=R58N9Pro2025X' >> /system/build.prop && "
    "echo 'persist.sys.timezone=America/Los_Angeles' >> /system/build.prop && "
    "echo 'persist.sys.locale=en-US' >> /system/build.prop"
)
print("INJECT_BUILD_PROP:", run(["shell", inject_cmd]))
print("REMOVE_SU:", run(["shell", "rm -f /system/bin/su /system/xbin/su /sbin/su /vendor/bin/su"]))

print("REBOOTING_TO_APPLY...", flush=True)
run(["reboot"])
time.sleep(5)
wait_boot()

print("VERIFY model:", run(["shell", "getprop", "ro.product.model"]))
print("VERIFY brand:", run(["shell", "getprop", "ro.product.brand"]))
print("VERIFY fingerprint:", run(["shell", "getprop", "ro.build.fingerprint"]))
print("VERIFY serialno:", run(["shell", "getprop", "ro.serialno"]))
print("VERIFY which su:", run(["shell", "which", "su"]))

# Create reusable start-pixel9pro.ps1 launcher
LAUNCHER = r"""param(
    [string]$Code = "GM13"
)
$c = $Code.ToLower()
$envFile = "C:\Users\mimi\Documents\code\Ant-Browser\docker-agy\env\$c.env"
$proxyLine = Get-Content $envFile | Where-Object { $_ -like 'HTTP_PROXY=*' } | Select-Object -First 1
$proxy = $proxyLine -replace '^HTTP_PROXY=', ''
$emu = "$env:LOCALAPPDATA\Android\Sdk\emulator\emulator.exe"
Write-Host "Starting Pixel_9_Pro paired with $Code ($proxy)..."
& $emu -avd Pixel_9_Pro -writable-system -no-snapshot-load -http-proxy $proxy -timezone America/Los_Angeles
"""
open(r"C:\Users\mimi\Documents\code\Ant-Browser\start-pixel9pro.ps1", "w", encoding="utf-8").write(LAUNCHER)
print("ALL_ANDROID_PROVISIONING_DONE")
