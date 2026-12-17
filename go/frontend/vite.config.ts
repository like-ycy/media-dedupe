import path from "node:path"
import tailwindcss from "@tailwindcss/vite"
import react from "@vitejs/plugin-react"
import { defineConfig } from "vite"
import type { Plugin } from "vite"

/**
 * 生产构建统一引用 Wails 内置的 /wails/runtime.js。
 *
 * 共享脚本 update-center.js 会在启动后动态 import('/wails/runtime.js')。
 * 如果应用自身再打包一份 npm 的 @wailsio/runtime，页面里就会出现两份运行时实例：
 * 后加载的那份会把 window._wails.dispatchWailsEvent 覆盖成自己闭包里的空监听表，
 * 导致后端事件全部丢失。开发模式下 Vite 不提供 /wails/runtime.js，仍打包 npm 运行时。
 */
function wailsRuntimeExternal(): Plugin {
  return {
    name: "wails-runtime-external",
    apply: "build",
    enforce: "pre",
    resolveId(source) {
      if (source === "@wailsio/runtime") {
        return { id: "/wails/runtime.js", external: true }
      }
      return null
    },
  }
}

export default defineConfig({
  base: "./",
  plugins: [wailsRuntimeExternal(), react(), tailwindcss()],
  resolve: { alias: { "@": path.resolve(__dirname, "./src") } },
  build: { outDir: "dist", emptyOutDir: true, assetsDir: "assets" },
})
