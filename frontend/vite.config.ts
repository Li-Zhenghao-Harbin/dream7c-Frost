import { defineConfig } from 'vite'
import vue from '@vitejs/plugin-vue'

export default defineConfig({
  plugins: [vue()],
  build: {
    // Wails 内嵌单页，禁用 sourcemap 与代码分割的体积开销
    sourcemap: false,
  },
})
