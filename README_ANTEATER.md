# Anteater — 3端整合系统（指纹浏览器 + Docker `agy` + Android `Pixel 9 Pro`）

Anteater 基于开源 [Ant-Browser](https://github.com/black-ant/Ant-Browser) 扩展而来，将每个账号环境升级为 **同出口 IP、同本地内网、同时区/语言** 的三端一体化工作台：

1. **指纹浏览器端（Browser）**
   - 双内核支持：`fingerprint-chromium 148.0.7778.215`（内置 `--fingerprint` / `--timezone`）与最新官方 `ungoogled-chromium 159.0.8154.58-1.1`
   - 统一 LaunchServer API（`http://127.0.0.1:19876`）与 CDP 接管
2. **Docker CLI 端（`agy` + `npx`）**
   - 每个实例一键点击 UI 中的 **Docker** 按钮即可打开对应容器终端（`agy-<code>`）
   - 内置 `agy` CLI、Node.js 22 / `npm` / `npx`、与浏览器实例一致的住宅代理与时区
   - 采用 `network_mode: host` + `/usr/local/bin/xdg-open`（`docker-agy/ant-open.sh`），在容器内运行 `npx antigravity-oauth` 或 `agy` 时会自动把 OAuth 登录页打开到对应的指纹浏览器实例，回调 `localhost:<port>` 直通容器
3. **Android 手机端（`Pixel 9 Pro` Android 15）**
   - 每个实例一键点击 UI 中的 **手机** 按钮，自动以同出口 IP（`-http-proxy`）与同时区（`-timezone`）启动 `Pixel_9_Pro` AVD
   - 配套脚本 `android/provision-pixel9pro.py` 支持一键 `-writable-system` / `adb root` / `adb remount` / 注入 Pixel 9 Pro (`caiman`) 指纹并清除 `su`

## 新增文件与改动

- `backend/app_anteater_tri_end.go`：新增 Wails 后端绑定 `AnteaterOpenDocker`、`AnteaterLaunchAndroid`、`AnteaterStopAndroid`
- `frontend/src/modules/browser/api/instances.ts`：新增前端 API 封装 `openProfileDockerTerminal`、`launchProfileAndroidPhone`
- `frontend/src/modules/browser/components/BrowserProfilesPanel.tsx`：在实例表格视图和卡片视图操作栏新增 **Docker** 与 **手机** 一键按钮
- `docker-agy/`：`Dockerfile`、`ant-open.sh`（OAuth 浏览器桥接）、`enter-agy.ps1`、`docker-compose.example.yml`
- `android/`：`provision-pixel9pro.py`、`start-pixel9pro.ps1`
