package backend

import (
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"runtime"
	"strings"
)

var anteaterSafeNameRe = regexp.MustCompile(`[^a-zA-Z0-9_-]+`)

func (a *App) findAnteaterProfile(profileId string) (*BrowserProfile, error) {
	if a == nil || a.browserMgr == nil {
		return nil, fmt.Errorf("browser manager is nil")
	}
	target := strings.TrimSpace(profileId)
	for _, p := range a.browserMgr.List() {
		if p.ProfileId == target {
			copyP := p
			return &copyP, nil
		}
	}
	return nil, fmt.Errorf("未找到实例: %s", profileId)
}

func resolveAnteaterHTTPProxy(rawProxy string) string {
	p := strings.TrimSpace(rawProxy)
	if p == "" || strings.EqualFold(p, "direct://") {
		return ""
	}
	if strings.HasPrefix(strings.ToLower(p), "socks5://") {
		return "http://" + p[len("socks5://"):]
	}
	if strings.HasPrefix(strings.ToLower(p), "socks5h://") {
		return "http://" + p[len("socks5h://"):]
	}
	return p
}

func resolveAnteaterSocksProxy(rawProxy string) string {
	p := strings.TrimSpace(rawProxy)
	if p == "" || strings.EqualFold(p, "direct://") {
		return ""
	}
	if strings.HasPrefix(strings.ToLower(p), "socks5://") {
		return "socks5h://" + p[len("socks5://"):]
	}
	return p
}

func resolveAnteaterTimezone(profile *BrowserProfile) string {
	if profile != nil {
		for _, arg := range profile.FingerprintArgs {
			trimmed := strings.TrimSpace(arg)
			if strings.HasPrefix(trimmed, "--timezone=") {
				tz := strings.TrimSpace(strings.TrimPrefix(trimmed, "--timezone="))
				if tz != "" {
					return tz
				}
			}
		}
	}
	return "America/Los_Angeles"
}

func resolveAnteaterDockerDir(appRoot string) string {
	candidates := []string{
		filepath.Join(appRoot, "docker-agy"),
		filepath.Join(filepath.Dir(appRoot), "docker-agy"),
	}
	if home, err := os.UserHomeDir(); err == nil && home != "" {
		candidates = append(candidates,
			filepath.Join(home, "Documents", "code", "Ant-Browser", "docker-agy"),
			filepath.Join(home, "Documents", "code", "anteater", "docker-agy"),
		)
	}
	for _, dir := range candidates {
		if st, err := os.Stat(filepath.Join(dir, "docker-compose.yml")); err == nil && !st.IsDir() {
			return dir
		}
	}
	for _, dir := range candidates {
		if st, err := os.Stat(filepath.Join(dir, "Dockerfile")); err == nil && !st.IsDir() {
			return dir
		}
	}
	return ""
}

func winPathToWSL(winPath string) string {
	cleaned := filepath.Clean(winPath)
	if len(cleaned) >= 2 && cleaned[1] == ':' {
		drive := strings.ToLower(string(cleaned[0]))
		rest := strings.ReplaceAll(cleaned[2:], "\\", "/")
		return "/mnt/" + drive + rest
	}
	return strings.ReplaceAll(cleaned, "\\", "/")
}

func anteaterContainerSlug(profile *BrowserProfile) string {
	code := strings.ToLower(strings.TrimSpace(profile.LaunchCode))
	if code != "" {
		return anteaterSafeNameRe.ReplaceAllString(code, "-")
	}
	name := strings.ToLower(strings.TrimSpace(profile.ProfileName))
	if name == "" {
		name = profile.ProfileId
	}
	slug := anteaterSafeNameRe.ReplaceAllString(name, "-")
	if len(slug) > 24 {
		slug = slug[:24]
	}
	return strings.Trim(slug, "-")
}

