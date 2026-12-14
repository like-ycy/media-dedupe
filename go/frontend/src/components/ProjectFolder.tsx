import { useId } from "react"

// Keep a project's folder color stable across filtering and reordering.
const colors = ["#896afa", "#f5a12d", "#1cb7a1", "#f0788a", "#5999bb", "#428aff"]

export default function ProjectFolder({ id }: { id: string }) {
  const gradient = useId()
  let hash = 0
  for (const char of id) hash = (hash * 31 + char.charCodeAt(0)) >>> 0
  const color = colors[hash % colors.length]

  return <svg className="project-folder" viewBox="0 0 52 44" width="50" height="42" aria-hidden="true">
    <defs>
      <linearGradient id={gradient} x2="0" y2="1">
        <stop stopColor="white" stopOpacity=".46" />
        <stop offset="1" stopColor="white" stopOpacity="0" />
      </linearGradient>
    </defs>
    <path fill={color} d="M2 8a5 5 0 0 1 5-5h12q3 0 5 2l3 3h18a5 5 0 0 1 5 5v22a6 6 0 0 1-6 6H8a6 6 0 0 1-6-6Z" />
    <rect x="6" y="11" width="40" height="21" rx="3" fill="white" opacity=".9" />
    <rect x="1" y="14" width="50" height="27" rx="5" fill={color} />
    <rect x="1" y="14" width="50" height="27" rx="5" fill={`url(#${gradient})`} />
    <path d="M35 34h9" stroke="white" opacity=".88" strokeWidth="2.5" strokeLinecap="round" />
  </svg>
}
