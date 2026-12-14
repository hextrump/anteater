import { ExternalLink, Github, Globe, Smartphone, Terminal } from 'lucide-react'
import { useEffect, useState } from 'react'
import { Badge, Button, Card } from '../../shared/components'
import { PROJECT_GITHUB_URL } from '../../config/links'
import { loadCurrentAppVersion } from './api'

export function ProfilePage() {
  const [appVersion, setAppVersion] = useState('2.0.0')

  useEffect(() => {
    let active = true
    void loadCurrentAppVersion()
      .then((version) => {
        if (active && version) setAppVersion(version)
      })
      .catch(() => {})
    return () => {
      active = false
    }
  }, [])

  return (
    <div className="max-w-4xl mx-auto space-y-5 py-2">
      <Card>
        <div className="flex flex-col sm:flex-row sm:items-center sm:justify-between gap-4">
          <div className="space-y-2">
            <div className="flex items-center gap-2.5">
              <h1 className="text-xl font-semibold text-[var(--color-text-primary)]">Anteater</h1>
              <Badge variant="info">v{appVersion}</Badge>
              <Badge variant="success">3端整合系统</Badge>
            </div>
            <p className="text-sm text-[var(--color-text-secondary)] leading-relaxed">
              面向多账号隔离的一体化工作台：将指纹浏览器、同 IP Docker（agy / npx）与同 IP Android（Pixel 9 Pro）整合在同一内网与统一住宅代理出口下，不限制实例数量。
            </p>
          </div>
          <a href={PROJECT_GITHUB_URL} target="_blank" rel="noreferrer" className="shrink-0">
            <Button variant="secondary" size="sm">
              <Github className="w-4 h-4 mr-1.5" />
              GitHub 仓库
              <ExternalLink className="w-3.5 h-3.5 ml-1.5" />
            </Button>
          </a>
        </div>
      </Card>

      <div className="grid grid-cols-1 md:grid-cols-3 gap-4">
        <Card>
          <div className="space-y-2">
            <div className="flex items-center gap-2 text-[var(--color-accent)] font-medium text-sm">
              <Globe className="w-4 h-4" />
              <span>指纹浏览器端</span>
            </div>
            <p className="text-xs text-[var(--color-text-secondary)] leading-relaxed">
              支持 Chrome 148（fingerprint-chromium）与 Chrome 159（ungoogled-chromium）双内核共存，独立数据目录、代理、时区与语言，无实例数量上限。
            </p>
          </div>
        </Card>

        <Card>
          <div className="space-y-2">
            <div className="flex items-center gap-2 text-sky-600 font-medium text-sm">
              <Terminal className="w-4 h-4" />
              <span>Docker CLI 端（agy）</span>
            </div>
            <p className="text-xs text-[var(--color-text-secondary)] leading-relaxed">
              一键打开 Windows Terminal 进入同 IP 独立容器，内置 agy CLI 与 Node.js 22 / npx；通过 host 内网与 xdg-open 桥接，OAuth 登录自动跳转至对应浏览器实例。
            </p>
          </div>
        </Card>

        <Card>
          <div className="space-y-2">
            <div className="flex items-center gap-2 text-emerald-600 font-medium text-sm">
              <Smartphone className="w-4 h-4" />
              <span>Android 手机端</span>
            </div>
            <p className="text-xs text-[var(--color-text-secondary)] leading-relaxed">
              一键以实例同款住宅代理与时区启动 Pixel 9 Pro（Android 15）模拟器，支持真机指纹属性注入与去 su，配合浏览器与 Docker 同网协同使用。
            </p>
          </div>
        </Card>
      </div>
    </div>
  )
}
