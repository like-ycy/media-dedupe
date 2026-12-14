import { useState } from "react"
import {
  CheckCheck, CircleHelp, Clock3, Copy, Ellipsis, FolderOpen, HardDrive,
  Layers, LayoutGrid, List, ListFilter, Loader2, Plus, Search, SearchX, Trash2, X,
} from "lucide-react"
import {
  Button, DropdownMenu, DropdownMenuContent, DropdownMenuItem, DropdownMenuSeparator,
  DropdownMenuTrigger, Popover, PopoverContent, PopoverTrigger,
} from "xwang-ui"
import type { Project } from "../api"
import { byteParts } from "../format"
import folderArt from "../assets/project-folder.svg?inline"
import ProjectFolder from "../components/ProjectFolder"
import "./projects.css"

interface Props {
  projects: Project[]
  onNew: () => void
  onDelete: (project: Project) => void
  onOpen: (project: Project) => void
}

function Overview({ projects }: Pick<Props, "projects">) {
  let size = 0, groups = 0, pending = 0
  for (const { lastSummary } of projects) {
    size += lastSummary?.reclaimableBytes ?? 0
    groups += lastSummary?.groups ?? 0
    pending += lastSummary?.pendingGroups ?? 0
  }
  const { amount, unit } = byteParts(size)
  return <section className="project-overview" aria-label="全部项目扫描汇总">
    <dl className="overview-stats">
      <div>
        <dt>
          <HardDrive />预计可释放
          <Popover>
            <PopoverTrigger className="rounded-full" aria-label="空间估算说明"><CircleHelp size={15} /></PopoverTrigger>
            <PopoverContent className="max-w-[85vw] text-sm leading-relaxed">
              按各项目最近一次扫描汇总，只计算待处理组中的清理候选。不同项目包含相同文件时，空间可能重复计算。
            </PopoverContent>
          </Popover>
        </dt>
        <dd className="text-primary">{amount} <span>{unit}</span></dd>
      </div>
      <div>
        <dt><Copy />重复组总数</dt>
        <dd>{groups.toLocaleString("zh-CN")}</dd>
      </div>
      <div>
        <dt><Layers />待处理组数</dt>
        <dd>{pending.toLocaleString("zh-CN")}</dd>
      </div>
    </dl>
    <img className="overview-art" src={folderArt} alt="" />
  </section>
}

function ScanBadge({ project }: { project: Project }) {
  const { scanning, lastScanAt, lastSummary } = project
  const pending = lastSummary?.pendingGroups
  if (scanning) return <span className="scan-state scanning"><Loader2 className="motion-safe:animate-spin" size={13} />扫描中</span>
  if (pending) return <span className="scan-state pending">{pending} 组待处理</span>
  if (!lastScanAt && !lastSummary?.groups) return <span className="scan-state">待扫描</span>
  if (pending == null) return <span className="scan-state">已扫描</span>
  return <span className="scan-state done"><CheckCheck size={14} />{lastSummary.groups ? "已处理" : "无重复"}</span>
}

const shortDate = new Intl.DateTimeFormat("zh-CN", {
  month: "2-digit", day: "2-digit", hour: "2-digit", minute: "2-digit", hour12: false,
})

function ProjectCard({ project, onOpen, onDelete }: Pick<Props, "onOpen" | "onDelete"> & { project: Project }) {
  const { id, paths, name, lastScanAt, lastSummary } = project
  const scanned = lastScanAt && !Number.isNaN(Date.parse(lastScanAt)) ? new Date(lastScanAt) : null
  const scanTime = scanned ? `上次扫描 ${scanned.toLocaleString("zh-CN")}` : "暂无扫描记录"
  const description = [`打开项目「${name}」`, scanTime, ...paths].join("\n")

  return <li className="project-card">
    <ProjectFolder id={id} />
    <div className="project-title min-w-0">
      <h2 className="truncate text-[17px] font-semibold">
        <button className="project-open" title={description} onClick={() => onOpen(project)}>{name}</button>
      </h2>
      <div className="mt-1.5 flex items-center gap-2 text-xs text-muted">
        <span className="truncate font-mono">{paths[0] || "尚未配置目录"}</span>
        {paths.length > 1 && <span className="shrink-0 rounded bg-surface-2 px-1.5 py-0.5" aria-label={`另有 ${paths.length - 1} 个目录`}>+{paths.length - 1}</span>}
      </div>
    </div>
    <ScanBadge project={project} />
    <div className="project-meta">
      <span><Copy size={14} />{lastSummary?.groups ?? 0} 组重复</span>
      <span>
        <Clock3 size={14} />{scanned ? <time dateTime={lastScanAt} aria-label={scanTime}>{shortDate.format(scanned)}</time> : scanTime}
      </span>
    </div>
    <DropdownMenu>
      <DropdownMenuTrigger aria-label={`更多操作 · ${name}`} className="project-actions" title="更多操作"><Ellipsis size={19} /></DropdownMenuTrigger>
      <DropdownMenuContent align="end">
        <DropdownMenuItem onSelect={() => onOpen(project)}><FolderOpen />打开项目</DropdownMenuItem>
        <DropdownMenuSeparator />
        <DropdownMenuItem variant="destructive" onSelect={() => onDelete(project)}><Trash2 />删除项目</DropdownMenuItem>
      </DropdownMenuContent>
    </DropdownMenu>
  </li>
}

