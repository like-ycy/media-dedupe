import { useId, useState, type ReactNode } from "react"
import {
  Activity, ChevronsUpDown, CopyCheck, FolderClosed, LayoutGrid, Menu,
  Monitor, Moon, Settings, ShieldCheck, SlidersHorizontal, Sun,
} from "lucide-react"
import { Dialog, DialogContent, DialogTitle } from "xwang-ui"
import type { AppInfo, Project, Settings as AppSettings, ThemePreference, View } from "../api"

interface ShellProps {
  view: View
  setView: (view: View) => void
  projects: Project[]
  current: string | null
  setCurrent: (id: string) => void
  info: AppInfo | null
  settings: AppSettings | null
  theme: { preference: ThemePreference; setPreference: (value: ThemePreference) => void }
  children: ReactNode
}

const modes = [
  ["light", "浅色模式", Sun],
  ["dark", "深色模式", Moon],
  ["system", "跟随系统", Monitor],
] as const

function Brand() {
  return <div className="flex items-center gap-2.5 px-2 text-lg font-semibold tracking-tight">
    <svg viewBox="0 0 36 36" width="35" height="35" aria-hidden="true">
      <path fill="var(--color-primary-hover)" d="M3 8a5 5 0 0 1 5-5h14a5 5 0 0 1 5 5v14a5 5 0 0 1-5 5H8a5 5 0 0 1-5-5Z" transform="rotate(-9 15 15)" />
      <rect x="10" y="10" width="24" height="24" rx="6" fill="var(--color-primary)" stroke="var(--color-surface)" strokeWidth="2" />
      <path d="m17.5 22 3.2 3.2 6-6.5" fill="none" stroke="var(--color-on-primary)" strokeWidth="2.5" strokeLinecap="round" strokeLinejoin="round" />
    </svg>
    文件去重助手
  </div>
}

function Sidebar({ view, setView, projects, current, setCurrent, info, settings, theme }: Omit<ShellProps, "children">) {
  const selectorId = useId()
  const pending = projects.find(p => p.id === current)?.lastSummary?.pendingGroups
  function link(id: View, label: string, Icon: typeof LayoutGrid) {
    const active = view === id || (id === "results" && view === "group")
    return <button className="sidebar-link" aria-current={active ? "page" : undefined} onClick={() => setView(id)}>
      <Icon size={18} aria-hidden="true" />{label}
      {id === "results" && !!pending && <span className="ml-auto rounded-full bg-primary-soft px-2 py-0.5 text-xs font-medium text-primary tabular-nums">{pending}</span>}
    </button>
  }

  return <nav aria-label="主导航" className="flex h-full flex-col gap-5 overflow-y-auto px-4 pt-7 pb-5">
    <Brand />
    <div className="mt-3">{link("projects", "项目列表", LayoutGrid)}</div>
    <div className="border-t border-border pt-5">
      <label htmlFor={selectorId} className="mb-2 block px-2 text-xs text-muted">当前项目</label>
      <div className="relative mb-3 flex items-center">
        <FolderClosed size={16} className="pointer-events-none absolute left-3 text-primary" aria-hidden="true" />
        <select id={selectorId} value={current || ""} onChange={e => setCurrent(e.target.value)}
          className="h-10 w-full cursor-pointer appearance-none truncate rounded-card border border-border bg-surface pr-8 pl-9 text-[13px] font-medium hover:border-(--color-border-strong)">
          <option value="">未选择项目</option>
          {projects.map(p => <option key={p.id} value={p.id}>{p.name}</option>)}
        </select>
        <ChevronsUpDown size={15} className="pointer-events-none absolute right-2.5 text-muted" aria-hidden="true" />
      </div>
      <div className="space-y-1">
        {link("config", "扫描配置", SlidersHorizontal)}
        {link("progress", "扫描进度", Activity)}
        {link("results", "重复结果", CopyCheck)}
      </div>
    </div>
    <div className="mt-auto space-y-4">
      {link("settings", "全局设置", Settings)}
      <div className="theme-switch flex gap-1 rounded-(--radius-panel) bg-surface-2 p-1" role="group" aria-label="外观">
        {modes.map(([value, label, Icon]) => <button key={value} aria-label={label} title={label}
          aria-pressed={theme.preference === value} onClick={() => theme.setPreference(value)}
          className="flex h-8 flex-1 items-center justify-center rounded-card text-muted transition-colors">
          <Icon size={16} aria-hidden="true" />
        </button>)}
      </div>
      <div className="space-y-2.5 border-t border-border px-2 pt-5 text-xs text-muted">
        <div className="flex items-center justify-between">
          <span className="flex items-center gap-1.5 font-medium"><ShieldCheck size={15} className="text-primary" />本地离线引擎</span>
          <span>{info?.version || "加载中…"}</span>
        </div>
        <div className="flex items-center justify-between">
          FFmpeg
          <span className="flex items-center gap-1.5">
            <span className={`size-1.5 rounded-full ${info?.ffmpeg ? "bg-success" : "bg-(--color-faint)"}`} />
            {info ? info.ffmpeg ? "已就绪" : "未安装" : "—"}
          </span>
        </div>
        <div className="flex justify-between">删除策略
          {!settings ? "—" : settings.defaultDeleteMode === "permanent" ? <span className="font-medium text-danger">永久删除</span> : <span>回收站</span>}
        </div>
      </div>
    </div>
  </nav>
}

export default function Shell({ children, ...sidebar }: ShellProps) {
  const [menuOpen, setMenuOpen] = useState(false)

  return <div className="flex h-screen min-w-0 bg-background text-foreground">
    <aside className="hidden w-[204px] shrink-0 border-r border-border bg-surface md:block lg:w-[224px]">
      <Sidebar {...sidebar} />
    </aside>
    <main className="min-w-0 flex-1 overflow-auto">
      <header className="sticky top-0 z-10 hidden h-14 items-center border-b border-border bg-surface px-4 max-md:flex">
        <button className="p-2" aria-label="打开导航" onClick={() => setMenuOpen(true)}><Menu size={19} /></button>
        <Brand />
      </header>
      <Dialog open={menuOpen} onOpenChange={setMenuOpen}>
        <DialogContent aria-describedby={undefined} className="max-h-[90vh] w-72 overflow-auto p-0">
          <DialogTitle className="sr-only">导航</DialogTitle>
          <Sidebar {...sidebar} setView={view => { sidebar.setView(view); setMenuOpen(false) }}
            setCurrent={id => { sidebar.setCurrent(id); setMenuOpen(false) }} />
        </DialogContent>
      </Dialog>
      <div className="mx-auto max-w-[1280px] p-5 lg:p-8 xl:px-10">{children}</div>
    </main>
  </div>
}
