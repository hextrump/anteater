<p align="center">
  <img src="build/appicon.png" width="180" alt="Anteater Logo" />
</p>

<h1 align="center">Anteater</h1>

<p align="center">
  <b>Anteater 3端整合系统</b>：指纹浏览器 + 同 IP Docker (<code>agy</code> / <code>npx</code>) + 同 IP Android (<code>Pixel 9 Pro</code>) 一体化多账号隔离工作台
</p>

<p align="center">
  <a href="https://github.com/hextrump/anteater">GitHub 仓库</a> · 当前版本 <code>2.0.0</code>
</p>

---

## 核心特性

### 1. 指纹浏览器端（Browser）
- **无实例数量限制**：移除并发实例数量上限，自由创建与运行多账号隔离环境。
- **双内核共存**：
  - `fingerprint-chromium 148.0.7778.215`（内置 `--fingerprint` / `--timezone`，配合 `--disable-spoofing=gpu,canvas` 实测 BrowserScan **100%**）
  - 最新官方 `ungoogled-chromium 159.0.8154.58-1.1`（原生 Chrome 159 TLS/JA4 特征，配合引擎级 CDP 时区对齐实测 BrowserScan **100%**）
- **Windows 友好界面**：操作列（启动浏览器 / Docker / 手机 / 配置 / 克隆 / 更多 / 删除）前置在最左侧，紧凑列宽适配桌面屏幕，无需横向滚动。
- **统一 LaunchServer API**：`http://127.0.0.1:19876` 提供完整的实例 CRUD、按快捷码/选择器启动、统一 CDP 接管与自动化脚本引擎。

### 2. Docker CLI 端（`agy` + `npx`）
- 在 Anteater 界面点击任意实例的 **Docker** 按钮，自动通过 Windows Terminal (`wt.exe`) 打开对应容器（`agy-<code>`）。
- 容器镜像（`docker-agy/Dockerfile`）内置官方 **Antigravity CLI (`agy`)**、**Node.js 22 (`npm` / `npx`)**、`America/Los_Angeles` 时区与 `en_US.UTF-8` 区域。
- **同 IP + 同内网 OAuth 桥接**：
  - 容器采用 `network_mode: host` 与浏览器共享同一 `localhost` 内网，并绑定与对应浏览器实例完全一致的住宅代理出口。
  - 内置 `/usr/local/bin/xdg-open`（`docker-agy/ant-open.sh`），在容器内执行 `npx antigravity-oauth` 或 `agy` 时会自动把 OAuth 登录链接打开到对应的指纹浏览器实例窗口，回调 `localhost:<port>` 直通容器。

### 3. Android 手机端（`Pixel 9 Pro` · Android 15）
- 点击任意实例的 **手机** 按钮，自动以该实例相同的出口代理（`-http-proxy`）和时区（`-timezone`）前台启动 `Pixel_9_Pro` Android 15 模拟器。
- 配套脚本：
  - `android/provision-pixel9pro.py`：自动完成 `-writable-system`、`adb root`、`adb remount`、注入 `Pixel 9 Pro` (`caiman`) 指纹属性并清除 `su`。
  - `android/start-pixel9pro.ps1`：命令行一键按实例快捷码启动同 IP 手机。

---

## 目录结构

```text
anteater/
├── backend/
│   └── app_anteater_tri_end.go     # Docker / Android 三端整合 Wails 绑定
├── frontend/
│   └── src/modules/browser/        # 前置三端操作按钮与紧凑列表 UI
├── docker-agy/
│   ├── Dockerfile                  # Ubuntu 24.04 + Node.js 22 + agy + xdg-open 桥接
│   ├── ant-open.sh                 # 容器 -> Ant-Browser LaunchServer OAuth 桥接
│   ├── docker-compose.example.yml  # 多实例容器编排模板（不含密钥）
│   └── enter-agy.ps1               # PowerShell 快捷进入脚本
└── android/
    ├── provision-pixel9pro.py      # Pixel 9 Pro 指纹注入与去 su 脚本
    └── start-pixel9pro.ps1         # 同 IP 手机快捷启动脚本
```

---

## 快速开始

### 1. 构建 Anteater 桌面端（Windows）
```powershell
cd frontend
npm install
npm run build
cd ..
go build -tags production -ldflags "-s -w -H windowsgui" -o build\bin\anteater.exe .
```

### 2. 构建 Docker 共享镜像（WSL2 Ubuntu）
```bash
cd docker-agy
docker build -t agy-portland:latest .
```

### 3. 配置 Android 15 `Pixel_9_Pro` 模拟器
将 Android SDK 安装在 `%LOCALAPPDATA%\Android\Sdk` 并创建 `Pixel_9_Pro`（`system-images;android-35;google_apis;x86_64`）后，运行：
```powershell
python android\provision-pixel9pro.py
```

---

## 致谢

本项目基于开源项目 [black-ant/Ant-Browser](https://github.com/black-ant/Ant-Browser) 与 [adryfish/fingerprint-chromium](https://github.com/adryfish/fingerprint-chromium) / [ungoogled-chromium](https://github.com/ungoogled-software/ungoogled-chromium) 构建与扩展。