export default function Projects({ projects, onNew, onDelete, onOpen }: Props) {
  const [query, setQuery] = useState("")
  const [pendingOnly, setPendingOnly] = useState(false)
  const [list, setList] = useState(() => localStorage.getItem("media-dedupe.project-view") === "list")
  function setLayout(asList: boolean) {
    setList(asList)
    localStorage.setItem("media-dedupe.project-view", asList ? "list" : "grid")
  }
  const keyword = query.trim().toLowerCase()
  const pending = projects.filter(p => p.lastSummary?.pendingGroups)
  const visible = (pendingOnly ? pending : projects).filter(p =>
    !keyword || p.name.toLowerCase().includes(keyword) || p.paths.some(path => path.toLowerCase().includes(keyword))
  )
  const createButton = <Button className="rounded-card" size="lg" onClick={onNew}><Plus />新建项目</Button>

  return <div className="projects-page">
    <div className="mb-6 flex flex-wrap items-center justify-between gap-3">
      <div>
        <h1 className="text-[26px] leading-9 font-semibold tracking-tight">项目列表</h1>
        <p className="mt-1.5 text-sm text-muted">管理本机去重项目，所有删除操作均需手动确认。</p>
      </div>
      {!!projects.length && createButton}
    </div>
    {!projects.length ? (
      <section className="projects-empty">
        <img src={folderArt} alt="" width="354" />
        <h2 className="mt-5 text-xl font-semibold">创建第一个去重项目</h2>
        <p className="mt-2 mb-6 max-w-sm leading-6 text-muted">选择要扫描的目录，在本机查找重复图片、视频和文本文件。扫描完成后，可以逐组核对结果。</p>
        {createButton}
      </section>
    ) : (
      <>
        <Overview projects={projects} />
        <div className="project-toolbar">
          <div className="project-filters" role="group" aria-label="按项目状态筛选">
            <button aria-pressed={!pendingOnly} onClick={() => setPendingOnly(false)}>全部项目<span>{projects.length}</span></button>
            <button aria-pressed={pendingOnly} onClick={() => setPendingOnly(true)}>待处理<span>{pending.length}</span></button>
          </div>
          <div className="flex min-w-0 items-center gap-3">
            <div className="project-search">
              <Search size={16} />
              <input aria-label="搜索项目或目录" placeholder="搜索项目或目录" value={query}
                onChange={e => setQuery(e.target.value)} onKeyDown={e => { if (e.key === "Escape") setQuery("") }} />
              {query && <button aria-label="清空搜索" onClick={() => setQuery("")}><X size={15} /></button>}
            </div>
            <div className="view-switch" role="group" aria-label="显示方式">
              <button aria-label="网格视图" title="网格视图" aria-pressed={!list} onClick={() => setLayout(false)}><LayoutGrid size={16} /></button>
              <button aria-label="列表视图" title="列表视图" aria-pressed={list} onClick={() => setLayout(true)}><List size={18} /></button>
            </div>
          </div>
        </div>
        {visible.length ? (
          <ul className={list ? "project-list" : "project-grid"} aria-label="去重项目">
            {visible.map(project => <ProjectCard key={project.id} project={project} onOpen={onOpen} onDelete={onDelete} />)}
          </ul>
        ) : (
          <div className="flex flex-col items-center gap-3 py-16 text-muted">
            {keyword ? <SearchX size={28} /> : <ListFilter size={28} />}
            <p role="status">{keyword ? "没有匹配的项目或目录" : "暂时没有待处理的项目"}</p>
            <Button variant="secondary" onClick={() => { setQuery(""); setPendingOnly(false) }}>查看全部项目</Button>
          </div>
        )}
      </>
    )}
  </div>
}