// AnteaterOpenDocker 启动并打开与当前浏览器实例同 IP / 同内网的 Docker (agy) 终端窗口。
func (a *App) AnteaterOpenDocker(profileId string) (string, error) {
	profile, err := a.findAnteaterProfile(profileId)
	if err != nil {
		return "", err
	}

	slug := anteaterContainerSlug(profile)
	containerName := "agy-" + slug
	httpProxy := resolveAnteaterHTTPProxy(profile.ProxyConfig)
	socksProxy := resolveAnteaterSocksProxy(profile.ProxyConfig)
	tz := resolveAnteaterTimezone(profile)
	dockerDir := resolveAnteaterDockerDir(a.appRoot)

	if runtime.GOOS != "windows" {
		return "", fmt.Errorf("当前系统 %s 请在终端运行: docker exec -it %s bash", runtime.GOOS, containerName)
	}

	var bashCmd string
	composeEnvExists := dockerDir != "" && func() bool {
		_, e := os.Stat(filepath.Join(dockerDir, "env", slug+".env"))
		return e == nil
	}()

	if composeEnvExists {
		wslDir := winPathToWSL(dockerDir)
		bashCmd = fmt.Sprintf(
			"cd '%s' && docker compose up -d %s && docker exec -it %s bash",
			wslDir, containerName, containerName,
		)
	} else {
		dataRoot := "/tmp/anteater-docker-data/" + slug
		if dockerDir != "" {
			dataRoot = winPathToWSL(filepath.Join(dockerDir, "data", slug))
		}
		envFlags := fmt.Sprintf(
			"-e ANT_LAUNCH_CODE=%s -e TZ=%s -e LANG=en_US.UTF-8 -e LC_ALL=en_US.UTF-8 -e NO_PROXY=localhost,127.0.0.1 -e no_proxy=localhost,127.0.0.1",
			strings.ToUpper(slug), tz,
		)
		if httpProxy != "" {
			envFlags += fmt.Sprintf(
				" -e HTTP_PROXY=%q -e HTTPS_PROXY=%q -e http_proxy=%q -e https_proxy=%q",
				httpProxy, httpProxy, httpProxy, httpProxy,
			)
		}
		if socksProxy != "" {
			envFlags += fmt.Sprintf(" -e ALL_PROXY=%q -e all_proxy=%q", socksProxy, socksProxy)
		}
		bashCmd = fmt.Sprintf(
			"mkdir -p '%s/gemini' '%s/workspace' && "+
				"(docker start %s >/dev/null 2>&1 || "+
				"docker run -d --name %s --network host --restart unless-stopped -t -i %s "+
				"-v '%s/gemini:/root/.gemini' -v '%s/workspace:/workspace' agy-portland:latest) && "+
				"docker exec -it %s bash",
			dataRoot, dataRoot, containerName, containerName, envFlags, dataRoot, dataRoot, containerName,
		)
	}

	interactiveCmd := bashCmd + "; ec=$?; if [ $ec -ne 0 ]; then echo; echo \"[Anteater Docker exited with code $ec]\"; read -r -p 'Press Enter to close...'; fi"
	title := "Anteater Docker - " + containerName

	var cmd *exec.Cmd
	if wtPath, lookErr := exec.LookPath("wt.exe"); lookErr == nil && wtPath != "" {
		cmd = exec.Command(wtPath, "-w", "new", "--title", title, "wsl.exe", "-d", "Ubuntu", "--", "bash", "-lc", interactiveCmd)
	} else {
		cmd = exec.Command("conhost.exe", "wsl.exe", "-d", "Ubuntu", "--", "bash", "-lc", interactiveCmd)
	}
	if err := cmd.Start(); err != nil {
		return "", fmt.Errorf("打开 Docker 终端失败: %w", err)
	}
	return fmt.Sprintf("已在终端窗口打开 Docker 容器 %s（同 IP 代理 + host 内网 + xdg-open 桥接）", containerName), nil
}

// AnteaterLaunchAndroid 启动与当前浏览器实例同 IP / 同时区的 Pixel 9 Pro Android 15 模拟器。
func (a *App) AnteaterLaunchAndroid(profileId string) (string, error) {
	profile, err := a.findAnteaterProfile(profileId)
	if err != nil {
		return "", err
	}

	localAppData := os.Getenv("LOCALAPPDATA")
	sdkDir := filepath.Join(localAppData, "Android", "Sdk")
	emuDir := filepath.Join(sdkDir, "emulator")
	emuPath := filepath.Join(emuDir, "emulator.exe")
	if _, err := os.Stat(emuPath); err != nil {
		return "", fmt.Errorf("未找到 Android 模拟器: %s", emuPath)
	}

	httpProxy := resolveAnteaterHTTPProxy(profile.ProxyConfig)
	tz := resolveAnteaterTimezone(profile)

	psArgs := []string{
		"'-avd'", "'Pixel_9_Pro'",
		"'-writable-system'",
		"'-no-snapshot-load'",
		"'-no-metrics'",
		"'-timezone'", fmt.Sprintf("'%s'", strings.ReplaceAll(tz, "'", "''")),
	}
	if httpProxy != "" {
		psArgs = append(psArgs, "'-http-proxy'", fmt.Sprintf("'%s'", strings.ReplaceAll(httpProxy, "'", "''")))
	}

	psScript := fmt.Sprintf(
		"$env:ANDROID_SDK_ROOT='%s'; $env:ANDROID_HOME='%s'; Start-Process -FilePath '%s' -WorkingDirectory '%s' -ArgumentList @(%s)",
		strings.ReplaceAll(sdkDir, "'", "''"),
		strings.ReplaceAll(sdkDir, "'", "''"),
		strings.ReplaceAll(emuPath, "'", "''"),
		strings.ReplaceAll(emuDir, "'", "''"),
		strings.Join(psArgs, ","),
	)

	cmd := exec.Command("powershell.exe", "-NoProfile", "-WindowStyle", "Hidden", "-Command", psScript)
	if out, err := cmd.CombinedOutput(); err != nil {
		return "", fmt.Errorf("启动 Pixel 9 Pro 模拟器失败: %s (%w)", strings.TrimSpace(string(out)), err)
	}
	return fmt.Sprintf("已启动 Pixel 9 Pro 手机模拟器（实例 %s，时区 %s）", profile.ProfileName, tz), nil
}

// AnteaterStopAndroid 关闭当前运行的 Android 模拟器。
func (a *App) AnteaterStopAndroid() (string, error) {
	localAppData := os.Getenv("LOCALAPPDATA")
	adbPath := filepath.Join(localAppData, "Android", "Sdk", "platform-tools", "adb.exe")
	if _, err := os.Stat(adbPath); err != nil {
		return "", fmt.Errorf("未找到 adb: %s", adbPath)
	}
	out, err := exec.Command(adbPath, "emu", "kill").CombinedOutput()
	if err != nil {
		return "", fmt.Errorf("停止手机模拟器失败: %s (%w)", strings.TrimSpace(string(out)), err)
	}
	return "已发送关闭指令给 Pixel 9 Pro 模拟器", nil
}
