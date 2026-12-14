import { projectConfig } from './projectBase.config'
import { PROJECT_GITHUB_URL } from './links'

export type ProfileIconKey =
  | 'book-open'
  | 'globe'
  | 'message-square'
  | 'github'
  | 'mail'
  | 'external-link'

export interface ProfileChannelConfig {
  name: string
  description: string
  detail: string
  href?: string
  icon?: ProfileIconKey
}

export interface AuthorProfileConfig {
  name: string
  initial: string
  title: string
  bio: string
  location: string
  joinDate: string
  email: string
  website: string
  github: string
  skills: string[]
  channels: ProfileChannelConfig[]
}

export interface ProjectProfileActionConfig {
  label: string
  href: string
  icon: ProfileIconKey
}

export interface ProjectProfileConfig {
  name: string
  introBadge: string
  introText: string
  techStack: string[]
  description: string
  actions: ProjectProfileActionConfig[]
}

export interface RemoteAuthorSourceConfig {
  authorURL: string
  timeoutMs: number
}

export interface ProfilePageLocalConfig {
  remoteAuthor: RemoteAuthorSourceConfig
  defaultAuthor: AuthorProfileConfig
  project: ProjectProfileConfig
}

export const profilePageConfig: ProfilePageLocalConfig = {
  remoteAuthor: {
    authorURL: '',
    timeoutMs: 1000,
  },
  defaultAuthor: {
    name: 'Anteater',
    initial: 'A',
    title: '3端整合系统（Browser + Docker + Android）',
    bio: '面向多账号隔离的一体化工作台：将指纹浏览器、同 IP Docker (agy / npx) 与同 IP Pixel 9 Pro 安卓模拟器整合在同一内网与统一代理出口下。',
    location: 'GitHub',
    joinDate: '2026',
    email: '',
    website: PROJECT_GITHUB_URL,
    github: PROJECT_GITHUB_URL,
    skills: ['Fingerprint Browser', 'Docker (agy)', 'Android 15 (Pixel 9 Pro)', 'Go / Wails', 'React / TypeScript'],
    channels: [],
  },
  project: {
    name: projectConfig.name,
    introBadge: projectConfig.name,
    introText: '是一个 3 端整合系统：指纹浏览器 + 同 IP Docker (agy) + 同 IP Android (Pixel 9 Pro)。',
    techStack: ['Wails', 'Go', 'React', 'Docker', 'Android Emulator'],
    description: '每个实例独立隔离数据目录、指纹参数与住宅代理出口，不限制实例数量；支持 Chrome 148 / 159 双内核、容器内 npx antigravity-oauth 自动桥接对应浏览器窗口，以及一键拉起同 IP Pixel 9 Pro 安卓模拟器。',
    actions: [
      {
        label: 'GitHub 仓库',
        href: PROJECT_GITHUB_URL,
        icon: 'github',
      },
    ],
  },
}

export default profilePageConfig
