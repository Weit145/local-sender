import { spawnSync } from 'node:child_process'
import { copyFileSync, mkdirSync } from 'node:fs'
import { createRequire } from 'node:module'
import { fileURLToPath, pathToFileURL } from 'node:url'
import path from 'node:path'

const root = path.resolve(path.dirname(fileURLToPath(import.meta.url)), '..')
const icons = path.join(root, 'internal', 'appicon')
const require = createRequire(path.join(root, 'frontend', 'package.json'))
const { chromium } = require('@playwright/test')
const browser = await chromium.launch({ headless: true })
try {
  const page = await browser.newPage({ deviceScaleFactor: 1 })
  await page.goto(pathToFileURL(path.join(icons, 'icon.svg')).href)
  for (const size of [16, 24, 32, 48, 64, 128, 256, 512, 1024]) {
    await page.setViewportSize({ width: size, height: size })
    await page.evaluate((size) => {
      document.documentElement.style.width = `${size}px`
      document.documentElement.style.height = `${size}px`
    }, size)
    await page.screenshot({ path: path.join(icons, `icon-${size}.png`), omitBackground: true })
  }
} finally {
  await browser.close()
}
const publicDir = path.join(root, 'frontend', 'public')
mkdirSync(publicDir, { recursive: true })
copyFileSync(path.join(icons, 'icon.svg'), path.join(publicDir, 'app-icon.svg'))

function wails(...args) {
  const result = spawnSync('go', ['run', 'github.com/wailsapp/wails/v3/cmd/wails3@v3.0.0', 'generate', ...args], { cwd: root, stdio: 'inherit' })
  if (result.error) throw result.error
  if (result.status !== 0) throw new Error(`Wails icon generation failed (${result.status})`)
}
wails('icons', '-input', path.join(icons, 'icon-1024.png'), '-windowsfilename', path.join(icons, 'icon.ico'), '-macfilename', path.join(icons, 'icon.icns'))
for (const arch of ['amd64', 'arm64']) {
  wails('syso', '-manifest', path.join(icons, 'windows.manifest'), '-icon', path.join(icons, 'icon.ico'), '-arch', arch, '-out', path.join(root, 'cmd', 'desktop', `icon_windows_${arch}.syso`))
}
console.log('Generated PNG, SVG, ICO, ICNS and Windows resources.')
