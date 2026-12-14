#!/usr/bin/env bash
URL="$1"
[ -z "$URL" ] && exit 0
CODE="${ANT_LAUNCH_CODE:-}"
python3 - "$URL" "$CODE" <<'PY'
import json, sys, urllib.parse, urllib.request
url, code = sys.argv[1], sys.argv[2]
base = "http://127.0.0.1:19876"
opener = urllib.request.build_opener(urllib.request.ProxyHandler({}))
def req(m, p, b=None):
    data = json.dumps(b).encode() if b is not None else None
    r = urllib.request.Request(base + p, data=data, method=m, headers={"Content-Type": "application/json"})
    return json.loads(opener.open(r, timeout=15).read().decode())
try:
    act = req("GET", "/api/runtime/active")
    if act.get("running") and (not code or act.get("launchCode") == code):
        q = urllib.parse.quote(url, safe=":/?&=%#+-_.~")
        opener.open(urllib.request.Request(f"{base}/json/new?{q}", method="PUT"), timeout=10)
        print(f"[ant-browser] Opened in active {act.get('launchCode')}: {url}", flush=True)
    elif code:
        req("POST", "/api/launch", {"selector": {"code": code, "matchMode": "unique"}, "startUrls": [url], "skipDefaultStartUrls": True})
        print(f"[ant-browser] Launched {code} with: {url}", flush=True)
    else:
        print(f"[ant-browser] Open manually: {url}", flush=True)
except Exception as e:
    print(f"[ant-browser] Bridge error ({e}), open manually: {url}", flush=True)
PY
